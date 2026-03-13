package internal

import (
	"time"

	"gorm.io/gorm"
)

type ApiResponse struct {
	Paging  Paging        `json:"paging"`
	Results []Transaction `json:"results"`
}

type Paging struct {
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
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
	gorm.Model
	MPId             string         `json:"id" gorm:"uniqueIndex"`
	Nombre           *string        `json:"first_name"`
	Apellido         *string        `json:"last_name"`
	Email            string         `json:"email"`
	Telefono         Phone          `json:"phone" gorm:"embedded;embeddedPrefix:telefono_"`
	Identificador    Identification `json:"identification" gorm:"embedded;embeddedPrefix:identificacion_"`
	CanceloAlgunaVez bool           `gorm:"default:false"`
	Transactions     []Transaction  `gorm:"foreignKey:PayerID"`
}

type Transaction struct {
	gorm.Model
	MPId            int64      `gorm:"uniqueIndex" json:"id"`
	Status          string     `json:"status"`
	FechaCreacion   time.Time  `json:"date_created"`
	FechaExpiracion *time.Time `json:"date_of_expiration"`
	TipoTransaccion string     `json:"operation_type"`
	Monto           float32    `json:"transaction_amount"`
	PayerID         uint       `json:"payer_id"`
	Payer           Payer      `json:"payer"`
}
