// Package collector provides the timer used to repeat collection tasks.
package collector

import (
	"context"
	"errors"
	"time"
)

type Scheduler struct {
	interval time.Duration
}

func NewScheduler(interval time.Duration) (*Scheduler, error) {
	if interval <= 0 {
		return nil, errors.New("scheduler interval must be positive")
	}
	return &Scheduler{interval: interval}, nil
}

func (s *Scheduler) Run(ctx context.Context, task func(context.Context)) error {
	if task == nil {
		return errors.New("scheduler task cannot be nil")
	}
	if ctx.Err() != nil {
		return nil
	}
	task(ctx)
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			task(ctx)
		}
	}
}
