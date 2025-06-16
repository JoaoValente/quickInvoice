package models

type Invoice struct {
	CreditorName   string        `json:"creditor_name"`
	DebtorName     string        `json:"debtor_name"`
	CreditorNIF    string        `json:"creditor_nif"`
	DebtorNIF      string        `json:"debtor_nif"`
	Date           string        `json:"date"`
	Transactions   []Transaction `json:"transactions"`
	VATValue       float64       `json:"vat_value"`
	Total          float64       `json:"total"`
	TotalWithTaxes float64       `json:"total_with_taxes"`
}

type Transaction struct {
	Category int
	Product  Product
	Price    float64
}

type Product struct {
	Name     string
	Quantity int
	VAT      int
}
