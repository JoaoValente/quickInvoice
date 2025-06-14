import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { InvoiceService } from '../../services/invoice.service';
import { Invoice } from '../../models/invoice.model';

@Component({
  selector: 'app-invoice-gallery',
  standalone: true,
  imports: [CommonModule],
  templateUrl: './invoice-gallery.component.html'
})
export class InvoiceGalleryComponent implements OnInit {
  invoices: Invoice[] = [];

  constructor(private invoiceService: InvoiceService) {}

  ngOnInit() {
    this.invoices = this.invoiceService.getInvoices();
    this.invoiceService.onInvoicesChanged.subscribe((data: Invoice[]) => {
      this.invoices = data;
    });
  }

  onEdit(invoice: Invoice) {
    console.log("Edit invoice: ", invoice);
    this.invoiceService.editInvoice(invoice);
  }

  onDelete(invoice: Invoice) {
    this.invoiceService.deleteInvoice(invoice.id);
  }
}

