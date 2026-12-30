package main

import "testing"

func TestSleepRange(t *testing.T) {
	for _, tc := range []struct {
		value            string
		legacyMax        int
		wantMin, wantMax int
	}{
		{"0:0", 0, 0, 0},
		{"0:10", 0, 0, 10},
		{"5:10", 0, 5, 10},
		{"5:5", 0, 5, 5},
		{"0:0", 3, 0, 3},
		{"5:10", 3, 0, 3},
	} {
		o := Options{SleepRangeMs: tc.value, SleepMaxMs: tc.legacyMax}
		min, max, err := o.sleepRange()
		if err != nil || min != tc.wantMin || max != tc.wantMax {
			t.Errorf("sleep range %q with legacy max %d: got (%d, %d, %v), want (%d, %d, nil)",
				tc.value, tc.legacyMax, min, max, err, tc.wantMin, tc.wantMax)
		}
	}
}

func TestInvalidSleepRange(t *testing.T) {
	for _, value := range []string{"10:5", "-1:5", "0:-1", "-2:-1", "5", "1:2:3", "x:2", "1:y"} {
		if _, _, err := (Options{SleepRangeMs: value}).sleepRange(); err == nil {
			t.Errorf("expected an error for --sleep-range-ms %q", value)
		}
	}
}
