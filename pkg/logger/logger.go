// Package logger provides a thin wrapper around uber-go/zap that enforces
// a consistent structured log format across all pulsar services.
package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// New constructs a zap.Logger configured for the given environment.
// Pass level = "debug" for pretty console output; everything else emits JSON.
func New(level string) (*zap.Logger, error) {
	var cfg zap.Config

	switch level {
	case "debug":
		cfg = zap.NewDevelopmentConfig()
		cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	default:
		cfg = zap.NewProductionConfig()
	}

	parsed, err := zapcore.ParseLevel(level)
	if err != nil {
		parsed = zapcore.InfoLevel
	}
	cfg.Level = zap.NewAtomicLevelAt(parsed)

	return cfg.Build(zap.AddCaller(), zap.AddCallerSkip(0))
}

func With(log *zap.Logger, fields ...zap.Field) *zap.Logger {
	return log.With(fields...)
}
