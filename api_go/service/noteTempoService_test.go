package service

import "testing"

func TestValidTempo(t *testing.T) {
	cases := []struct {
		bpm, beats int
		want       bool
	}{
		{30, 1, true}, {250, 12, true}, {120, 4, true},
		{29, 4, false}, {251, 4, false}, {120, 0, false}, {120, 13, false}, {-120, 4, false},
	}
	for _, c := range cases {
		if got := validTempo(c.bpm, c.beats); got != c.want {
			t.Errorf("validTempo(%d, %d) = %v, want %v", c.bpm, c.beats, got, c.want)
		}
	}
}
