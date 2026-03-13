package main

import (
	"avisos/config"
	API "avisos/internal"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	fmt.Println("Config loaded successfully")
	err = API.InitDB()
	if err != nil {
		log.Fatalf("Error loading DB: %v", err)
	}
	go API.RevisarPagos(cfg)
	go API.RevisarCancelaciones(cfg)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down...")
}
