package main

import (
	"encoding/json"
	"fmt"
	"log"

	"avisos/config"
)

type PaymentMethod struct {
	ID            string `json:"id"`
	PaymentTypeId string `json:"payment_type_id"`
	Status        string `json:"status"`
}

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	fmt.Println("Config loaded successfully:")

	payMethodJSON := cfg.MPBaseURL + "/v1/payment_methods/search?public_key=" + cfg.MPPublicKey + "&bins=&marketplace=NONE&id="
	fmt.Print(payMethodJSON)

	var paymentMethods []PaymentMethod
	err = json.Unmarshal([]byte(payMethodJSON), &paymentMethods)
	if err != nil {
		log.Fatalf("Error unmarshalling payment methods: %v", err)
	}

	fmt.Println("Payment methods loaded successfully:", paymentMethods)

	go func() { //Debe revisar constantemente que no haya movimientos nuevos en la cuenta

	}()
}
