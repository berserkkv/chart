package types

// BacktestParams configures the band-reversal strategy simulation.
type BacktestParams struct {
	Symbol       string   `json:"symbol"`
	Interval     Interval `json:"interval"`
	RewardRatio  float64  `json:"rewardRatio"`
	RiskRatio    float64  `json:"riskRatio"`
	InitialCapital float64 `json:"initialCapital"`
}

// TradeSide is long or short.
type TradeSide string

const (
	TradeLong  TradeSide = "long"
	TradeShort TradeSide = "short"
)

// TradeExitReason describes how a position closed.
type TradeExitReason string

const (
	ExitTakeProfit TradeExitReason = "tp"
	ExitStopLoss   TradeExitReason = "sl"
	ExitOpen       TradeExitReason = "open"
)

// Trade is one simulated position.
type Trade struct {
	Side           TradeSide       `json:"side"`
	SignalTime     int64           `json:"signalTime"`
	EntryTime      int64           `json:"entryTime"`
	ExitTime       int64           `json:"exitTime,omitempty"`
	EntryPrice     float64         `json:"entryPrice"`
	StopLoss       float64         `json:"stopLoss"`
	TakeProfit     float64         `json:"takeProfit"`
	ExitPrice      float64         `json:"exitPrice,omitempty"`
	ExitReason     TradeExitReason `json:"exitReason,omitempty"`
	PnLPercent     float64         `json:"pnlPercent,omitempty"`
	PnLR           float64         `json:"pnlR,omitempty"`
}

// BacktestStats summarizes simulation performance.
type BacktestStats struct {
	TotalTrades   int     `json:"totalTrades"`
	LongTrades    int     `json:"longTrades"`
	ShortTrades   int     `json:"shortTrades"`
	Wins          int     `json:"wins"`
	Losses        int     `json:"losses"`
	OpenTrades    int     `json:"openTrades"`
	WinRate       float64 `json:"winRate"`
	NetR          float64 `json:"netR"`
	NetReturnPct  float64 `json:"netReturnPct"`
	ProfitFactor  float64 `json:"profitFactor"`
	MaxDrawdownPct float64 `json:"maxDrawdownPct"`
	AvgWinR       float64 `json:"avgWinR"`
	AvgLossR      float64 `json:"avgLossR"`
}

// EquityPoint is one point on the equity curve.
type EquityPoint struct {
	Time    int64   `json:"time"`
	Equity  float64 `json:"equity"`
	Drawdown float64 `json:"drawdown"`
}

// BacktestResult is the full backtest payload.
type BacktestResult struct {
	Symbol       string        `json:"symbol"`
	Interval     Interval      `json:"interval"`
	RewardRatio  float64       `json:"rewardRatio"`
	RiskRatio    float64       `json:"riskRatio"`
	Stats        BacktestStats `json:"stats"`
	Trades       []Trade       `json:"trades"`
	EquityCurve  []EquityPoint `json:"equityCurve"`
}
