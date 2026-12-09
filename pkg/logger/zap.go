package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type ZapLogger struct {
	logger *zap.Logger
}

func NewZapLogger(env string) (*ZapLogger, error) {
	var config zap.Config

	if env == "production" {
		config = zap.NewProductionConfig()

		config.Encoding = "json"
		config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)

		config.EncoderConfig.EncodeTime =
			zapcore.ISO8601TimeEncoder

		config.OutputPaths = []string{"stdout"}
		config.ErrorOutputPaths = []string{"stderr"}
	} else {
		config = zap.NewDevelopmentConfig()

		config.Encoding = "console"
		config.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	}

	log, err := config.Build(
		zap.AddCaller(),
		zap.AddStacktrace(zapcore.ErrorLevel),
	)

	if err != nil {
		return nil, err
	}

	return &ZapLogger{
		logger: log,
	}, nil
}

func (z *ZapLogger) convertFields(fields []Field) []zap.Field {
	result := make([]zap.Field, 0, len(fields))

	for _, field := range fields {
		result = append(
			result,
			zap.Any(field.Key, field.Value),
		)
	}

	return result
}

func (z *ZapLogger) Debug(
	msg string,
	fields ...Field,
) {
	z.logger.Debug(msg, z.convertFields(fields)...)
}

func (z *ZapLogger) Info(
	msg string,
	fields ...Field,
) {
	z.logger.Info(msg, z.convertFields(fields)...)
}

func (z *ZapLogger) Warn(
	msg string,
	fields ...Field,
) {
	z.logger.Warn(msg, z.convertFields(fields)...)
}

func (z *ZapLogger) Error(
	msg string,
	fields ...Field,
) {
	z.logger.Error(msg, z.convertFields(fields)...)
}

func (z *ZapLogger) Sync() error {
	return z.logger.Sync()
}
