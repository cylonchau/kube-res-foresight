package utils

import (
	"math"
	"strconv"
)

// MemoryText writes an amount of memory for a reason a person reads: binary units with at most two decimals ("1.95 GiB", "512 MiB").
func MemoryText(bytes int64) string {
	value, unit := float64(bytes)/(1<<20), " MiB"
	if bytes > 0 && bytes < 1024 {
		return strconv.FormatInt(bytes, 10) + " B"
	}
	if bytes > 0 && bytes < 1<<20 {
		value, unit = float64(bytes)/1024, " KiB"
	} else if value >= 1024 {
		value, unit = value/1024, " GiB"
	}
	if value >= 1024 {
		value, unit = value/1024, " TiB"
	}
	return strconv.FormatFloat(math.Round(value*100)/100, 'f', -1, 64) + unit
}
