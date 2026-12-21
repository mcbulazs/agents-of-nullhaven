// Package intake runs the background upkeep of intakes and the event log.
package intake

import (
	"context"
	"log/slog"
	"time"

	"github.com/mcbulazs/tokenworks/internal/store"
)

const (
	// Silence closes an intake with no events for this long (crashed or killed session).
	Silence = 10 * time.Minute
	// Retention is how long events are kept.
	Retention = 90 * 24 * time.Hour

	sweepEvery = 30 * time.Second
	pruneEvery = 24 * time.Hour
)

// Sweeper closes silent intakes and prunes old events.
type Sweeper struct {
	Store *store.Store
	Now   func() time.Time
}

// Sweep closes intakes silent for longer than Silence.
func (s *Sweeper) Sweep(ctx context.Context) {
	n, err := s.Store.CloseSilent(ctx, s.Now().Add(-Silence))
	if err != nil {
		slog.Error("sweep", "err", err)
	} else if n > 0 {
		slog.Info("closed silent intakes", "count", n)
	}
}

// Prune deletes events older than Retention and work reports older than store.ReportRetention.
func (s *Sweeper) Prune(ctx context.Context) {
	n, err := s.Store.PruneEvents(ctx, s.Now().Add(-Retention))
	if err != nil {
		slog.Error("prune", "err", err)
	} else if n > 0 {
		slog.Info("pruned old events", "count", n)
	}
	n, err = s.Store.PruneReports(ctx, s.Now().Add(-store.ReportRetention))
	if err != nil {
		slog.Error("prune reports", "err", err)
	} else if n > 0 {
		slog.Info("pruned old reports", "count", n)
	}
	if _, err := s.Store.PruneCardResults(ctx); err != nil {
		slog.Error("prune card results", "err", err)
	}
}

// Run sweeps every 30 s and prunes at start and daily, until ctx is done.
func (s *Sweeper) Run(ctx context.Context) {
	s.Sweep(ctx)
	s.Prune(ctx)
	sweep, prune := time.NewTicker(sweepEvery), time.NewTicker(pruneEvery)
	defer sweep.Stop()
	defer prune.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-sweep.C:
			s.Sweep(ctx)
		case <-prune.C:
			s.Prune(ctx)
		}
	}
}
