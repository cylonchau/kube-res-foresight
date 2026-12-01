package decision

import (
	"math"
	"strconv"
)

// MemoryText writes an amount of memory for a reason a person reads: GiB or MiB with at most two decimals ("1.95 GiB", "512 MiB").
func MemoryText(bytes int64) string {
	value, unit := float64(bytes)/(1<<20), " MiB"
	if value >= 1024 {
		value, unit = value/1024, " GiB"
	}
	return strconv.FormatFloat(math.Round(value*100)/100, 'f', -1, 64) + unit
}
