package logging

import (
	"context"
	"log/slog"
	"os"
	"sync"
	"time"
)

var (
	logger *slog.Logger
	once   sync.Once
)

type TimingContext struct {
	start  time.Time
	logger *slog.Logger
	ctx    context.Context
}

func GetLogger() *slog.Logger {
	once.Do(func() {
		opts := &slog.HandlerOptions{
			Level: slog.LevelInfo,
			ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
				if a.Key == slog.TimeKey {
					a.Value = slog.StringValue(time.Now().Format("15:04:05"))
				}
				return a
			},
		}
		handler := slog.NewTextHandler(os.Stdout, opts)
		logger = slog.New(handler)
	})
	return logger
}

func StartTiming(operation string, userInput ...string) *TimingContext {
	l := GetLogger()
	ctx := context.Background()

	attrs := []slog.Attr{
		slog.String("operation", operation),
		slog.String("status", "started"),
	}

	if len(userInput) > 0 {
		attrs = append(attrs, slog.String("user_input", userInput[0]))
	}

	l.LogAttrs(ctx, slog.LevelInfo, "Operation started", attrs...)

	return &TimingContext{
		start:  time.Now(),
		logger: l,
		ctx:    ctx,
	}
}

func (tc *TimingContext) End(message string, additionalAttrs ...slog.Attr) {
	duration := time.Since(tc.start)

	attrs := []slog.Attr{
		slog.String("status", "completed"),
		slog.Duration("duration", duration),
	}
	attrs = append(attrs, additionalAttrs...)

	tc.logger.LogAttrs(tc.ctx, slog.LevelInfo, message, attrs...)
}

func (tc *TimingContext) EndWithError(err error, additionalAttrs ...slog.Attr) {
	duration := time.Since(tc.start)

	attrs := []slog.Attr{
		slog.String("status", "failed"),
		slog.Duration("duration", duration),
		slog.String("error", err.Error()),
	}
	attrs = append(attrs, additionalAttrs...)

	tc.logger.LogAttrs(tc.ctx, slog.LevelError, "Operation failed", attrs...)
}

func LogUserAction(action string, userInput string, additionalAttrs ...slog.Attr) {
	l := GetLogger()
	ctx := context.Background()

	attrs := []slog.Attr{
		slog.String("action", action),
		slog.String("user_input", userInput),
	}
	attrs = append(attrs, additionalAttrs...)

	l.LogAttrs(ctx, slog.LevelInfo, "User action", attrs...)
}
