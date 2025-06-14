import { Injectable, EventEmitter } from '@angular/core';
import { Invoice } from '../models/invoice.model';

@Injectable({
  providedIn: 'root'
})
export class InvoiceService {
  private invoices: Invoice[] = [];
  public onInvoicesChanged = new EventEmitter<Invoice[]>();

  getInvoices(): Invoice[] {
    return this.invoices;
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
