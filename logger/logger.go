package logger

import "go.uber.org/zap"

var log *zap.Logger

func Init(env string) {
	if env == "prod" {
		log, _ = zap.NewProduction()
	} else {
		log, _ = zap.NewDevelopment()
	}
}

func L() *zap.Logger {
	if log == nil {
		Init("dev")
	}
	return log
}
