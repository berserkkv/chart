package service

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"chart/internal/backtest"
	"chart/internal/binance"
	"chart/internal/cache"
	"chart/internal/indicator"
	"chart/internal/types"
)

// ChartService orchestrates cache lookups, Binance sync, and indicator computation.
type ChartService struct {
	client *binance.Client
	store  *cache.Store

	mu    sync.Mutex
	locks map[string]*sync.Mutex
}

// NewChartService wires dependencies for chart data operations.
func NewChartService(client *binance.Client, store *cache.Store) *ChartService {
	return &ChartService{
		client: client,
		store:  store,
		locks:  make(map[string]*sync.Mutex),
	}
}

func (s *ChartService) lockKey(symbol string, interval types.Interval) string {
	return strings.ToUpper(symbol) + "|" + string(interval)
}

func (s *ChartService) pairLock(symbol string, interval types.Interval) *sync.Mutex {
	key := s.lockKey(symbol, interval)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.locks[key] == nil {
		s.locks[key] = &sync.Mutex{}
	}
	return s.locks[key]
}

// Sync ensures local cache is populated and up to date, returning sync metadata.
func (s *ChartService) Sync(ctx context.Context, symbol string, interval types.Interval) (types.SyncStatus, error) {
	symbol = strings.ToUpper(symbol)
	if !interval.Valid() {
		return types.SyncStatus{}, fmt.Errorf("unsupported interval %q", interval)
	}

	lock := s.pairLock(symbol, interval)
	lock.Lock()
	defer lock.Unlock()

	status := types.SyncStatus{Symbol: symbol, Interval: interval}

	latest, err := s.store.LatestOpenTime(symbol, interval)
	if err != nil {
		return status, err
	}

	var fetched []types.Candle
	if latest == 0 {
		log.Printf("cache miss %s %s — fetching full history", symbol, interval)
		fetched, err = s.client.FetchAllHistory(ctx, symbol, interval)
	} else {
		log.Printf("cache hit %s %s — syncing delta from %d", symbol, interval, latest)
		fetched, err = s.client.FetchDelta(ctx, symbol, interval, latest)
	}
	if err != nil {
		return status, err
	}

	if len(fetched) > 0 {
		if err := s.store.UpsertCandles(symbol, interval, fetched); err != nil {
			return status, err
		}
		_ = s.store.TouchSyncLog(symbol, interval, len(fetched))
	}

	meta, err := s.store.MetaFor(symbol, interval)
	if err != nil {
		return status, err
	}

	status.CachedCount = meta.Count
	status.OldestTime = meta.OldestTime
	status.LatestTime = meta.LatestTime
	status.NewFetched = len(fetched)
	status.TotalFetched = meta.Count
	return status, nil
}

// GetChart loads cached candles, syncs delta, and computes indicator bands.
func (s *ChartService) GetChart(ctx context.Context, symbol string, interval types.Interval) (types.ChartResponse, error) {
	if _, err := s.Sync(ctx, symbol, interval); err != nil {
		return types.ChartResponse{}, err
	}

	candles, err := s.store.LoadCandles(symbol, interval)
	if err != nil {
		return types.ChartResponse{}, err
	}

	cfg := indicator.ConfigForInterval(interval)
	bands := indicator.ComputeAdaptiveEMABands(candles, interval)

	return types.ChartResponse{
		Symbol:   strings.ToUpper(symbol),
		Interval: interval,
		Config:   cfg,
		Candles:  candles,
		Bands:    bands,
		SyncedAt: time.Now().UnixMilli(),
	}, nil
}

// RunBacktest syncs data and simulates the band-reversal strategy.
func (s *ChartService) RunBacktest(ctx context.Context, params types.BacktestParams) (types.BacktestResult, error) {
	symbol := strings.ToUpper(params.Symbol)
	if symbol == "" {
		symbol = "BTCUSDT"
	}
	if !params.Interval.Valid() {
		return types.BacktestResult{}, fmt.Errorf("unsupported interval %q", params.Interval)
	}

	chart, err := s.GetChart(ctx, symbol, params.Interval)
	if err != nil {
		return types.BacktestResult{}, err
	}

	result := backtest.RunBandReversal(
		chart.Candles,
		chart.Bands,
		params.RewardRatio,
		params.RiskRatio,
		params.InitialCapital,
	)
	result.Symbol = chart.Symbol
	result.Interval = chart.Interval
	return result, nil
}

// Warmup pre-syncs default symbols on startup.
func (s *ChartService) Warmup(ctx context.Context, symbols []string, intervals []types.Interval) {
	for _, sym := range symbols {
		for _, iv := range intervals {
			go func(symbol string, interval types.Interval) {
				ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
				defer cancel()
				if _, err := s.Sync(ctx, symbol, interval); err != nil {
					log.Printf("warmup sync failed %s %s: %v", symbol, interval, err)
					return
				}
				log.Printf("warmup complete %s %s", symbol, interval)
			}(sym, iv)
		}
	}
}
