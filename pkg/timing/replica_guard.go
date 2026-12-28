package timing

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const GuardPrefix = "analysis.guard_"

const (
	GuardLegacy = iota
	GuardHistory
	GuardDualMax
	GuardDualEmergency
)

var GuardParams = []Param{
	{Key: GuardPrefix + "profile", Default: GuardLegacy, Min: GuardLegacy, Max: GuardDualEmergency, Name: "Replica calculation (0 compatible, 1 history, 2 dual MAX, 3 dual MAX with emergency)", Remark: "0 preserves existing settings. History skips short jobs. Dual MAX compares history and short demand. Mode determines preview or publication."},
	{Key: GuardPrefix + "mode", Default: 0, Min: 0, Max: 2, Name: "Replica guard: Mode (0 off, 1 shadow, 2 apply)", Remark: "Recommendation mode only. Mode (0 off, 1 shadow, 2 apply) (0-2)."},
	{Key: GuardPrefix + "memory", Default: 0, Min: 0, Max: 1, Name: "Replica guard: Scalable memory (0 no, 1 yes)", Remark: "Recommendation mode only. Scalable memory (0 no, 1 yes) (0-1)."},
	{Key: GuardPrefix + "step", Default: 60, Min: 15, Max: 60, Name: "Replica guard: Sampling interval (s)", Remark: "Recommendation mode only. Sampling interval (s) (15-60)."},
	{Key: GuardPrefix + "fast", Default: 5, Min: 1, Max: 60, Name: "Replica guard: Short window (min)", Remark: "Recommendation mode only. Short window (min) (1-60)."},
	{Key: GuardPrefix + "medium", Default: 15, Min: 2, Max: 90, Name: "Replica guard: Medium window (min)", Remark: "Recommendation mode only. Medium window (min) (2-90)."},
	{Key: GuardPrefix + "slow", Default: 30, Min: 3, Max: 120, Name: "Replica guard: Long window (min)", Remark: "Recommendation mode only. Long window (min) (3-120)."},
	{Key: GuardPrefix + "coverage", Default: 80, Min: 50, Max: 100, Name: "Replica guard: Minimum coverage (%)", Remark: "Recommendation mode only. Minimum coverage (%) (50-100)."},
	{Key: GuardPrefix + "cpu_target", Default: 85, Min: 10, Max: 200, Name: "Replica guard: CPU target (% of request)", Remark: "Recommendation mode only. CPU target (% of request) (10-200)."},
	{Key: GuardPrefix + "memory_target", Default: 85, Min: 10, Max: 100, Name: "Replica guard: Memory target (% of request)", Remark: "Recommendation mode only. Memory target (% of request) (10-100)."},
	{Key: GuardPrefix + "cpu_alarm", Default: 95, Min: 0, Max: 300, Name: "Replica guard: CPU emergency (% of request, 0 off)", Remark: "Recommendation mode only. CPU emergency (% of request, 0 off) (0-300)."},
	{Key: GuardPrefix + "memory_alarm", Default: 90, Min: 0, Max: 100, Name: "Replica guard: Memory emergency (% of limit, 0 off)", Remark: "Recommendation mode only. Memory emergency (% of limit, 0 off) (0-100)."},
	{Key: GuardPrefix + "confirm", Default: 2, Min: 1, Max: 10, Name: "Replica guard: Confirmation cycles", Remark: "Recommendation mode only. Confirmation cycles (1-10)."},
	{Key: GuardPrefix + "points", Default: 2, Min: 2, Max: 10, Name: "Replica guard: Consecutive emergency points", Remark: "Recommendation mode only. Consecutive emergency points (2-10)."},
	{Key: GuardPrefix + "stable", Default: 0, Min: 0, Max: 240, Name: "Replica guard: Extra scale-in delay (min)", Remark: "Recommendation mode only. Extra delay after recovery (0-240 minutes, 0 disables the delay)."},
	{Key: GuardPrefix + "short", Default: 1, Min: 0, Max: 1, Name: "Replica guard: Short means (0 off, 1 on)", Remark: "Recommendation mode only. Short means (0 off, 1 on) (0-1)."},
}

type GuardSettings map[string]int

func GuardDefaults() GuardSettings {
	out := GuardSettings{}
	for _, p := range GuardParams {
		out[strings.TrimPrefix(p.Key, GuardPrefix)] = p.Default
	}
	return out
}

// Override accepts sparse per-module values. Missing keys inherit the platform value.
func (c GuardSettings) Override(raw string) error {
	if raw == "" {
		return nil
	}
	var overrides map[string]*int
	if err := json.Unmarshal([]byte(raw), &overrides); err != nil || overrides == nil {
		return errors.New("invalid rec_protection")
	}
	for key, v := range overrides {
		if v == nil {
			return fmt.Errorf("missing value for rec_protection parameter %q", key)
		}
		if err := c.Set(key, *v); err != nil {
			return err
		}
	}
	return nil
}

func (c GuardSettings) Set(key string, v int) error {
	for _, p := range GuardParams {
		if p.Key == GuardPrefix+key && v >= p.Min && v <= p.Max {
			c[key] = v
			return nil
		}
	}
	return fmt.Errorf("invalid rec_protection parameter %q", key)
}

// Effective resolves a single module after inheritance. Never mutate the shared
// defaults or the stored thresholds when disabling a path.
func (c GuardSettings) Effective() GuardSettings {
	out := GuardSettings{}
	for key, value := range c {
		out[key] = value
	}
	switch out["profile"] {
	case GuardHistory:
		out["mode"], out["short"], out["cpu_alarm"], out["memory_alarm"] = 0, 0, 0, 0
	case GuardDualMax:
		out["short"], out["cpu_alarm"], out["memory_alarm"] = 1, 0, 0
	case GuardDualEmergency:
		out["short"] = 1
	}
	return out
}

func (c GuardSettings) ValidWindows() bool {
	if c["step"] <= 0 {
		return false
	}
	if c["profile"] == GuardHistory {
		return true
	}
	if c["profile"] == GuardDualEmergency && c["cpu_alarm"] == 0 && (c["memory"] == 0 || c["memory_alarm"] == 0) {
		return false
	}

	return (c["profile"] >= GuardDualMax || c["short"] > 0 || c["cpu_alarm"] > 0 || c["memory"] == 1 && c["memory_alarm"] > 0) && 60%c["step"] == 0 && c["fast"] < c["medium"] && c["medium"] < c["slow"] && c["fast"]*60 >= 2*c["step"] && (c["profile"] == GuardDualMax || c["slow"]*60 >= c["points"]*c["step"])
}
