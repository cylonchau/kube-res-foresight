package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"math"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// The two tools of module management: what the settings of a module are, mean and do (get_module_settings), and how the module runs now and why (get_module_state). The
// words of a setting are written here, once, for the model to explain from; the values and the state are read from the platform, so the model quotes and never guesses.

// moduleSetting is one setting of a module as the assistant tells it.
type moduleSetting struct {
	Group string `json:"group"`
	Key   string `json:"key"`
	// Name is what the console calls the setting, in the language of the question, so an answer can point at it.
	Name  string `json:"name"`
	Value any    `json:"value"`
	// From says where the value in force comes from: "module" (set on the module), "default" (nothing is set: the platform's default or the system parameter named in
	// Meaning applies) or "none" (nothing is set and nothing applies).
	From    string `json:"from"`
	Meaning string `json:"meaning"`
}

// settingsOf are the settings of a module with their meaning and what changing them does.
func settingsOf(m *model.ForecastModule) []moduleSetting {
	var out []moduleSetting
	add := func(group, key, name string, value any, from, meaning string) {
		out = append(out, moduleSetting{Group: group, Key: key, Name: name, Value: value, From: from, Meaning: meaning})
	}
	// set reports a figure of which 0 means "nothing set here", with what applies then
	set := func(group, key, name string, v float64, otherwise, meaning string) {
		if v == 0 {
			add(group, key, name, nil, otherwise, meaning)
			return
		}
		if v == math.Trunc(v) {
			add(group, key, name, int64(v), "module", meaning)
			return
		}
		add(group, key, name, v, "module", meaning)
	}

	add("basic", "enabled", "启用", m.Enabled, "module", "A disabled module collects, calculates and applies nothing.")
	add("basic", "mode", "运行模式", m.Mode, "module",
		"What the platform may do: observe = collect only, no recommendation; recommend = show recommendations; admission = also set CPU/memory Requests (and managed Limits, node pool) of new Pods through Kyverno; auto = also let the operator change the replicas. admission and auto need the platform switches forecast.allow_admission_mode / forecast.allow_auto_mode.")
	add("decision", "decision_mode", "决策方式", m.DecisionMode(), "module",
		"What decides the replicas and the Pod spec, one at a time: algorithm = forecast mode; recommend = recommendation mode (fixed formula over P90/P95/P99 of the real use); strategy:periods / strategy:triggers / strategy:fixed_replicas = a strategy; none = nothing decides, only data is collected.")

	set("bounds", "min_replicas", "最小副本数", float64(m.MinReplicas), "none", "The floor of the replicas; every decision is held to it. 0 = no floor.")
	set("bounds", "max_replicas", "最大副本数", float64(m.MaxReplicas), "none", "The most the module may be scaled out to; every decision is held to it. A module cannot be enabled without it.")
	set("bounds", "min_cpu_milli", "CPU 下限（毫核）", float64(m.MinCPUMilli), "none", "A recommended CPU Requests below it is raised to it; admission refuses a value outside the bounds.")
	set("bounds", "max_cpu_milli", "CPU 上限（毫核）", float64(m.MaxCPUMilli), "none", "A recommended CPU Requests above it is cut to it.")
	set("bounds", "min_memory_bytes", "内存下限（字节）", float64(m.MinMemoryBytes), "none", "A recommended memory Requests below it is raised to it.")
	set("bounds", "max_memory_bytes", "内存上限（字节）", float64(m.MaxMemoryBytes), "none", "A recommended memory Requests above it is cut to it.")
	set("bounds", "floor_cpu_factor", "CPU 保底系数", m.FloorCPUFactor, "none", "The floor a recommended CPU Requests is held to is the CPU floor times this (1000m x 0.5 = 500m); the floor set is never changed by a recommendation. 0 = the floor as it is.")
	set("bounds", "floor_memory_factor", "内存保底系数", m.FloorMemoryFactor, "none", "As the CPU one, for memory (2Gi x 0.75 = 1.5Gi). 0 = the floor as it is.")

	set("pace", "scale_up_max_step", "扩容单次最大步长", float64(m.ScaleUpMaxStep), "none", "The most replicas one scale-up adds; the rest follows in later actions. 0 = no limit.")
	set("pace", "scale_down_max_step", "缩容单次最大步长", float64(m.ScaleDownMaxStep), "none", "The most replicas one scale-down removes. 0 = no limit.")
	set("pace", "scale_up_cooldown_seconds", "扩容冷却（秒）", float64(m.ScaleUpCooldownSeconds), "none",
		"A scale-up waits until this long after the module's last scaling action, whatever asks for it (urgent and bound corrections too). 0 = none.")
	set("pace", "scale_down_cooldown_seconds", "缩容冷却（秒）", float64(m.ScaleDownCooldownSeconds), "none", "A scale-down waits until this long after the module's last scaling action. 0 = none.")
	set("pace", "recover_cycles", "恢复观察周期数", float64(m.RecoverCycles), "default", "Forecast mode: how many healthy cycles in a row a figure that was degraded waits before the forecast decides it again.")

	set("fallback", "fallback_replicas", "降级默认副本数", float64(m.FallbackReplicas), "none",
		"Used when the way that should decide cannot: the platform recommends it (forecast mode), and the operator moves up to it, never down, once the platform has been unreachable past the hold. 0 = the replicas stay.")
	set("fallback", "fallback_cpu_milli", "降级默认 CPU（毫核）", float64(m.FallbackCPUMilli), "none", "The CPU Requests taken when the forecast cannot give one. 0 = the workload keeps its own.")
	set("fallback", "fallback_memory_bytes", "降级默认内存（字节）", float64(m.FallbackMemoryBytes), "none", "The memory Requests taken when the forecast cannot give one. 0 = the workload keeps its own.")
	set("fallback", "ttl_seconds", "推荐有效期（秒）", float64(m.TTLSeconds), "default", "How long a recommendation stays valid; past it nothing may act on it and the module reads as expired.")

	set("recommendation mode", "rec_window_minutes", "统计时间窗口（分钟）", float64(m.RecWindowMinutes), "default",
		"The use the percentiles are read over (1, 7, 15 or 30 days). Unset follows the system parameter analysis.baseline_days.")
	set("recommendation mode", "rec_coverage_percent", "数据覆盖率（%）", float64(m.RecCoveragePercent), "default",
		"The share of the statistics window that must have data before the recommendation mode gives any figure. Unset follows the system parameter analysis.coverage_medium_percent. Under the platform's share the figures are provisional: they may be raised, never lowered.")
	caliber := m.RecCaliber
	if caliber == "" {
		caliber = "MAX"
	}
	add("recommendation mode", "rec_caliber", "计算口径", caliber, "module",
		"P90, P95 or P99: that percentile of the use divided by its target share gives the need. MAX: the largest of the three needs (not the highest sample). It also is the basis of the resource class and node pool.")
	set("recommendation mode", "rec_p90_target", "P90 目标占比", m.RecP90Target, "default", "The share of the Requests the P90 use should take (0.8 = 80%): Requests = use / share; smaller recommends more. Unset follows analysis.rec_p90_target_percent.")
	set("recommendation mode", "rec_p95_target", "P95 目标占比", m.RecP95Target, "default", "As the P90 share, for P95. Unset follows analysis.rec_p95_target_percent.")
	set("recommendation mode", "rec_p99_target", "P99 目标占比", m.RecP99Target, "default", "As the P90 share, for P99 (may be above 100%: the Limits carry a short excess). Unset follows analysis.rec_p99_target_percent.")
	set("recommendation mode", "rec_sustain_minutes", "持续使用量窗口（分钟）", float64(m.RecSustainMinutes), "default", "Only use held this long counts, so short spikes do not size the Pod. Unset follows the system setting.")
	set("recommendation mode", "rec_cpu_request_headroom", "CPU Requests 余量", m.RecCPURequestHeadroom, "none", "The need is multiplied by 1 + this share.")
	set("recommendation mode", "rec_memory_request_headroom", "内存 Requests 余量", m.RecMemoryRequestHeadroom, "none", "The need is multiplied by 1 + this share.")
	set("recommendation mode", "rec_cpu_limit_factor", "CPU Limits 系数", m.RecCPULimitFactor, "default", "Recommended Limits = max(Requests, P99 use x factor). Unset follows the system setting (120%).")
	set("recommendation mode", "rec_memory_limit_factor", "内存 Limits 系数", m.RecMemoryLimitFactor, "default", "As the CPU one, for memory.")
	set("recommendation mode", "rec_limit_guard", "Limits 峰值占比上限", m.RecLimitGuard, "default", "The replicas are never so few that the P99 use goes above this share of the Limits.")

	add("forecast mode", "predict_mode", "预测方式", m.PredictMode, "module", "dynamic = the algorithm with the best score decides; fixed = one named algorithm; none = no algorithm, the defaults are used.")
	set("forecast mode", "lookback_hours", "历史范围（小时）", float64(m.LookbackHours), "default", "How much history is kept and trained on; it must hold the least data the algorithms need.")
	set("forecast mode", "horizon_minutes", "预测提前量（分钟）", float64(m.HorizonMinutes), "default", "How far ahead every algorithm forecasts.")
	set("forecast mode", "step_seconds", "采样步长（秒）", float64(m.StepSeconds), "default", "The time grid of the dataset; unset follows each metric's query step.")
	set("forecast mode", "run_interval_minutes", "运行间隔（分钟）", float64(m.RunIntervalMinutes), "default", "How often the module is collected and forecast; 0 = every task cycle.")
	set("forecast mode", "min_score", "算法最低评分", m.MinScore, "none", "An algorithm below this score does not decide; with none above it the module degrades.")
	set("forecast mode", "headroom_ratio", "推荐值系数", m.HeadroomRatio, "default", "The forecast peak is multiplied by it.")
	set("forecast mode", "target_utilization", "容量保留系数", m.TargetUtilization, "default", "The share of a Pod's capacity the replicas are sized for.")
	set("forecast mode", "max_shortfall", "预测偏差上限", m.MaxShortfall, "default", "How far a forecast may fall short before it is set aside.")
	set("forecast mode", "max_missing_ratio", "最大缺失比例", m.MaxMissingRatio, "default", "A history with more missing than this is not forecast on.")

	set("limits at admission", "limit_cpu_ratio", "CPU limit 系数（准入）", m.LimitCPURatio, "none", "Admission sets the CPU Limits of a new Pod to Requests x this; unset leaves the workload's Limits.")
	set("limits at admission", "limit_memory_ratio", "内存 limit 系数（准入）", m.LimitMemoryRatio, "none", "As the CPU one, for memory; 1 makes the Requests the OOM line.")
	set("protection", "oom_lookback_days", "OOM 追溯天数", float64(m.OOMLookbackDays), "default", "An OOM kill within these days keeps the memory at or above a floor.")
	set("protection", "oom_memory_uplift", "OOM 保护系数", m.OOMMemoryUplift, "default", "The floor is the largest evidence of the memory before the kill x this.")
	set("protection", "jvm_heap_pressure", "JVM 堆压力阈值", m.JVMHeapPressure, "none", "JVM heap used / max above it counts as pressure and holds scale-downs. 0 = off.")

	add("node pool", "resource_class", "资源类型", orDefault(m.ResourceClass, "auto"), "module",
		"auto = worked out from the memory per core of one Pod at the basis (CPU-intensive below 2 GiB, memory-intensive from 6, balanced between; GPU-intensive from the GPU use or GPU settings); or set by hand.")
	add("node pool", "node_pool_enabled", "节点池推荐", m.NodePoolEnabled, "module", "Whether the recommendation names a node pool of the class; the run mode decides whether the workload is moved there.")
	return out
}

