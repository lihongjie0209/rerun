package run

import "testing"

func TestFormatBytes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		n    int64
		want string
	}{
		{0, "0"},
		{-1, "-1"},
		{512, "512"},
		{1024, "1k"},
		{64 << 20, "64m"},
		{2 << 30, "2g"},
		{1536, "1536"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()
			if got := formatBytes(tt.n); got != tt.want {
				t.Fatalf("formatBytes(%d)=%s, want %s", tt.n, got, tt.want)
			}
		})
	}
}

func TestFormatNanoCPUs(t *testing.T) {
	t.Parallel()
	if got := formatNanoCPUs(2_000_000_000); got != "2" {
		t.Fatalf("got %s", got)
	}
	if got := formatNanoCPUs(1_500_000_000); got != "1.5" {
		t.Fatalf("got %s", got)
	}
	if got := formatNanoCPUs(500_000_000); got != "0.5" {
		t.Fatalf("got %s", got)
	}
}

func TestFormatDuration(t *testing.T) {
	t.Parallel()
	tests := []struct {
		ns   int64
		want string
	}{
		{0, ""},
		{30_000_000_000, "30s"},
		{5_000_000_000, "5s"},
		{60_000_000_000, "1m"},
		{3_600_000_000_000, "1h"},
		{50_000_000, "50ms"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()
			if got := formatDuration(tt.ns); got != tt.want {
				t.Fatalf("got %s, want %s", got, tt.want)
			}
		})
	}
}
