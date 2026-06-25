package logger

import (
	"os"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	globalLogger *zap.Logger
	globalLevel  = zap.NewAtomicLevel()
	once         sync.Once
)

func Init(env string) {
	once.Do(func() {
		var cfg zap.Config

		if env == "production" {
			cfg = zap.NewProductionConfig()
			cfg.EncoderConfig.TimeKey = "timestamp"
			cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
		} else {
			cfg = zap.NewDevelopmentConfig()
			cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		}

		cfg.EncoderConfig.CallerKey = "caller"
		cfg.EncoderConfig.StacktraceKey = "stacktrace"

		var err error
		globalLogger, err = cfg.Build(zap.AddCallerSkip(1))
		if err != nil {
			os.Stderr.WriteString("Failed to initialize logger: " + err.Error() + "\n")
			globalLogger = zap.NewNop()
		}
	})
}

func L() *zap.Logger {
	if globalLogger == nil {
		return zap.NewNop()
	}
	return globalLogger
}

func Sync() {
	if globalLogger != nil {
		_ = globalLogger.Sync()
	}
}

type Field = zap.Field

func String(key, value string) Field {
	return zap.String(key, value)
}

func Int(key string, value int) Field {
	return zap.Int(key, value)
}

func Int64(key string, value int64) Field {
	return zap.Int64(key, value)
}

func Float64(key string, value float64) Field {
	return zap.Float64(key, value)
}

func Bool(key string, value bool) Field {
	return zap.Bool(key, value)
}

func Any(key string, value interface{}) Field {
	return zap.Any(key, value)
}

func ErrorField(err error) Field {
	return zap.Error(err)
}

func Duration(key string, value time.Duration) Field {
	return zap.Duration(key, value)
}

func Info(msg string, fields ...Field) {
	L().Info(msg, fields...)
}

func Debug(msg string, fields ...Field) {
	L().Debug(msg, fields...)
}

func Warn(msg string, fields ...Field) {
	L().Warn(msg, fields...)
}

func Error(msg string, fields ...Field) {
	L().Error(msg, fields...)
}

func Fatal(msg string, fields ...Field) {
	L().Fatal(msg, fields...)
}

func With(fields ...Field) *zap.Logger {
	return L().With(fields...)
}
