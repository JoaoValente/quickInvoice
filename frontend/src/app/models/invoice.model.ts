export interface Product {
  name: string;
  quantity: string;
  price: string;
  vat: string;
  vat_value: string;
}

export interface Invoice {
  id: string;
  creditor_name: string;
  creditor_nif: string;
  debtor_name: string;
  debtor_nif: string;
  category: string;
  date: string;
  products: Product[];
  total: string;
  total_with_taxes: string;
  description?: string;
  imageUrl?: string;
}