// Package operator implements the kube-res-foresight-operator command: a controller-runtime manager that reads the modules of the
// platform over HTTP and writes the replicas of their workloads. It needs a cluster, never the platform database, and creates no
// resource of its own in the cluster: the platform modules are the only configuration.
package operator

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/operator/controller"
	"github.com/cylonchau/kube-res-foresight/pkg/timezone"
	"github.com/cylonchau/kube-res-foresight/pkg/timing"
	"github.com/cylonchau/kube-res-foresight/pkg/utils"
	"github.com/spf13/cobra"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	ctrlmetrics "sigs.k8s.io/controller-runtime/pkg/metrics"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
)

// DefaultLeaderElectionID is the name of the leader election lease. It is the name of the release before the project was renamed and it is kept
// on purpose: while an operator of that release is still running, the new one waits for its lease instead of leading next to it, so two
// operators never change the replicas of the same module at once. Change it only when no operator of an earlier release is left.
const DefaultLeaderElectionID = "kube-resource-fcst-operator.autoscaling.kube-resource-fcst.io"

// Options are the flags of the command.
type Options struct {
	MetricsAddr string
	ProbeAddr   string
	LeaderElect bool
	LeaderID    string
	Namespace   string

	// PlatformURL is the platform whose auto modules are scaled; it is required.
	PlatformURL            string
	PlatformCredentialFile string
	PlatformCAFile         string
	PlatformInterval       time.Duration
	// CacheTTL is how long after the platform's last answer the remembered decision and module list may stand in for an unreachable
	// platform; 0 turns the cache off. RecoverSuccesses is how many answers in a row a platform that is back must give before the
	// workload may be scaled down again.
	CacheTTL         time.Duration
	ConfigCacheTTL   time.Duration
	RecoverSuccesses int
	// ReportSpoolFile is where the reports of scaling actions that the platform has not yet acknowledged are kept, so they survive a
	// restart of the operator during an outage of the platform; empty keeps them in memory only.
	ReportSpoolFile string
	// StateFile is where what the platform last gave and what the operator changed lately are kept, so they survive a restart; empty keeps them in memory only.
	StateFile string
	// InventoryInterval is how often the nodes and the workloads of the modules are read (read-only) and reported to the platform when something that is
	// configuration changed, or once an hour; 0 turns the inventory off.
	InventoryInterval time.Duration
	// AdjustPodSpec lets the operator write the CPU and memory Requests, the Limits the module manages and the Node Selector of the recommended node pool on the Pod template of a
	// module in auto mode, besides the replicas. Off, the operator writes the replicas only. It needs the write on Deployments and StatefulSets that the default role does not give.
	AdjustPodSpec bool
	ReportOnly    bool
	// Cluster is the cluster this operator is for (P12): the name it is registered under on the platform, which must match the cluster the access key is bound to. Empty is
	// the default cluster, which is what an operator that was started before clusters were registered is for.
	Cluster string
	// CollectEvents turns the reading of the cluster's events off at this operator (the platform can switch it off for every operator too).
	CollectEvents bool
	// CollectChanges turns the reading of the state changes of nodes, Pods, workloads and HPAs off at this operator.
	CollectChanges bool
	// RegisterWorkloads lets the operator look for workloads that carry the label kube-res-foresight.io/register=true and report them; it lists nothing until the platform's switch for the cluster is on.
	RegisterWorkloads bool
}

// NewScheme returns a scheme with the built-in kinds.
func NewScheme() (*runtime.Scheme, error) {
	s := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(s); err != nil {
		return nil, err
	}
	return s, nil
}

