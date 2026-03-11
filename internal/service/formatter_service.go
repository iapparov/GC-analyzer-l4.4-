package service

import (
	"runtime"

	"github.com/prometheus/client_golang/prometheus"
)

type MemStats struct {
	Alloc      prometheus.Gauge
	TotalAlloc prometheus.Gauge
	Mallocs    prometheus.Gauge
	Frees      prometheus.Gauge
	HeapAlloc  prometheus.Gauge
	HeapSys    prometheus.Gauge
	HeapIdle   prometheus.Gauge
	HeapInuse  prometheus.Gauge
	NumGC      prometheus.Gauge
	LastGC     prometheus.Gauge
}

func NewMemStats(reg *prometheus.Registry) *MemStats {
	m := &MemStats{}
	m.Alloc = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "go_memory_alloc_bytes",
		Help: "Currently allocated memory in bytes",
	})
	m.TotalAlloc = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "go_memory_total_bytes",
		Help: "Total memory allocated in bytes",
	})
	m.Mallocs = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "go_memory_mallocs",
		Help: "Number of memory allocated in bytes",
	})
	m.Frees = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "go_memory_frees",
		Help: "Number of free memory in bytes",
	})
	m.HeapAlloc = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "go_memory_heap_alloc_bytes",
		Help: "Allocated memory in bytes",
	})
	m.HeapSys = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "go_memory_heap_sys_bytes",
		Help: "Allocated memory in bytes",
	})
	m.HeapIdle = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "go_memory_heap_idle_bytes",
		Help: "Allocated memory in bytes",
	})
	m.HeapInuse = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "go_memory_heap_in_use_bytes",
		Help: "Allocated memory in bytes",
	})
	m.NumGC = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "go_memory_num_gc",
		Help: "Number of garbage collector runs",
	})
	m.LastGC = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "go_memory_last_gc_time_seconds",
		Help: "Last time of garbage collection runs",
	})
	reg.MustRegister(m.Alloc, m.TotalAlloc, m.Mallocs, m.Frees, m.HeapAlloc, m.HeapSys, m.HeapIdle, m.HeapInuse, m.NumGC, m.LastGC)
	return m
}

func (m *MemStats) UpdateMemStats(currentStats runtime.MemStats) {
	m.Alloc.Set(float64(currentStats.Alloc))
	m.TotalAlloc.Set(float64(currentStats.TotalAlloc))
	m.Mallocs.Set(float64(currentStats.Mallocs))
	m.Frees.Set(float64(currentStats.Frees))
	m.HeapAlloc.Set(float64(currentStats.HeapAlloc))
	m.HeapSys.Set(float64(currentStats.HeapSys))
	m.HeapIdle.Set(float64(currentStats.HeapIdle))
	m.HeapInuse.Set(float64(currentStats.HeapInuse))
	m.NumGC.Set(float64(currentStats.NumGC))
	m.LastGC.Set(float64(currentStats.LastGC) / 1e9)
}
