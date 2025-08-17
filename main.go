package main

import (
	server "load_balancer/internal/httpserver"
	"load_balancer/internal/logger"
	"load_balancer/internal/services"
	"os"
	"os/signal"

	"syscall"
)

var logPath = "/var/logs/apps/lb/"

func main() {
	var servicePool = []services.Service{
		&server.HttpServer,
	}

	mainLogger := logger.InitLogger("main", logPath)
	var log = mainLogger.Logger

	log.Info("Starting sevices...")
	intr := make(chan os.Signal, 1)
	done := make(chan interface{}, 1)

	services.StartServices(servicePool)

	// check interrupt signal
	signal.Notify(intr, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-intr
		log.Info("Received terminate signal. Stopping Services...")
		services.StopServices(servicePool)
		done <- true
	}()

	log.Info("Awaiting for done signal")
	<-done
	log.Info("Main service stopped")
}
