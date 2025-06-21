package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Invoice struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CreditorName   string             `json:"creditor_name"`
	CreditorNIF    string             `json:"creditor_nif"`
	DebtorName     string             `json:"debtor_name"`
	DebtorNIF      string             `json:"debtor_nif"`
	Category       string             `json:"category"`
	Date           string             `json:"date"`
	Products       []Product          `json:"products"`
	Total          string             `json:"total"`
	TotalWithTaxes string             `json:"total_with_taxes"`
}

type Product struct {
	Name     string `json:"name"`
	Quantity string `json:"quantity"`
	Price    string `json:"price"`
	VAT      string `json:"vat"`
	VATValue string `json:"vat_value"`
}
