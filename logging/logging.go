package logging

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)


type Logger interface{
	MiddleWare() fiber.Handler
}

type FiberLogger struct{}

func (f *FiberLogger)MiddleWare()fiber.Handler{
	return logger.New()
}