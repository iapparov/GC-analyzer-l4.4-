package app

import (
	"context"
	"gcAnalyzer/internal/config"
	"gcAnalyzer/internal/service"
	"gcAnalyzer/internal/web/router"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

func Run() {
	cfg := config.NewConfig()
	collector := service.NewCollectorService()
	reg := prometheus.NewRegistry()
	memStats := service.NewMemStats(reg)

	ctx, cancel := context.WithCancel(context.Background())
	ticker := time.NewTicker(cfg.Ticker)
	updater(ctx, collector, memStats, ticker)

	server := &http.Server{
		Addr:    cfg.Host + ":" + cfg.Port,
		Handler: router.RegisterRoutes(reg),
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Println("Server started on " + cfg.Host + ":" + cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	<-quit
	log.Println("Shutdown signal received")

	cancel()
	ticker.Stop()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server stopped gracefully")
}

func updater(ctx context.Context, collector *service.CollectorService, memStats *service.MemStats, ticker *time.Ticker) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				log.Println("Updater stopped")
				return
			case <-ticker.C:
				collector.Collect()
				m := collector.GetMemStats()
				memStats.UpdateMemStats(m)
			}
		}
	}()
}