func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

// stateMeanings and degradeRules are what the states of a module mean and when it degrades, for the model to explain a state with.
const stateMeanings = "disabled: switched off. observe: only collecting. failing: the newest cycles failed. waiting: no recommendation yet, or the recommendation mode waits for the calculation after a change. " +
	"expired: the newest recommendation is past its validity. degraded: a figure could not come from the way that should decide it (see the fields and their codes). uncertain: recommendation mode with too little history, shown only, not a fault. " +
	"operator_offline: auto mode and the operator has not been heard from for 5 minutes: the decision stands and nothing carries it out. idle: no decision mode on. normal: valid and made the way it should be."

const degradeRules = "Forecast mode degrades a figure when the forecast cannot give it: no_data, stale_data, insufficient_history, predictor_failed, predict_timeout, no_prediction, stale_prediction, no_eligible_model, low_score, no_forecast_metric, recovering (healthy again, waiting the recovery cycles). " +
	"Recommendation mode degrades only on a fault: rule_unavailable (no calculation for more than 30 minutes, or it cannot be read) and rule_no_data (the metrics gave no use at all). Too little history and the first calculation after a change are not degradations. " +
	"The operator degrades when it has no usable decision (platform unreachable past its cache and hold, or an expired decision); a hold for a cooldown or a step limit is neither a degradation nor a rollback. A rollback is a decided change that was not applied (an operator error, or another autoscaler controlling the target)."

