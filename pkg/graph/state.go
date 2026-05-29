package graph

import (
	"sync"
	"time"
)

type ExecutionRecord struct {
	ID        int64
	NodeID    string
	SessionID int64
	Status    string
	Duration  time.Duration
	CreatedAt time.Time
}

type StateTracker struct {
	mu       sync.RWMutex
	records  []ExecutionRecord
	counters map[string]int64
}

func NewStateTracker() *StateTracker {
	return &StateTracker{
		counters: make(map[string]int64),
	}
}

func (s *StateTracker) Record(record ExecutionRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = append(s.records, record)
	s.counters[record.Status]++
}

func (s *StateTracker) IncrementCounter(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counters[key]++
}

func (s *StateTracker) GetCounter(key string) int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.counters[key]
}

func (s *StateTracker) TotalRecords() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.records)
}

func (s *StateTracker) GetCounters() map[string]int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make(map[string]int64)
	for k, v := range s.counters {
		result[k] = v
	}
	return result
}