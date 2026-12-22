package auth

import (
	"context"
	"log/slog"
	"time"
)

func Cleanup(ctx context.Context, interval time.Duration, remove func(context.Context) error) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := remove(ctx); err != nil {
				slog.Warn("Session cleanup failed")
			}
		}
	}
}
