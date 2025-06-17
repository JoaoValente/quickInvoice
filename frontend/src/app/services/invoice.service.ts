import { Injectable, EventEmitter } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Invoice } from '../models/invoice.model';

@Injectable({
  providedIn: 'root'
})
export class InvoiceService {
  private invoices_service_url = process.env['INVOICES_SERVICE_URL'];

  constructor(private http: HttpClient) {}

  getInvoices(): Invoice[] {
    return this.http.get(this.invoices_service_url);
  }

  addInvoice(invoice: Invoice) {
    this.invoices.push(invoice);
    this.onInvoicesChanged.emit(this.invoices);
  }

  updateInvoice(updatedInvoice: Invoice) {
    const index = this.invoices.findIndex(inv => inv.id === updatedInvoice.id);
    if (index !== -1) {
      this.invoices[index] = updatedInvoice;
      this.onInvoicesChanged.emit(this.invoices);
    }
  }

  deleteInvoice(id: string) {
    this.invoices = this.invoices.filter(inv => inv.id !== id);
    this.onInvoicesChanged.emit(this.invoices);
  }

  editInvoice(invoice: Invoice) {
    // Placeholder for additional edit handling.
    console.log("Editing invoice:", invoice);
  }
}