// moduleTools are the tools of module management.
func (s *Service) moduleTools() []tool {
	named := func(ctx context.Context, args json.RawMessage) (*model.ForecastModule, error) {
		var a struct{ Module string }
		if err := parse(args, &a); err != nil {
			return nil, err
		}
		id, err := s.moduleByName(ctx, a.Module)
		if err != nil {
			return nil, err
		}
		return s.Modules.Get(ctx, id)
	}
	return []tool{
		{
			spec: ToolSpec{Name: "get_module_settings", Description: "The settings of one module: for each, its name in the console, the value in force, whether it is set on the module or a default applies, and what it means and does when changed. Use it for any question about what a setting is, how to set it or what setting it would do. Quote the values; do not guess a value or a meaning that is not here.",
				Parameters: object(map[string]any{"module": moduleProp}, "module")},
			run: func(ctx context.Context, args json.RawMessage) (toolResult, error) {
				m, err := named(ctx, args)
				if err != nil {
					return toolResult{}, err
				}
				return toolResult{Data: map[string]any{"module": m.Name, "workload": m.Namespace + "/" + m.WorkloadKind + "/" + m.Workload, "settings": namedFor(ctx, settingsOf(m))}}, nil
			},
		},
		{
			spec: ToolSpec{Name: "get_module_state", Description: "How one module runs now and why: its state with what each state means, the figures of its newest recommendation with where each came from, the degraded ones with their reason codes and sentences, what the decision rests on, the replicas now and wanted, the pace, the operator's last action and contact. Use it to say whether a module runs normally and what explains a problem.",
				Parameters: object(map[string]any{"module": moduleProp}, "module")},
			run: func(ctx context.Context, args json.RawMessage) (toolResult, error) {
				m, err := named(ctx, args)
				if err != nil {
					return toolResult{}, err
				}
				report, err := s.Forecast.ReportOf(ctx, m.ID)
				if err != nil {
					return toolResult{}, fmt.Errorf("the state of the module could not be read: %w", err)
				}
				return toolResult{Data: map[string]any{"report": report, "state_meanings": stateMeanings, "degradation_rules": degradeRules}}, nil
			},
		},
	}
}
