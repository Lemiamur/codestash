package utils

import (
	"errors"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// InitLogger инициализирует логгер zap
func InitLogger() (*zap.Logger, error) {
	// Создание конфигурации для логгера
	config := zap.NewProductionConfig()
	config.EncoderConfig.TimeKey = "timestamp"
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	config.Level = zap.NewAtomicLevelAt(zapcore.InfoLevel)

	// Создание логгера
	logger, err := config.Build()
	if err != nil {
		return nil, err
	}

	return logger, nil
}

// LogError логирует ошибку с контекстом и возвращает ошибку
func LogError(logger *zap.Logger, message string, err error, fields ...zap.Field) error {
	if err != nil {
		logger.Error(message, append(fields, zap.Error(err))...)
		return err
	}

	// Если ошибка не передана, создаем новую
	newErr := errors.New(message)
	logger.Error(message, fields...)
	return newErr
}

// LogInfo логирует информационное сообщение
func LogInfo(logger *zap.Logger, message string, fields ...zap.Field) {
	logger.Info(message, fields...)
}

// LogDebug логирует отладочное сообщение
func LogDebug(logger *zap.Logger, message string, fields ...zap.Field) {
	logger.Debug(message, fields...)
}
