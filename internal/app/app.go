package app

import (
	"context"
	"gcAnalyzer/internal/config"
	"gcAnalyzer/internal/service"
	"gcAnalyzer/internal/web/router"
	"log"
	"net/http"
	"time"
)

func Run() {
	cfg := config.NewConfig()
	collector := service.NewCollectorService()
	memStats := service.NewMemStats()
	ctx := context.Background()
	ticker := time.NewTicker(cfg.Ticker)
	defer ticker.Stop()
	go func() {
		for {
			select {
			case <-ticker.C:
				collector.Collect()
				m := collector.GetMemStats()
				memStats.UpdateMemStats(m)
			case <-ctx.Done():
				return
			}
		}
	}()

	server := router.RegisterRoutes()
	log.Println(http.ListenAndServe(cfg.Host+":"+cfg.Port, server))
}
