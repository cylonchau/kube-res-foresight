package assistant

import "context"

type languageKey struct{}

// withLanguage notes the language of the question, so a tool can name things as the console of that language does.
func withLanguage(ctx context.Context, lang string) context.Context {
	return context.WithValue(ctx, languageKey{}, lang)
}

// englishSettingNames is what the English console calls each setting of get_module_settings; the Chinese names are written with the
// settings themselves. A test fails when a setting has none.
var englishSettingNames = map[string]string{
	"enabled":                     "Enabled",
	"mode":                        "Run mode",
	"decision_mode":               "Decision mode",
	"min_replicas":                "Minimum replicas",
	"max_replicas":                "Maximum replicas",
	"min_cpu_milli":               "CPU floor (millicores)",
	"max_cpu_milli":               "CPU ceiling (millicores)",
	"min_memory_bytes":            "Memory floor (bytes)",
	"max_memory_bytes":            "Memory ceiling (bytes)",
	"floor_cpu_factor":            "CPU floor coefficient",
	"floor_memory_factor":         "Memory floor coefficient",
	"scale_up_max_step":           "Largest step of one scale-up",
	"scale_down_max_step":         "Largest step of one scale-down",
	"scale_up_cooldown_seconds":   "Scale-up cooldown (seconds)",
	"scale_down_cooldown_seconds": "Scale-down cooldown (seconds)",
	"recover_cycles":              "Recovery observation cycles",
	"fallback_replicas":           "Fallback replicas",
	"fallback_cpu_milli":          "Fallback CPU (millicores)",
	"fallback_memory_bytes":       "Fallback memory (bytes)",
	"ttl_seconds":                 "Recommendation validity (seconds)",
	"rec_window_minutes":          "Statistics window (minutes)",
	"rec_coverage_percent":        "Data coverage (%)",
	"rec_caliber":                 "Calculation basis",
	"rec_p90_target":              "P90 target share",
	"rec_p95_target":              "P95 target share",
	"rec_p99_target":              "P99 target share",
	"rec_sustain_minutes":         "Sustained use window (minutes)",
	"rec_cpu_request_headroom":    "CPU Requests headroom",
	"rec_memory_request_headroom": "Memory Requests headroom",
	"rec_cpu_limit_factor":        "CPU Limits factor",
	"rec_memory_limit_factor":     "Memory Limits factor",
	"rec_limit_guard":             "Limits peak share ceiling",
	"predict_mode":                "Forecast method",
	"lookback_hours":              "History range (hours)",
	"horizon_minutes":             "Forecast horizon (minutes)",
	"step_seconds":                "Sampling step (seconds)",
	"run_interval_minutes":        "Run interval (minutes)",
	"min_score":                   "Minimum algorithm score",
	"headroom_ratio":              "Recommendation headroom",
	"target_utilization":          "Capacity reserve coefficient",
	"max_shortfall":               "Largest forecast shortfall",
	"max_missing_ratio":           "Largest missing share",
	"limit_cpu_ratio":             "CPU limit ratio (admission)",
	"limit_memory_ratio":          "Memory limit ratio (admission)",
	"oom_lookback_days":           "OOM lookback (days)",
	"oom_memory_uplift":           "OOM protection factor",
	"jvm_heap_pressure":           "JVM heap pressure threshold",
	"resource_class":              "Resource class",
	"node_pool_enabled":           "Node pool recommendation",
}

// namedFor gives the settings the names of the console the question was asked on.
func namedFor(ctx context.Context, settings []moduleSetting) []moduleSetting {
	if lang, _ := ctx.Value(languageKey{}).(string); lang != "en" {
		return settings
	}
	for i := range settings {
		if name, ok := englishSettingNames[settings[i].Key]; ok {
			settings[i].Name = name
		}
	}
	return settings
}
