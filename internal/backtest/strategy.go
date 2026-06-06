package backtest

import (
	"chart/internal/types"
	"math"
)

// RunBandReversal simulates the bottom/top band reversal strategy.
//
// Long: setup bar touches or closes below bottom band; next bar closes above bottom → long.
// Short: setup bar touches or closes above top band; next bar closes below top → short.
// TP/SL use reward:risk ratio from entry, with stop at setup bar extreme.
func RunBandReversal(candles []types.Candle, bands []types.BandPoint, rewardRatio, riskRatio, initialCapital float64) types.BacktestResult {
	if len(candles) == 0 || len(bands) != len(candles) {
		return types.BacktestResult{}
	}
	if rewardRatio <= 0 {
		rewardRatio = 5
	}
	if riskRatio <= 0 {
		riskRatio = 2
	}
	if initialCapital <= 0 {
		initialCapital = 10000
	}

	rr := rewardRatio / riskRatio
	var trades []types.Trade
	var equityCurve []types.EquityPoint

	equity := initialCapital
	peak := equity
	maxDD := 0.0

	i := 1
	for i < len(candles)-1 {
		if inPosition(trades) {
			i++
			continue
		}

		setup := candles[i]
		confirm := candles[i+1]
		band := bands[i]
		if math.IsNaN(band.BottomLine) || math.IsNaN(band.TopLine) {
			i++
			continue
		}

		confirmBand := bands[i+1]
		if math.IsNaN(confirmBand.BottomLine) || math.IsNaN(confirmBand.TopLine) {
			i++
			continue
		}

		touchedBottom := setup.Low <= band.BottomLine || setup.Close <= band.BottomLine
		longConfirm := touchedBottom && confirm.Close > confirmBand.BottomLine

		touchedTop := setup.High >= band.TopLine || setup.Close >= band.TopLine
		shortConfirm := touchedTop && confirm.Close < confirmBand.TopLine

		var trade *types.Trade
		switch {
		case longConfirm && !shortConfirm:
			trade = newLongTrade(setup, confirm, rr)
		case shortConfirm && !longConfirm:
			trade = newShortTrade(setup, confirm, rr)
		case longConfirm && shortConfirm:
			// Ambiguous bar — skip.
			i++
			continue
		default:
			i++
			continue
		}

		if trade == nil {
			i++
			continue
		}

		// Entry fills at confirmation close — exits checked from the next bar onward.
		exitIdx := simulateExit(candles, i+2, trade)
		if exitIdx >= 0 {
			closeTrade(trade, candles[exitIdx])
		}

		if len(equityCurve) == 0 {
			equityCurve = append(equityCurve, types.EquityPoint{
				Time:    trade.EntryTime,
				Equity:  initialCapital,
				Drawdown: 0,
			})
		}

		trades = append(trades, *trade)

		if trade.ExitReason != types.ExitOpen {
			riskAmt := equity * (riskRatio / 100)
			if trade.PnLR >= 0 {
				equity += riskAmt * trade.PnLR
			} else {
				equity -= riskAmt
			}
			if equity > peak {
				peak = equity
			}
			dd := (peak - equity) / peak * 100
			if dd > maxDD {
				maxDD = dd
			}
			equityCurve = append(equityCurve, types.EquityPoint{
				Time:     trade.ExitTime,
				Equity:   equity,
				Drawdown: dd,
			})
		}

		if exitIdx > i+1 {
			i = exitIdx + 1
		} else {
			i += 2
		}
	}

	stats := computeStats(trades, equity, initialCapital, maxDD)
	return types.BacktestResult{
		Stats:       stats,
		Trades:      trades,
		EquityCurve: equityCurve,
		RewardRatio: rewardRatio,
		RiskRatio:   riskRatio,
	}
}

func inPosition(trades []types.Trade) bool {
	if len(trades) == 0 {
		return false
	}
	return trades[len(trades)-1].ExitReason == types.ExitOpen
}

func newLongTrade(setup, confirm types.Candle, rr float64) *types.Trade {
	entry := confirm.Close
	sl := setup.Low
	risk := entry - sl
	if risk <= 0 {
		return nil
	}
	tp := entry + rr*risk
	return &types.Trade{
		Side:       types.TradeLong,
		SignalTime: setup.OpenTime,
		EntryTime:  confirm.OpenTime,
		EntryPrice: entry,
		StopLoss:   sl,
		TakeProfit: tp,
	}
}