// NewCommand builds the operator command.
func NewCommand() *cobra.Command {
	opts := &Options{}
	cmd := &cobra.Command{
		Use:   "operator",
		Short: "Start kube-res-foresight-operator, which scales the workloads of the platform modules",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return Run(cmd.Context(), opts)
		},
	}
	f := cmd.Flags()
	f.StringVar(&opts.MetricsAddr, "metrics-bind-address", ":8080", "Address of the controller-runtime metrics endpoint; 0 disables it.")
	f.StringVar(&opts.ProbeAddr, "health-probe-bind-address", ":8081", "Address of the /healthz and /readyz probes.")
	f.BoolVar(&opts.LeaderElect, "leader-elect", true, "Elect a leader so only one replica scales; keep it on for any replicated deployment.")
	f.StringVar(&opts.LeaderID, "leader-election-id", DefaultLeaderElectionID, "Name of the leader election lease. Keep the default: it is the name earlier releases used, so an operator of the previous release and this one never lead at the same time during an upgrade.")
	f.StringVar(&opts.Namespace, "namespace", "", "Watch only this namespace; empty watches all namespaces.")
	f.StringVar(&opts.PlatformURL, "platform-url", "", "Base URL of the kube-res-foresight platform whose auto modules are scaled directly from the module configuration (required).")
	f.StringVar(&opts.PlatformCredentialFile, "platform-credential-file", "", "File holding the developer credential \"<access key>:<access secret>\" (mount a Secret); the KUBE_RES_FORESIGHT_PLATFORM_CREDENTIAL variable is used when empty.")
	f.StringVar(&opts.PlatformCAFile, "platform-ca-file", "", "PEM CA bundle used to verify the platform certificate.")
	f.DurationVar(&opts.PlatformInterval, "platform-sync-interval", 30*time.Second, "Starting value of how often the platform's modules are read and applied; once the platform answers, its setting operator.sync_interval_seconds is used.")
	f.DurationVar(&opts.CacheTTL, "decision-cache-ttl", controller.DefaultCacheTTL, "Starting value (the platform's setting operator.decision_cache_ttl_seconds takes over once it answers). How long after its last answer the platform's decision and module list are remembered and used when the platform cannot be reached (replicas may still rise to the remembered decision, never fall). Past it the replicas are held for the platform's operator.degrade_hold_seconds, then the fallback replicas may apply in steps (operator.degrade_cooldown_seconds). 0 turns the cache off.")
	f.DurationVar(&opts.ConfigCacheTTL, "module-cache-ttl", controller.DefaultConfigTTL, "Starting value (the platform's setting operator.module_cache_ttl_seconds takes over once it answers). How long the platform's last list of modules (bounds, pace, fallback) is used when the platform cannot be reached. Longer than the decision cache, so the safe degradation after the decision has expired can use the module's own bounds and fallback. Past it nothing is evaluated and the replicas stay.")
	f.IntVar(&opts.RecoverSuccesses, "decision-recover-answers", controller.DefaultRecoverSuccesses, "Starting value (the platform's setting operator.recover_answers takes over once it answers). How many answers in a row a platform that is back after an outage must give before the workload may be scaled down again (scaling up follows at once).")
	f.StringVar(&opts.StateFile, "state-file", "", "File that keeps what the platform last gave (the modules and their decisions) and what the operator changed lately, so a restart while the platform is away goes on from it instead of starting empty (put it beside the report spool file); without a file it is kept in memory only.")
	f.StringVar(&opts.ReportSpoolFile, "report-spool-file", "", "File that keeps the reports of scaling actions the platform has not acknowledged yet (put it in a volume that outlives the container, an emptyDir for instance). They are sent again, oldest first, when the platform answers; without a file they are kept in memory only.")
	f.DurationVar(&opts.InventoryInterval, "inventory-interval", controller.DefaultInventoryInterval, "How often the nodes, and the workloads of the platform modules with their Pods and the requests and limits of their containers, are read (read-only) for the resource pages of the platform. A report is made when something that is configuration changed, and at least once an hour. Needs read access to nodes and pods. 0 turns it off.")
	f.BoolVar(&opts.ReportOnly, "report-only", false, "Keep reporting inventory, events and changes without running the scaling controller or writing Pod templates. Overrides --adjust-pod-spec.")
	f.BoolVar(&opts.AdjustPodSpec, "adjust-pod-spec", false, "Besides the replicas, write the CPU and memory Requests, the Limits the module manages and the Node Selector of the recommended node pool on the Pod template of a module in auto mode (a change of the template rolls the Pods of the workload). Needs patch on Deployments and StatefulSets: the default role does not give it (deploy/operator/rbac/role-pod-spec.yaml does, the Helm chart gives it with adjustPodSpec.enabled). Off, the operator writes the replicas and nothing else.")
	f.StringVar(&opts.Cluster, "cluster", "", "The name of the cluster this operator is for, as registered on the platform (lower-case letters, digits and -). The access key must be bound to it on the clusters page. Empty is the platform's default cluster. The KUBE_RES_FORESIGHT_CLUSTER environment variable is used when the flag is not given.")
	f.BoolVar(&opts.CollectEvents, "collect-events", true, "Read the events of the cluster, read-only, and report them to the platform (the platform can switch it off too). Turn it off here to leave the operator doing nothing but scaling.")
	f.BoolVar(&opts.CollectChanges, "collect-changes", true, "Watch the nodes, Pods, Deployments, StatefulSets and HPAs of the cluster, read-only, and report their state changes to the platform (the platform can switch it off too). Turn it off here to leave the operator doing nothing but scaling.")
	f.BoolVar(&opts.RegisterWorkloads, "register-workloads", true, "Look for the Deployments, StatefulSets and DaemonSets that carry the label kube-res-foresight.io/register=true and report them to the platform, which makes them modules (switched off) when the switch of the cluster is on. It lists nothing while that switch is off. Turn it off here to leave the operator doing nothing but scaling.")
	return cmd
}

