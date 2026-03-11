package service

import (
	"runtime"
	"sync"
)

type CollectorService struct {
	memStats *runtime.MemStats
	mu       sync.RWMutex
}

func NewCollectorService() *CollectorService {
	return &CollectorService{
		memStats: &runtime.MemStats{},
	}
}

func (c *CollectorService) Collect() {
	c.mu.Lock()
	defer c.mu.Unlock()
	runtime.ReadMemStats(c.memStats)
}

func (c *CollectorService) GetMemStats() runtime.MemStats {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return *c.memStats
}
