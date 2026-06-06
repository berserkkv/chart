package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"chart/internal/api"
	"chart/internal/binance"
	"chart/internal/cache"
	"chart/internal/service"
	"chart/internal/types"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	dbPath := flag.String("db", cache.DefaultDBPath(), "SQLite database path")
	webDir := flag.String("web", "web", "Static web assets directory")
	flag.Parse()

	store, err := cache.Open(*dbPath)
	if err != nil {
		log.Fatalf("open cache: %v", err)
	}
	defer store.Close()

	client := binance.NewClient()
	charts := service.NewChartService(client, store)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	charts.Warmup(ctx,
		[]string{"BTCUSDT", "ETHUSDT"},
		[]types.Interval{types.Interval1h, types.Interval4h, types.Interval1d},
	)

	mux := http.NewServeMux()
	api.NewHandler(charts).Register(mux)
	mux.Handle("/", http.FileServer(http.Dir(*webDir)))

	server := &http.Server{
		Addr:              *addr,
		Handler:           api.CORSMiddleware(mux),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("chart server listening on http://localhost%s", *addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = server.Shutdown(shutdownCtx)
	log.Println("server stopped")
}
