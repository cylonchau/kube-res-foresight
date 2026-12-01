package model

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/cylonchau/kube-res-foresight/pkg/timezone"
)

// A decision version is read as the day the recommendation was made and its place among the ones of that day: V20261201-007 is the seventh recommendation of the module on
// 1 December 2026, in the platform's time zone. The count of all versions a module has had (Recommendation.Version) stays the key the records are linked by; it grows by
// hundreds a day and says nothing to a reader.

// VersionDay is the day part of the label of a recommendation made at a time.
func VersionDay(at time.Time) string {
	return "V" + at.In(timezone.Location()).Format("20060102") + "-"
}

// VersionLabelAfter is the label of a recommendation made at a time, after the one with the label previous ("" when there is none).
func VersionLabelAfter(previous string, at time.Time) string {
	day, n := VersionDay(at), 0
	if rest, ok := strings.CutPrefix(previous, day); ok {
		n, _ = strconv.Atoi(rest)
	}
	return fmt.Sprintf("%s%03d", day, n+1)
}
