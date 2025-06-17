package models

type Invoice struct {
	CreditorName   string    `json:"creditor_name"`
	DebtorName     string    `json:"debtor_name"`
	CreditorNIF    string    `json:"creditor_nif"`
	DebtorNIF      string    `json:"debtor_nif"`
	Category       int       `json:"category"`
	Date           string    `json:"date"`
	Products       []Product `json:"products"`
	Total          float64   `json:"total"`
	TotalWithTaxes float64   `json:"total_with_taxes"`
}

type Product struct {
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
	VAT      int     `json:"vat"`
	VATValue float64 `json:"vat_value"`
}
