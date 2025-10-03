package logging

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type ZapLogger struct {
	Logger *zap.Logger
}

func (z *ZapLogger) MiddleWare() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		err := c.Next() // Proceed to next middleware/handler

		stop := time.Now()
		latency := stop.Sub(start)

		z.Logger.Info("incoming request",
		zap.String("method", c.Method()),
		zap.String("path", c.Path()),
		zap.Int("status", c.Response().StatusCode()),
		zap.Duration("latency", latency),
		zap.String("ip", c.IP()),
		zap.String("user_agent", string(c.Request().Header.UserAgent())),
		)

		return err
	}
}
