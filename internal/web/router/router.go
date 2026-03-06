package router

import (
	"gcAnalyzer/internal/web/handlers"
	"net/http"
	"net/http/pprof"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func RegisterRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("/debug/pprof/", http.HandlerFunc(pprof.Index))
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/gc/percent", handlers.SetGCHandler)
	return mux
}
