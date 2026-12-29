package decision

import "github.com/cylonchau/kube-res-foresight/pkg/utils"

// MemoryText formats memory in decision reasons using the same units as Operator reports.
func MemoryText(bytes int64) string {
	return utils.MemoryText(bytes)
}
