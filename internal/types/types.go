package types

import "time"

// Interval represents a supported Binance Futures kline interval.
type Interval string

const (
	Interval1h  Interval = "1h"
	Interval4h  Interval = "4h"
	Interval6h  Interval = "6h"
	Interval12h Interval = "12h"
	Interval1d  Interval = "1d"
)

// SupportedIntervals lists all timeframes exposed by the application.
var SupportedIntervals = []Interval{
	Interval1h,
	Interval4h,
	Interval6h,
	Interval12h,
	Interval1d,
}

// IntervalDuration returns the candle duration for an interval.
func (i Interval) Duration() time.Duration {
	switch i {
	case Interval1h:
		return time.Hour
	case Interval4h:
		return 4 * time.Hour
	case Interval6h:
		return 6 * time.Hour
	case Interval12h:
		return 12 * time.Hour
	case Interval1d:
		return 24 * time.Hour
	default:
		return time.Hour
	}
}

// Valid reports whether the interval is supported.
func (i Interval) Valid() bool {
	switch i {
	case Interval1h, Interval4h, Interval6h, Interval12h, Interval1d:
		return true
	default:
		return false
	}
}

// Candle is a single OHLCV bar from Binance Futures.
type Candle struct {
	OpenTime  int64   `json:"time"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	Volume    float64 `json:"volume"`
	CloseTime int64   `json:"closeTime"`
}

// BandConfig holds Adaptive EMA Band parameters for a timeframe group.
type BandConfig struct {
	Length      int
	BottomMult  float64
	TopMult     float64
}

// BandPoint is one computed indicator value aligned to a candle.
type BandPoint struct {
	Time       int64   `json:"time"`
	BaseEMA    float64 `json:"baseEma"`
	BottomLine float64 `json:"bottomLine"`
	TopLine    float64 `json:"topLine"`
	Zone       string  `json:"zone"` // "", "oversold", "overbought"
}

// ChartResponse is the payload served to the frontend.
type ChartResponse struct {
	Symbol   string      `json:"symbol"`
	Interval Interval    `json:"interval"`
	Config   BandConfig  `json:"config"`
	Candles  []Candle    `json:"candles"`
	Bands    []BandPoint `json:"bands"`
	SyncedAt int64       `json:"syncedAt"`
}

// SyncStatus reports cache/sync metadata.
type SyncStatus struct {
	Symbol       string   `json:"symbol"`
	Interval     Interval `json:"interval"`
	CachedCount  int      `json:"cachedCount"`
	OldestTime   int64    `json:"oldestTime"`
	LatestTime   int64    `json:"latestTime"`
	NewFetched   int      `json:"newFetched"`
	TotalFetched int      `json:"totalFetched"`
}
