export interface Invoice {
  id: string;
  clientName: string;
  amount: number;
  date: string;  // e.g., ISO date string.
  description?: string;
  imageUrl?: string;  // Optional thumbnail if invoice was uploaded.
}