// clusterNameOK is what a cluster name may be: the same lower-case letters, digits and - the platform registers it with.
var clusterNameOK = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)

// platformEndpoint reads the credential (and the CA bundle) the module sync uses to talk to the platform.
func platformEndpoint(opts *Options) (*controller.PlatformEndpoint, error) {
	credential := strings.TrimSpace(utils.ProjectEnv("KUBE_RES_FORESIGHT_PLATFORM_CREDENTIAL"))
	if opts.PlatformCredentialFile != "" {
		raw, err := os.ReadFile(opts.PlatformCredentialFile)
		if err != nil {
			return nil, fmt.Errorf("read the platform credential: %w", err)
		}
		credential = strings.TrimSpace(string(raw))
	}
	if !strings.Contains(credential, ":") {
		return nil, errors.New("the platform credential must be \"<access key>:<access secret>\": set --platform-credential-file or KUBE_RES_FORESIGHT_PLATFORM_CREDENTIAL")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if opts.PlatformCAFile != "" {
		pem, err := os.ReadFile(opts.PlatformCAFile)
		if err != nil {
			return nil, fmt.Errorf("read the platform CA bundle: %w", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, errors.New("the platform CA bundle holds no valid PEM certificate")
		}
		transport.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: pool}
	}
	return &controller.PlatformEndpoint{URL: opts.PlatformURL, Credential: credential, // the client only carries the highest timeout the platform may set; each request is bounded by the platform's setting (see
		// controller.SettingsStore), which can change while the operator runs
		Client: &http.Client{Timeout: timing.Seconds(timing.OperatorRequestTimeout.Max), Transport: transport}}, nil
}

// Run starts the manager and blocks until ctx ends.
func Run(ctx context.Context, opts *Options) error {
	if strings.TrimSpace(opts.PlatformURL) == "" {
		return errors.New("--platform-url is required: the operator scales the workloads of the platform's modules")
	}
	timezone.Apply() // log lines in the platform's zone
	ctrl.SetLogger(zap.New(zap.UseDevMode(false)))
	scheme, err := NewScheme()
	if err != nil {
		return err
	}
	cfg, err := ctrl.GetConfig()
	if err != nil {
		return fmt.Errorf("load the cluster configuration: %w", err)
	}
	mgrOpts := ctrl.Options{
		Scheme:                 scheme,
		Metrics:                metricsserver.Options{BindAddress: opts.MetricsAddr},
		HealthProbeBindAddress: opts.ProbeAddr,
		LeaderElection:         opts.LeaderElect,
		LeaderElectionID:       opts.LeaderID,
	}
	mgr, err := ctrl.NewManager(cfg, mgrOpts)
	if err != nil {
		return fmt.Errorf("create the manager: %w", err)
	}
	// the business metrics share the controller-runtime registry, so one endpoint serves both
	opMetrics := controller.NewMetrics(ctrlmetrics.Registry)
	// The time limits are system parameters of the platform: the operator asks for them and asks again from time to time. The flags are
	// the values it starts with and keeps while the platform has not answered.
	initial := timing.DefaultOperatorSettings()
	initial.SyncIntervalSeconds = int(opts.PlatformInterval / time.Second)
	initial.DecisionCacheTTLSeconds = int(opts.CacheTTL / time.Second)
	initial.ModuleCacheTTLSeconds = int(opts.ConfigCacheTTL / time.Second)
	initial.RecoverAnswers = opts.RecoverSuccesses
	settings := controller.NewSettingsStore(initial)
	cluster := strings.TrimSpace(opts.Cluster)
	if cluster == "" {
		cluster = strings.TrimSpace(utils.ProjectEnv("KUBE_RES_FORESIGHT_CLUSTER"))
	}
	if cluster != "" && (len(cluster) > 63 || !clusterNameOK.MatchString(cluster)) {
		return fmt.Errorf("--cluster %q is not a cluster name: lower-case letters, digits and -, starting and ending with a letter or digit", cluster)
	}
	platform := &controller.PlatformDecider{Metrics: opMetrics, Settings: settings, Cluster: cluster}
	// what the operator does is reported through an outbox: a report the platform cannot take now is kept and sent when it can
	outbox := &controller.Outbox{Sink: platform, InventorySink: platform, File: opts.ReportSpoolFile, Metrics: opMetrics}
	if err := outbox.Load(); err != nil {
		return err
	}
	endpoint, err := platformEndpoint(opts)
	if err != nil {
		return err
	}
	platform.Endpoint = endpoint
	if err := mgr.Add(outbox); err != nil {
		return fmt.Errorf("register the report outbox: %w", err)
	}
	if err := mgr.Add(&controller.SettingsRefresher{Store: settings, Platform: platform}); err != nil {
		return fmt.Errorf("register the platform settings refresh: %w", err)
	}
	if err := registerScaling(mgr, opts, platform, settings, outbox); err != nil {
		return err
	}
	if opts.InventoryInterval > 0 {
		// read through the API reader, not the cache: no informer over every Pod of the cluster for a read every few minutes
		runner := &controller.InventoryRunner{Reader: &controller.InventoryReader{Reader: mgr.GetAPIReader()}, Targets: platform, Queue: outbox, Interval: opts.InventoryInterval}
		if err := mgr.Add(runner); err != nil {
			return fmt.Errorf("register the inventory reader: %w", err)
		}
	}
	if opts.CollectEvents {
		// the events of the cluster, read-only: on the elected replica, on its own, so nothing that scales a workload waits for it
		host, _ := os.Hostname()
		collector := &controller.EventCollector{Cache: mgr.GetCache(), Platform: platform, Operator: host,
			Refresh: func() time.Duration { return timing.Seconds(settings.Get().SettingsRefreshSeconds) }}
		if err := mgr.Add(collector); err != nil {
			return fmt.Errorf("register the event collector: %w", err)
		}
	}
	if opts.CollectChanges {
		// the state changes of the objects, read-only: on the elected replica, in a cache of its own that exists only while the platform says to collect
		host, _ := os.Hostname()
		changes := &controller.ChangeCollector{Config: cfg, Scheme: scheme, Platform: platform, Operator: host,
			Refresh: func() time.Duration { return timing.Seconds(settings.Get().SettingsRefreshSeconds) }}
		if err := mgr.Add(changes); err != nil {
			return fmt.Errorf("register the change collector: %w", err)
		}
	}
	if opts.RegisterWorkloads {
		// the workloads that ask to be registered as modules, read-only, on the elected replica and on its own; it lists nothing until the platform's switch for the cluster is on
		host, _ := os.Hostname()
		registrar := &controller.WorkloadRegistrar{Reader: mgr.GetAPIReader(), Platform: platform, Operator: host, Namespace: opts.Namespace}
		if err := mgr.Add(registrar); err != nil {
			return fmt.Errorf("register the workload registrar: %w", err)
		}
	}
	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		return err
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		return err
	}
	return mgr.Start(ctx)
}

