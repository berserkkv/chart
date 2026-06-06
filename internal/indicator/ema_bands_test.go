package indicator

import (
	"math"
	"testing"

	"chart/internal/types"
)

func TestConfigForInterval(t *testing.T) {
	cases := []struct {
		interval types.Interval
		length   int
		bottom   float64
		top      float64
	}{
		{types.Interval1h, 168, 0.94, 1.06},
		{types.Interval4h, 180, 0.80, 1.20},
		{types.Interval6h, 100, 0.95, 1.05},
		{types.Interval12h, 100, 0.95, 1.05},
		{types.Interval1d, 365, 0.50, 2.00},
	}

	for _, tc := range cases {
		cfg := ConfigForInterval(tc.interval)
		if cfg.Length != tc.length || cfg.BottomMult != tc.bottom || cfg.TopMult != tc.top {
			t.Fatalf("%s: got %+v want length=%d bottom=%v top=%v", tc.interval, cfg, tc.length, tc.bottom, tc.top)
		}
	}
}

func TestComputeAdaptiveEMABands(t *testing.T) {
	candles := make([]types.Candle, 200)
	for i := range candles {
		closePx := 100.0 + float64(i)
		candles[i] = types.Candle{
			OpenTime: int64(i) * 3_600_000,
			Close:    closePx,
		}
	}

	bands := ComputeAdaptiveEMABands(candles, types.Interval1h)
	if len(bands) != len(candles) {
		t.Fatalf("bands length %d != candles %d", len(bands), len(candles))
	}

	last := bands[len(bands)-1]
	if math.IsNaN(last.BaseEMA) || last.BaseEMA <= 0 {
		t.Fatalf("expected valid EMA on last bar, got %v", last.BaseEMA)
	}
	if last.BottomLine != last.BaseEMA*0.94 {
		t.Fatalf("bottom line mismatch: %v", last.BottomLine)
	}
	if last.TopLine != last.BaseEMA*1.06 {
		t.Fatalf("top line mismatch: %v", last.TopLine)
	}
}
