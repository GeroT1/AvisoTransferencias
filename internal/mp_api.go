package internal

import (
	"avisos/config"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"
)

func MakeRequest(cfg *config.Config, client *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.MPAccessToken)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	paymentsJSON, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(paymentsJSON))
	}

	return paymentsJSON, nil
}

func RevisarPagos(cfg *config.Config) {
	ultimaRevision := time.Now()
	client := &http.Client{}
	ticker := time.NewTicker(15 * time.Second)

	for range ticker.C {
		params := url.Values{}
		params.Set("collector.id", "me")
		params.Set("sort", "date_created")
		params.Set("criteria", "desc")
		params.Set("begin_date", ultimaRevision.UTC().Format("2006-01-02T15:04:05.000-07:00"))
		params.Set("end_date", "NOW")

		url := cfg.MPBaseURL + "/v1/payments/search?" + params.Encode()

		paymentsJSON, err := MakeRequest(cfg, client, url)
		if err != nil {
			log.Printf("Error getting payments: %v", err)
			continue
		}

		var response ApiResponse
		err = json.Unmarshal(paymentsJSON, &response)
		if err != nil {
			log.Printf("Error unmarshalling: %v", err)
			continue
		}

		for _, pago := range response.Results {
			fmt.Printf("Nuevo pago: $%.2f de %s\n", pago.Monto, pago.Payer.Email)
			payer := GetOrCreatePayer(pago.Payer)
			pago.PayerID = payer.ID
			pago.Payer = Payer{}
			SaveTransactions(pago)
			//Aviso()
		}

		ultimaRevision = time.Now()
	}
}

func RevisarCancelaciones(cfg *config.Config) {

	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	client := &http.Client{}

	for range ticker.C {
		transacciones := GetNonCancelledTransactions()
		for _, t := range transacciones {
			statusActual := ConsultarEstadoPago(cfg, client, t.MPId)
			if statusActual == "cancelled" && t.Status != "cancelled" {
				areaCode := ""
				number := ""
				if t.Payer.Telefono.AreaCode != nil {
					areaCode = *t.Payer.Telefono.AreaCode
				}
				if t.Payer.Telefono.Number != nil {
					number = *t.Payer.Telefono.Number
				}
				fmt.Printf("Pago cancelado: $%.2f de comprador con el %s N° %s - Mail: %s - Telefono: %s%s \n", t.Monto, t.Payer.Identificador.Tipo, t.Payer.Identificador.Numero, t.Payer.Email, areaCode, number)
				UpdateStatus(t.MPId, "cancelled")
				ChangeToDebtor(t.PayerID)
			}
		}
	}

}

func ConsultarEstadoPago(cfg *config.Config, client *http.Client, mpId int64) string {
	url := fmt.Sprintf("%s/v1/payments/%d", cfg.MPBaseURL, mpId)

	paymentsJSON, err := MakeRequest(cfg, client, url)
	if err != nil {
		log.Printf("Error consultando pago %d: %v", mpId, err)
		return ""
	}

	var pago Transaction
	err = json.Unmarshal(paymentsJSON, &pago)
	if err != nil {
		log.Printf("Error unmarshalling: %v", err)
		return ""
	}
	return pago.Status
}