// Only this runnable owns workload writes, including cached decisions and fallback.
func registerScaling(mgr ctrl.Manager, opts *Options, platform *controller.PlatformDecider, settings *controller.SettingsStore, outbox *controller.Outbox) error {
	if opts.ReportOnly {
		ctrl.Log.Info("report-only mode: workload scaling and Pod template writes disabled")
		return nil
	}
	opMetrics := platform.Metrics
	cachePolicy := settings.CachePolicy()
	cachedPlatform := &controller.CachingDecider{Inner: platform, Policy: cachePolicy, Source: settings.CachePolicy, Metrics: opMetrics}
	applier := &controller.Applier{Client: mgr.GetClient(), Decider: cachedPlatform, Reporter: outbox, Metrics: opMetrics, AdjustPodSpec: opts.AdjustPodSpec}
	moduleSync := &controller.ModuleSync{Applier: applier, Platform: platform, Interval: opts.PlatformInterval, Settings: settings, Namespace: opts.Namespace,
		Cache: controller.ModuleCache{Policy: cachePolicy, Source: settings.CachePolicy}, Decisions: cachedPlatform, State: &controller.StateFile{Path: opts.StateFile}}
	if err := moduleSync.Restore(); err != nil {
		// a state that cannot be read is not a reason to stop: the operator starts empty and holds the replicas until the platform answers
		ctrl.Log.Info("could not restore the state of the operator, starting without it", "error", err.Error())
	}
	if err := mgr.Add(moduleSync); err != nil {
		return fmt.Errorf("register the platform module sync: %w", err)
	}
	return nil
}
