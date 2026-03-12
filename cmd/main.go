package main

import (
	"avisos/config"
	models "avisos/internal"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	fmt.Println("Config loaded successfully")

	go func() { //Debe revisar constantemente que no haya movimientos nuevos en la cuenta

		ultimaRevision := time.Now()

		ticker := time.NewTicker(15 * time.Second)

		for range ticker.C {
			params := url.Values{}
			params.Set("collector.id", "me")
			params.Set("sort", "date_created")
			params.Set("criteria", "desc")
			params.Set("begin_date", ultimaRevision.UTC().Format("2006-01-02T15:04:05.000-07:00"))
			params.Set("end_date", "NOW")

			url := cfg.MPBaseURL + "/v1/payments/search?" + params.Encode()

			req, _ := http.NewRequest("GET", url, nil)
			req.Header.Set("Authorization", "Bearer "+cfg.MPAccessToken)

			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				log.Printf("Error getting payments: %v", err)
				continue
			}
			defer resp.Body.Close()

			paymentsJSON, err := io.ReadAll(resp.Body)
			if err != nil {
				log.Printf("Error reading payments: %v", err)
				continue
			}

			if resp.StatusCode != http.StatusOK {
				log.Printf("Error de la API (HTTP %d): %s", resp.StatusCode, string(paymentsJSON))
				continue
			}

			var response models.ApiResponse
			err = json.Unmarshal(paymentsJSON, &response)
			if err != nil {
				log.Printf("Error unmarshalling: %v", err)
				continue
			}

			for _, pago := range response.Results {
				fmt.Printf("Nuevo pago: $%.2f de %s\n", pago.Monto, pago.Payer.Email)
			}

			ultimaRevision = time.Now()
		}

	}()

	go func() {
		//Funcion para revisar si cambio el estado de algun pago lo cual significaria que fue cancelada
	}()

	select {}
}
