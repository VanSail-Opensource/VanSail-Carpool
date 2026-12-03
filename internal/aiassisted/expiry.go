package aiassisted

import (
	"context"
	"log/slog"
	"time"
)

func (s *Service) signal() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// RunExpiry deletes expired rows on startup and at the earliest committed deadline.
// The single database owner runs this worker until shutdown. API authorization
// independently checks the database clock even if the worker is delayed.
func (s *Service) RunExpiry(ctx context.Context, logger *slog.Logger) {
	for ctx.Err() == nil {
		delay, err := s.repo.PruneAIAssistedTokens(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			logger.Error("AI assisted token cleanup failed", "error", err)
			delay = time.Second
		}
		var timer *time.Timer
		var alarm <-chan time.Time
		if delay >= 0 {
			timer = time.NewTimer(delay)
			alarm = timer.C
		}
		select {
		case <-ctx.Done():
		case <-s.wake:
		case <-alarm:
		}
		if timer != nil {
			timer.Stop()
		}
	}
}
