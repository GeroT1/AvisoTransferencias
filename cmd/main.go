package main

import (
	"fmt"
	"log"

	"avisos/config"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	fmt.Println("Config loaded successfully:", cfg)

	payMethod := cfg.MPBaseURL + "/v1/payment_methods/search?public_key=" + cfg.MPPublicKey + "&bins=&marketplace=NONE&id="
	fmt.Print(payMethod)

	go func() { //Debe revisar constantemente que no haya movimientos nuevos en la cuenta

	}()
}
