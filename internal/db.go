package internal

import (
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() error {
	var err error
	DB, err = gorm.Open(sqlite.Open("build/BasePagos.db"), &gorm.Config{})
	if err != nil {
		return err
	}

	return DB.AutoMigrate(&Payer{}, &Transaction{})
}

func GetDebtors() []Payer {
	var payers []Payer
	DB.Where("cancelo_algun_vez = ?", true).Find(&payers)
	return payers
}

func ChangeToDebtor(payerID uint) {
	DB.Model(&Payer{}).Where("id = ?", payerID).Update("cancelo_algun_vez", true)
}

func GetOrCreatePayer(p Payer) Payer {
	var existing Payer
	result := DB.Where("mp_id = ?", p.MPId).First(&existing)
	if result.Error != nil { // no existe, lo creamos
		DB.Create(&p)
		return p
	}
	return existing
}

func SaveTransactions(t Transaction) {
	result := DB.Where(Transaction{MPId: t.MPId}).FirstOrCreate(&t)
	if result.Error != nil {
		log.Printf("Error guardando transaccion: %v", result.Error)
	}
}

func GetTransactions() []Transaction {
	var transactions []Transaction
	DB.Preload("Payer").Find(&transactions)
	return transactions
}

func GetNonCancelledTransactions() []Transaction {
	var transactions []Transaction
	DB.Preload("Payer").Where("status != ?", "cancelled").Find(&transactions)
	return transactions
}

func GetCancelledTransactions() []Transaction {
	var transactions []Transaction
	DB.Where("status = ?", "cancelled").Find(&transactions)
	return transactions
}

func UpdateStatus(mpId int64, status string) {
	DB.Model(&Transaction{}).Where("mp_id = ?", mpId).Update("status", status)
}
