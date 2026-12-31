package utils

import "testing"

func TestNormalizeYearRange(t *testing.T) {
	tests := []struct {
		name             string
		from, to         int
		min, max         int
		wantFrom, wantTo int
	}{
		{"untouched range is unset", 1500, 1900, 1500, 1900, 0, 0},
		{"range beyond the limits is unset", 1000, 9999, 1500, 1900, 0, 0},
		{"both bounds narrowed", 1600, 1700, 1500, 1900, 1600, 1700},
		{"only the lower bound narrowed", 1600, 1900, 1500, 1900, 1600, 0},
		{"only the upper bound narrowed", 1500, 1700, 1500, 1900, 0, 1700},
		{"reversed bounds are reordered", 1800, 1600, 1500, 1900, 1600, 1800},
		{"range collapsed on the lower limit", 1500, 1500, 1500, 1900, 0, 1500},
		{"range collapsed on the upper limit", 1900, 1900, 1500, 1900, 1900, 0},
		{"no published limits", 1600, 1700, 0, 0, 0, 0},
		{"one published limit missing", 1600, 1700, 1500, 0, 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, to := NormalizeYearRange(tt.from, tt.to, tt.min, tt.max)
			if from != tt.wantFrom || to != tt.wantTo {
				t.Errorf("range = (%d, %d), want (%d, %d)", from, to, tt.wantFrom, tt.wantTo)
			}
		})
	}
}

func TestParseYearBoundFallsBackForMissingAndMalformedValues(t *testing.T) {
	for _, raw := range []string{"", "  ", "abc", "12.5"} {
		if got := ParseYearBound(raw, 1500); got != 1500 {
			t.Errorf("ParseYearBound(%q) = %d, want the limit", raw, got)
		}
	}
	if got := ParseYearBound(" 1600 ", 1500); got != 1600 {
		t.Errorf("ParseYearBound = %d, want 1600", got)
	}
}
