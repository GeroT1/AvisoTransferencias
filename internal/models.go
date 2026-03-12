package models

import "time"

type ApiResponse struct {
	Paging  Paging        `json:"paging"`
	Results []Transaction `json:"results"`
}

type Paging struct {
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type PaymentMethod struct {
	Id string `json:"id"`
}

type Phone struct {
	AreaCode  *string `json:"area_code"` // Usamos puntero por si viene 'null' en el JSON
	Number    *string `json:"number"`
	Extension *string `json:"extension"`
}

type Identification struct {
	Tipo   string `json:"type"`
	Numero string `json:"number"`
}

type Payer struct {
	Identificador Identification `json:"identification"`
	Nombre        *string        `json:"first_name"`
	Apellido      *string        `json:"last_name"`
	Email         string         `json:"email"`
	Telefono      *Phone
}

type Transaction struct {
	Id                       string     `json:"execution_id"`
	Status                   string     `json:"status"`
	FechaCreacion            time.Time  `json:"date_created"`
	FechaAprobada            *time.Time `json:"date_approved"`
	FechaUltimaActualizacion time.Time  `json:"date_last_updated"`
	FechaExpiracion          *time.Time `json:"date_of_expiration"` //Tal vez con esto puedo ver si la cancelaro, tal vez distinto de nul significa cancelacion
	TipoTransaccion          string     `json:"operation_type"`
	Monto                    float32    `json:"transaction_amount"`
	Payer                    Payer      `json:"payer"`
}