func newShortTrade(setup, confirm types.Candle, rr float64) *types.Trade {
	entry := confirm.Close
	sl := setup.High
	risk := sl - entry
	if risk <= 0 {
		return nil
	}
	tp := entry - rr*risk
	return &types.Trade{
		Side:       types.TradeShort,
		SignalTime: setup.OpenTime,
		EntryTime:  confirm.OpenTime,
		EntryPrice: entry,
		StopLoss:   sl,
		TakeProfit: tp,
	}
}

func simulateExit(candles []types.Candle, startIdx int, trade *types.Trade) int {
	for j := startIdx; j < len(candles); j++ {
		c := candles[j]
		switch trade.Side {
		case types.TradeLong:
			hitSL := c.Low <= trade.StopLoss
			hitTP := c.High >= trade.TakeProfit
			if hitSL && hitTP {
				closeTrade(trade, types.Candle{OpenTime: c.OpenTime, Close: trade.StopLoss})
				trade.ExitReason = types.ExitStopLoss
				return j
			}
			if hitSL {
				closeTrade(trade, types.Candle{OpenTime: c.OpenTime, Close: trade.StopLoss})
				trade.ExitReason = types.ExitStopLoss
				return j
			}
			if hitTP {
				closeTrade(trade, types.Candle{OpenTime: c.OpenTime, Close: trade.TakeProfit})
				trade.ExitReason = types.ExitTakeProfit
				return j
			}
		case types.TradeShort:
			hitSL := c.High >= trade.StopLoss
			hitTP := c.Low <= trade.TakeProfit
			if hitSL && hitTP {
				closeTrade(trade, types.Candle{OpenTime: c.OpenTime, Close: trade.StopLoss})
				trade.ExitReason = types.ExitStopLoss
				return j
			}
			if hitSL {
				closeTrade(trade, types.Candle{OpenTime: c.OpenTime, Close: trade.StopLoss})
				trade.ExitReason = types.ExitStopLoss
				return j
			}
			if hitTP {
				closeTrade(trade, types.Candle{OpenTime: c.OpenTime, Close: trade.TakeProfit})
				trade.ExitReason = types.ExitTakeProfit
				return j
			}
		}
	}
	trade.ExitReason = types.ExitOpen
	return -1
}

func closeTrade(trade *types.Trade, exit types.Candle) {
	trade.ExitTime = exit.OpenTime
	trade.ExitPrice = exit.Close

	switch trade.Side {
	case types.TradeLong:
		risk := trade.EntryPrice - trade.StopLoss
		if risk > 0 {
			trade.PnLPercent = (trade.ExitPrice - trade.EntryPrice) / trade.EntryPrice * 100
			trade.PnLR = (trade.ExitPrice - trade.EntryPrice) / risk
		}
	case types.TradeShort:
		risk := trade.StopLoss - trade.EntryPrice
		if risk > 0 {
			trade.PnLPercent = (trade.EntryPrice - trade.ExitPrice) / trade.EntryPrice * 100
			trade.PnLR = (trade.EntryPrice - trade.ExitPrice) / risk
		}
	}
}

func computeStats(trades []types.Trade, equity, initialCapital, maxDD float64) types.BacktestStats {
	stats := types.BacktestStats{}
	if len(trades) == 0 {
		return stats
	}

	var grossProfit, grossLoss float64
	var winRs, lossRs []float64

	for _, t := range trades {
		stats.TotalTrades++
		switch t.Side {
		case types.TradeLong:
			stats.LongTrades++
		case types.TradeShort:
			stats.ShortTrades++
		}

		if t.ExitReason == types.ExitOpen {
			stats.OpenTrades++
			continue
		}

		if t.PnLR >= 0 {
			stats.Wins++
			grossProfit += t.PnLR
			winRs = append(winRs, t.PnLR)
		} else {
			stats.Losses++
			grossLoss += math.Abs(t.PnLR)
			lossRs = append(lossRs, t.PnLR)
		}
		stats.NetR += t.PnLR
	}

	closed := stats.Wins + stats.Losses
	if closed > 0 {
		stats.WinRate = float64(stats.Wins) / float64(closed) * 100
	}
	if grossLoss > 0 {
		stats.ProfitFactor = grossProfit / grossLoss
	} else if grossProfit > 0 {
		stats.ProfitFactor = 999
	}
	if len(winRs) > 0 {
		var s float64
		for _, r := range winRs {
			s += r
		}
		stats.AvgWinR = s / float64(len(winRs))
	}
	if len(lossRs) > 0 {
		var s float64
		for _, r := range lossRs {
			s += r
		}
		stats.AvgLossR = s / float64(len(lossRs))
	}

	stats.NetReturnPct = (equity - initialCapital) / initialCapital * 100
	stats.MaxDrawdownPct = maxDD
	return stats
}
