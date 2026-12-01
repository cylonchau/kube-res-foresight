package clustersvc

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/cylonchau/kube-res-foresight/pkg/clusteragent"
	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// A HorizontalPodAutoscaler changes the replicas of a workload as the platform's operator does: when the operator reports that an autoscaler decided on another count, the
// change is kept among the scaling records of the module of that workload, with the autoscaler as its source. The change itself comes with the state changes of the cluster
// (the operator's collection of changes), which an operator and the platform can switch off; without it no autoscaler is recorded.

// ScalingRecorder keeps scaling records, each once for its record id.
type ScalingRecorder interface {
	SaveExecutionOnce(ctx context.Context, e *model.ScalingExecution) (bool, error)
}

// hpaStep is the replicas an autoscaler moved a workload from and to; ok is false for a change that moved nothing. An autoscaler that has not decided yet reports 0
// desired replicas: its first decision is read against the replicas the workload had.
func hpaStep(ch clusteragent.Change) (from, to int, ok bool) {
	if ch.Kind != clusteragent.KindHPA || ch.Type != "desired" {
		return 0, 0, false
	}
	to, err := strconv.Atoi(ch.To)
	if err != nil || to <= 0 {
		return 0, 0, false
	}
	from, err = strconv.Atoi(ch.From)
	if err != nil {
		return 0, 0, false
	}
	if from <= 0 && ch.Snapshot != nil && ch.Snapshot.Current != nil {
		from = int(*ch.Snapshot.Current)
	}
	return from, to, from > 0 && from != to
}

// recordHPA writes the scaling records of the autoscaler decisions among the changes, for the modules of the workloads they target. It is safe to repeat: the id of a record
// is made of the change and the module.
func (s *Service) recordHPA(ctx context.Context, c *model.Cluster, changes []clusteragent.Change) (int, error) {
	if s.Executions == nil || s.Modules == nil {
		return 0, nil
	}
	var modules []*model.ForecastModule
	made := 0
	for _, ch := range changes {
		from, to, ok := hpaStep(ch)
		if !ok || ch.Snapshot == nil {
			continue
		}
		kind, workload, ok := strings.Cut(ch.Snapshot.Target, "/")
		if !ok {
			continue
		}
		if modules == nil {
			var err error
			if modules, err = s.Modules.ListAll(ctx); err != nil {
				return made, err
			}
		}
		for _, m := range modules {
			ofCluster := m.Cluster == c.Name || (c.IsDefault && m.Cluster == "")
			if !ofCluster || m.Namespace != ch.Namespace || m.Workload != workload || (m.WorkloadKind != "" && m.WorkloadKind != kind) {
				continue
			}
			action := "ScaleUp"
			if to < from {
				action = "ScaleDown"
			}
			var reasons []string
			for _, r := range ch.Reasons {
				reasons = append(reasons, strings.TrimSpace(r.Reason+": "+r.Message))
			}
			at := ch.OccurredAt.UTC()
			if at.IsZero() {
				at = ch.ObservedAt.UTC()
			}
			now := s.now()
			id := clusteragent.Clip(fmt.Sprintf("hpa-%d-%s", m.ID, strings.TrimSpace(ch.RecordID)), 64)
			row := &model.ScalingExecution{CreatedAt: at, ReportedAt: &now, ModuleID: m.ID, Namespace: clusteragent.Clip(ch.Namespace, 253), Scaler: clusteragent.Clip(ch.Name, 253),
				TargetKind: clusteragent.Clip(kind, 32), TargetName: clusteragent.Clip(workload, 253), Current: from, Desired: to, Action: action, Result: model.ExecApplied,
				Reason: clusteragent.Clip(strings.Join(reasons, "; "), 512), RecordID: &id, Source: model.ScalingSourceHPA, HPAName: clusteragent.Clip(ch.Name, 253),
				HPAMetrics: clusteragent.Clip(strings.Join(ch.Snapshot.Metrics, "; "), 512)}
			if v := ch.Snapshot.Min; v != nil {
				row.HPAMin = int(*v)
			}
			if v := ch.Snapshot.Max; v != nil {
				row.HPAMax = int(*v)
			}
			if v := ch.Snapshot.Current; v != nil {
				row.HPAReplicas = int(*v)
			}
			created, err := s.Executions.SaveExecutionOnce(ctx, row)
			if err != nil {
				return made, err
			}
			if created {
				made++
			}
		}
	}
	return made, nil
}
