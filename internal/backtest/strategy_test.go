package backtest

import (
	"testing"

	"chart/internal/types"
)

func TestLongSignalAndTP(t *testing.T) {
	candles := []types.Candle{
		{OpenTime: 0, Open: 100, High: 101, Low: 99, Close: 100},
		{OpenTime: 1, Open: 95, High: 96, Low: 90, Close: 91},  // touches bottom
		{OpenTime: 2, Open: 92, High: 98, Low: 91, Close: 97},  // closes above bottom
		{OpenTime: 3, Open: 97, High: 120, Low: 96, Close: 110}, // hits TP
	}
	bands := []types.BandPoint{
		{BottomLine: 93, TopLine: 107},
		{BottomLine: 93, TopLine: 107},
		{BottomLine: 93, TopLine: 107},
		{BottomLine: 93, TopLine: 107},
	}

	res := RunBandReversal(candles, bands, 5, 2, 10000)
	if len(res.Trades) != 1 {
		t.Fatalf("expected 1 trade, got %d", len(res.Trades))
	}
	tr := res.Trades[0]
	if tr.Side != types.TradeLong {
		t.Fatalf("expected long, got %s", tr.Side)
	}
	if tr.ExitReason != types.ExitTakeProfit {
		t.Fatalf("expected tp exit, got %s", tr.ExitReason)
	}
}

func TestShortSignalAndSL(t *testing.T) {
	candles := []types.Candle{
		{OpenTime: 0, Open: 100, High: 101, Low: 99, Close: 100},
		{OpenTime: 1, Open: 105, High: 110, Low: 104, Close: 109}, // touches top
		{OpenTime: 2, Open: 108, High: 109, Low: 100, Close: 101},  // closes below top
		{OpenTime: 3, Open: 101, High: 115, Low: 100, Close: 114}, // hits SL
	}
	bands := []types.BandPoint{
		{BottomLine: 90, TopLine: 108},
		{BottomLine: 90, TopLine: 108},
		{BottomLine: 90, TopLine: 108},
		{BottomLine: 90, TopLine: 108},
	}

	res := RunBandReversal(candles, bands, 5, 2, 10000)
	if len(res.Trades) != 1 {
		t.Fatalf("expected 1 trade, got %d", len(res.Trades))
	}
	tr := res.Trades[0]
	if tr.Side != types.TradeShort {
		t.Fatalf("expected short, got %s", tr.Side)
	}
	if tr.ExitReason != types.ExitStopLoss {
		t.Fatalf("expected sl exit, got %s", tr.ExitReason)
	}
}
