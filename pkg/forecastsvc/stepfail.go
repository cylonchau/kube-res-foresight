package forecastsvc

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/model"
)

// stepError is a reason a step could not run, said in its own words while a caller can still tell its kind with errors.Is.
type stepError struct {
	msg  string
	kind error
}

func (e *stepError) Error() string { return e.msg }
func (e *stepError) Unwrap() error { return e.kind }

// ErrNoAlgorithm means no algorithm of the platform is switched on.
var ErrNoAlgorithm error = &stepError{"no algorithm is enabled", ErrNotConfigured}

// modeWords is what decides a module, in the words of a reason.
func modeWords(m *model.ForecastModule) string {
	switch m.ActiveStrategy() {
	case model.StrategyPeriods:
		return "the time period strategy"
	case model.StrategyTriggers:
		return "the metric trigger strategy"
	case model.StrategyFixed:
		return "the fixed replicas strategy"
	}
	switch {
	case m.FollowsRule():
		return "the recommendation mode"
	}
	return "the forecast mode"
}

// notForecasting is why nothing of the algorithms runs on a module: it is not in the forecast mode. It says nothing about the algorithms themselves, which may well be switched on.
func notForecasting(m *model.ForecastModule) string {
	what := "it is decided by " + modeWords(m)
	if m.DecisionMode() == model.DecisionModeNone {
		what = "no decision mode is switched on"
	}
	return fmt.Sprintf("the module is not in the forecast mode (%s), so no algorithm runs on it; the results it already has stay readable", what)
}

// collectFailure is the tail of a reason about missing data: what the last cycle of the module said about reading the metric ("" when it said nothing).
func (s *Service) collectFailure(ctx context.Context, moduleID uint, metric string) string {
	if s.RunStates == nil {
		return ""
	}
	state, err := s.RunStates.RunState(ctx, moduleID)
	if err != nil || state.LastError == "" {
		return ""
	}
	mark := " collect " + metric + ": "
	at := strings.Index(state.LastError, mark)
	if at < 0 {
		return ""
	}
	said := state.LastError[at+len(mark):]
	// the errors of a cycle are joined by "; ": what follows belongs to another metric
	if end := strings.Index(said, "; "); end >= 0 {
		said = said[:end]
	}
	return "; the last cycle could not read it: " + clip(said, 220)
}

// ageWords is an age in the largest unit that says it.
func ageWords(d time.Duration) string {
	switch {
	case d >= 48*time.Hour:
		return fmt.Sprintf("%d days", int(d/(24*time.Hour)))
	case d >= 2*time.Hour:
		return fmt.Sprintf("%d hours", int(d/time.Hour))
	case d >= 2*time.Minute:
		return fmt.Sprintf("%d minutes", int(d/time.Minute))
	}
	return fmt.Sprintf("%d seconds", int(d/time.Second))
}

// noNewData is why a window of a series is empty: the series has older samples (the collection stopped bringing new ones), or it never had any.
func (s *Service) noNewData(ctx context.Context, series *model.MetricSeries, moduleID uint, metric string, to time.Time) error {
	latest, found, err := s.Samples.Latest(ctx, series.ID)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("%w: no stored samples for %s%s", ErrNotConfigured, metric, s.collectFailure(ctx, moduleID, metric))
	}
	return s.staleData(ctx, moduleID, metric, latest, to.Sub(latest))
}

// staleData is the reason a series has nothing recent enough to work on: when its newest sample is from, and what the last cycle said about reading it.
func (s *Service) staleData(ctx context.Context, moduleID uint, metric string, latest time.Time, age time.Duration) error {
	return fmt.Errorf("%w: no new %s data: the newest sample is from %s, %s ago%s", ErrStale, metric, latest.UTC().Format(time.RFC3339), ageWords(age), s.collectFailure(ctx, moduleID, metric))
}

// failures gathers why algorithms could not do a step: algorithms stopped by the same reason are said once.
type failures struct {
	order []string
	who   map[string][]string
}

func (f *failures) add(algorithm string, err error) {
	said := strings.TrimPrefix(err.Error(), ErrNothingToScore.Error()+": ")
	if f.who == nil {
		f.who = map[string][]string{}
	}
	if _, known := f.who[said]; !known {
		f.order = append(f.order, said)
	}
	f.who[said] = append(f.who[said], algorithm)
}

// String names at most three reasons, each with the algorithms it stopped.
func (f *failures) String() string {
	var parts []string
	for i, said := range f.order {
		if i == 3 {
			parts = append(parts, fmt.Sprintf("and %d more reason(s)", len(f.order)-i))
			break
		}
		parts = append(parts, strings.Join(f.who[said], ", ")+": "+said)
	}
	return clip(strings.Join(parts, " | "), 900)
}
