package logger

import "go.uber.org/zap"

// Было бы круче
func newLogger(options ...zap.Option) *zap.Logger {
	logger, err := zap.NewDevelopment(options...)
	if err != nil {
		panic(err)
	}
	return logger
}
