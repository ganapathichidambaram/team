package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Logger interface {
	Debug(msg string, fields ...interface{})
	Info(msg string, fields ...interface{})
	Warn(msg string, fields ...interface{})
	Error(msg string, fields ...interface{})
	Fatal(msg string, fields ...interface{})
	With(fields ...interface{}) Logger
}

type zapLogger struct {
	zap *zap.Logger
}

func New() Logger {
	config := zap.NewProductionConfig()
	config.OutputPaths = []string{"stdout"}
	config.ErrorOutputPaths = []string{"stderr"}

	// Set log level from environment
	if level := os.Getenv("LOG_LEVEL"); level != "" {
		switch level {
		case "debug":
			config.Level = zap.NewAtomicLevelAt(zapcore.DebugLevel)
		case "info":
			config.Level = zap.NewAtomicLevelAt(zapcore.InfoLevel)
		case "warn":
			config.Level = zap.NewAtomicLevelAt(zapcore.WarnLevel)
		case "error":
			config.Level = zap.NewAtomicLevelAt(zapcore.ErrorLevel)
		}
	}

	logger, err := config.Build()
	if err != nil {
		panic(err)
	}

	return &zapLogger{zap: logger}
}

func (l *zapLogger) Debug(msg string, fields ...interface{}) {
	l.zap.Debug(msg, zapFields(fields...)...)
}

func (l *zapLogger) Info(msg string, fields ...interface{}) {
	l.zap.Info(msg, zapFields(fields...)...)
}

func (l *zapLogger) Warn(msg string, fields ...interface{}) {
	l.zap.Warn(msg, zapFields(fields...)...)
}

func (l *zapLogger) Error(msg string, fields ...interface{}) {
	l.zap.Error(msg, zapFields(fields...)...)
}

func (l *zapLogger) Fatal(msg string, fields ...interface{}) {
	l.zap.Fatal(msg, zapFields(fields...)...)
}

func (l *zapLogger) With(fields ...interface{}) Logger {
	return &zapLogger{zap: l.zap.With(zapFields(fields...)...)}
}

func zapFields(fields ...interface{}) []zap.Field {
	var zapFields []zap.Field
	for i := 0; i < len(fields); i += 2 {
		if i+1 < len(fields) {
			key := fields[i].(string)
			value := fields[i+1]
			zapFields = append(zapFields, zap.Any(key, value))
		}
	}
	return zapFields
}
