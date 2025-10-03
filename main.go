package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/piyush67sharma/url_shortner/logging"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

func main() {

	app := fiber.New()

	zaplogger,err:=zap.NewProduction()

	if err!=nil{
		log.Fatalf("error is",err)
		os.Exit(1)
	}

	defer zaplogger.Sync()

	var logMiddleWare logging.Logger = &logging.ZapLogger{
		Logger:zaplogger,
	}

	app.Use(logMiddleWare.MiddleWare())

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hi am home")
	})

	go func() {
		http.Handle("/metrics", promhttp.Handler())
		log.Println("Prometheus metrics listening on :2112/metrics")
		log.Fatal(http.ListenAndServe(":2112", nil))
	}()

	app.Listen(":3000")
}
