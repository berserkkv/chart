package binance

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"time"

	"chart/internal/types"
)

// ParseKline converts a Binance raw kline array into a Candle.
func ParseKline(raw RawKline) (types.Candle, error) {
	if len(raw) < 7 {
		return types.Candle{}, fmt.Errorf("invalid kline length %d", len(raw))
	}

	openTime, err := toInt64(raw[0])
	if err != nil {
		return types.Candle{}, err
	}
	open, err := toFloat(raw[1])
	if err != nil {
		return types.Candle{}, err
	}
	high, err := toFloat(raw[2])
	if err != nil {
		return types.Candle{}, err
	}
	low, err := toFloat(raw[3])
	if err != nil {
		return types.Candle{}, err
	}
	closePx, err := toFloat(raw[4])
	if err != nil {
		return types.Candle{}, err
	}
	volume, err := toFloat(raw[5])
	if err != nil {
		return types.Candle{}, err
	}
	closeTime, err := toInt64(raw[6])
	if err != nil {
		return types.Candle{}, err
	}

	return types.Candle{
		OpenTime:  openTime,
		Open:      open,
		High:      high,
		Low:       low,
		Close:     closePx,
		Volume:    volume,
		CloseTime: closeTime,
	}, nil
}

func toFloat(v interface{}) (float64, error) {
	switch t := v.(type) {
	case string:
		return strconv.ParseFloat(t, 64)
	case float64:
		return t, nil
	default:
		return 0, fmt.Errorf("unexpected float type %T", v)
	}
}

func toInt64(v interface{}) (int64, error) {
	switch t := v.(type) {
	case float64:
		return int64(t), nil
	case string:
		return strconv.ParseInt(t, 10, 64)
	default:
		return 0, fmt.Errorf("unexpected int type %T", v)
	}
}

// FetchAllHistory paginates backwards from now to collect maximum available history.
func (c *Client) FetchAllHistory(ctx context.Context, symbol string, interval types.Interval) ([]types.Candle, error) {
	var all []types.Candle
	var endTime int64

	for {
		raw, err := c.FetchKlines(ctx, KlineRequest{
			Symbol:    symbol,
			Interval:  string(interval),
			EndTime:   endTime,
			Limit:     maxKlineLimit,
		})
		if err != nil {
			return nil, err
		}
		if len(raw) == 0 {
			break
		}

		page := make([]types.Candle, 0, len(raw))
		for _, row := range raw {
			candle, err := ParseKline(row)
			if err != nil {
				return nil, err
			}
			page = append(page, candle)
		}

		// Binance returns ascending order; prepend older page before newer data.
		all = append(page, all...)

		oldest := page[0].OpenTime
		if oldest <= 0 {
			break
		}
		nextEnd := oldest - 1
		if endTime > 0 && nextEnd >= endTime {
			break
		}
		endTime = nextEnd

		if len(raw) < maxKlineLimit {
			break
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(120 * time.Millisecond):
		}
	}

	all = dedupeSortCandles(all)
	return all, nil
}

// FetchDelta fetches candles newer than sinceMs up to now.
func (c *Client) FetchDelta(ctx context.Context, symbol string, interval types.Interval, sinceMs int64) ([]types.Candle, error) {
	if sinceMs <= 0 {
		return c.FetchAllHistory(ctx, symbol, interval)
	}

	var all []types.Candle
	startTime := sinceMs + 1

	for {
		raw, err := c.FetchKlines(ctx, KlineRequest{
			Symbol:    symbol,
			Interval:  string(interval),
			StartTime: startTime,
			Limit:     maxKlineLimit,
		})
		if err != nil {
			return nil, err
		}
		if len(raw) == 0 {
			break
		}

		for _, row := range raw {
			candle, err := ParseKline(row)
			if err != nil {
				return nil, err
			}
			all = append(all, candle)
		}

		last := all[len(all)-1]
		startTime = last.OpenTime + 1

		if len(raw) < maxKlineLimit {
			break
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(120 * time.Millisecond):
		}
	}

	return dedupeSortCandles(all), nil
}

func dedupeSortCandles(candles []types.Candle) []types.Candle {
	if len(candles) == 0 {
		return candles
	}

	byTime := make(map[int64]types.Candle, len(candles))
	for _, c := range candles {
		byTime[c.OpenTime] = c
	}

	times := make([]int64, 0, len(byTime))
	for t := range byTime {
		times = append(times, t)
	}
	sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })

	out := make([]types.Candle, len(times))
	for i, t := range times {
		out[i] = byTime[t]
	}
	return out
}
