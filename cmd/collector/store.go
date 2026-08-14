// Package collector keeps a thread-safe in-memory snapshot of metric samples.
package collector

import (
	"encoding/json"
	"sort"
	"sync"
	"time"
)

type Store struct {
	mu      sync.RWMutex
	samples map[string]Sample
}

func NewStore() *Store {
	return &Store{samples: make(map[string]Sample)}
}

func (s *Store) Update(target string, samples []Sample) {
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, sample := range s.samples {
		if sample.Target == target {
			delete(s.samples, key)
		}
	}
	for _, sample := range samples {
		sample.Target = target
		if sample.Timestamp.IsZero() {
			sample.Timestamp = now
		}
		sample.Labels = cloneLabels(sample.Labels)
		s.samples[seriesKey(sample)] = sample
	}
}

func (s *Store) Snapshot() []Sample {
	s.mu.RLock()
	defer s.mu.RUnlock()
	samples := make([]Sample, 0, len(s.samples))
	for _, sample := range s.samples {
		sample.Labels = cloneLabels(sample.Labels)
		samples = append(samples, sample)
	}
	sort.Slice(samples, func(i, j int) bool {
		if samples[i].Target != samples[j].Target {
			return samples[i].Target < samples[j].Target
		}
		if samples[i].Name != samples[j].Name {
			return samples[i].Name < samples[j].Name
		}
		return seriesKey(samples[i]) < seriesKey(samples[j])
	})
	return samples
}

func seriesKey(sample Sample) string {
	labels, _ := json.Marshal(sample.Labels)
	return sample.Target + "\x00" + sample.Name + "\x00" + string(labels)
}

func cloneLabels(labels map[string]string) map[string]string {
	if labels == nil {
		return nil
	}
	cloned := make(map[string]string, len(labels))
	for name, value := range labels {
		cloned[name] = value
	}
	return cloned
}
