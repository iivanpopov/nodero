package service

import (
	"context"
	"log/slog"
	"time"
)

func (s *DevicesService) RunLivenessMonitor(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			updated, err := s.MarkStaleDevicesOffline(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				slog.ErrorContext(ctx, "failed to mark stale devices offline", "err", err)
				continue
			}

			if updated > 0 {
				slog.InfoContext(ctx, "marked stale devices offline", "count", updated)
			}
		}
	}
}
