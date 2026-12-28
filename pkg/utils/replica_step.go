package utils

// NextReplicaCount applies only the per-action pace to a bounded target. Readiness,
// cooldowns, ownership and expiration are checked by the executing controller.
func NextReplicaCount[T ~int | ~int32](current, target, up, down T) T {
	if target > current && up > 0 && target-current > up {
		return current + up
	}
	if target < current && down > 0 && current-target > down {
		return current - down
	}
	return target
}
