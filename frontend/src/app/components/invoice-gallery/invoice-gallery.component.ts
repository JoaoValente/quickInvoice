import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { InvoiceService } from '../../services/invoice.service';
import { RouterModule } from '@angular/router';

@Component({
  selector: 'app-invoice-gallery',
  standalone: true,
  templateUrl: './invoice-gallery.component.html',
  styleUrls: ['./invoice-gallery.component.css'],
  imports: [CommonModule, RouterModule]
})
export class InvoiceGalleryComponent implements OnInit {
  invoices: any[] = [];
  loading = true;

  constructor(private invoiceService: InvoiceService) {}

  ngOnInit(): void {
    this.invoiceService.getAll().subscribe({
      next: (data: any[]) => {
        this.invoices = data;
        this.loading = false;
      },
      error: () => {
        this.loading = false;
      }
    });
  }

  // filepath: /Users/joaovalente/Desktop/PROJECTS/invoices/frontend/src/app/components/invoice-gallery/invoice-gallery.component.ts
onEdit(invoice: any): void {
  // Implement your edit logic here, e.g., navigate to an edit page or open a modal
  alert(`Edit invoice: ${invoice.id || invoice._id}`);
}

onDelete(invoice: any): void {
  if (confirm('Are you sure you want to delete this invoice?')) {
    this.invoiceService.delete(invoice.id || invoice._id).subscribe({
      next: () => {
        this.invoices = this.invoices.filter(i => (i.id || i._id) !== (invoice.id || invoice._id));
        alert('Invoice deleted.');
      },
      error: () => {
        alert('Failed to delete invoice.');
      }
    });
  }
}

}