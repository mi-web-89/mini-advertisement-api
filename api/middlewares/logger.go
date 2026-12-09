package middlewares

import (
	appLogger "mini-advertisement-api/pkg/logger"
	"time"

	"github.com/gofiber/fiber/v3"
)

type LoggerConfig struct {
	Logger appLogger.Logger
}

func (c LoggerConfig) Init() fiber.Handler {
	return func(ctx fiber.Ctx) error {
		start := time.Now()
		err := ctx.Next()

		fields := []appLogger.Field{
			{Key: "method", Value: ctx.Method()},
			{Key: "path", Value: ctx.Path()},
			{Key: "status", Value: ctx.Response().StatusCode()},
			{Key: "duration", Value: time.Since(start).String()},
		}

		if err != nil {
			fields = append(fields, appLogger.Field{Key: "error", Value: err.Error()})
			c.Logger.Error("request failed", fields...)
			return err
		}

		c.Logger.Info("request completed", fields...)
		return nil
	}
}
