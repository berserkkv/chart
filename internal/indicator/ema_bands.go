package indicator

import (
	"chart/internal/types"
	"math"
)

// ConfigForInterval returns Adaptive EMA Band settings per timeframe routing rules.
func ConfigForInterval(interval types.Interval) types.BandConfig {
	switch interval {
	case types.Interval1d:
		return types.BandConfig{Length: 365, BottomMult: 0.50, TopMult: 2.00}
	case types.Interval1h:
		return types.BandConfig{Length: 168, BottomMult: 0.94, TopMult: 1.06}
	case types.Interval4h:
		return types.BandConfig{Length: 180, BottomMult: 0.80, TopMult: 1.20}
	case types.Interval6h, types.Interval12h:
		return types.BandConfig{Length: 100, BottomMult: 0.95, TopMult: 1.05}
	default:
		return types.BandConfig{Length: 100, BottomMult: 0.95, TopMult: 1.05}
	}
}

// ComputeAdaptiveEMABands calculates Base EMA and multiplier bands for each candle.
func ComputeAdaptiveEMABands(candles []types.Candle, interval types.Interval) []types.BandPoint {
	if len(candles) == 0 {
		return nil
	}

	cfg := ConfigForInterval(interval)
	closes := make([]float64, len(candles))
	for i, c := range candles {
		closes[i] = c.Close
	}

	ema := computeEMA(closes, cfg.Length)
	out := make([]types.BandPoint, len(candles))

	for i, c := range candles {
		bp := types.BandPoint{Time: c.OpenTime}
		if !math.IsNaN(ema[i]) {
			bp.BaseEMA = ema[i]
			bp.BottomLine = ema[i] * cfg.BottomMult
			bp.TopLine = ema[i] * cfg.TopMult

			if c.Close <= bp.BottomLine {
				bp.Zone = "oversold"
			} else if c.Close >= bp.TopLine {
				bp.Zone = "overbought"
			}
		}
		out[i] = bp
	}

	return out
}

// computeEMA returns an EMA series seeded with an SMA over the first `length` bars.
func computeEMA(values []float64, length int) []float64 {
	n := len(values)
	out := make([]float64, n)
	for i := range out {
		out[i] = math.NaN()
	}
	if n == 0 || length <= 0 {
		return out
	}

	alpha := 2.0 / float64(length+1)

	if n < length {
		return out
	}

	var sum float64
	for i := 0; i < length; i++ {
		sum += values[i]
	}
	out[length-1] = sum / float64(length)

	for i := length; i < n; i++ {
		out[i] = alpha*values[i] + (1-alpha)*out[i-1]
	}

	return out
}
