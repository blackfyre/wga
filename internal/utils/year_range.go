package utils

import (
	"strconv"
	"strings"
)

// ParseYearBound parses one submitted year bound. A missing or malformed value
// falls back to the given limit, so it never narrows a range.
func ParseYearBound(raw string, limit int) int {
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return limit
	}

	return value
}

// NormalizeYearRange clamps both bounds to the published limits and reorders a
// reversed pair. A bound at its own limit is returned as 0 (unset), because a
// range control submits its limits even when the visitor never moved it. Without
// published limits there is nothing to compare against, so both are unset.
func NormalizeYearRange(from int, to int, min int, max int) (int, int) {
	if min <= 0 || max <= 0 {
		return 0, 0
	}

	from = clampYear(from, min, max)
	to = clampYear(to, min, max)
	if from > to {
		from, to = to, from
	}
	if from == min {
		from = 0
	}
	if to == max {
		to = 0
	}

	return from, to
}

func clampYear(value int, min int, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}

	return value
}
