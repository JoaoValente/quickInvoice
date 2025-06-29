import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { InvoiceService } from '../../services/invoice.service';
import { Router, RouterModule } from '@angular/router';
import { Invoice } from '../../models/invoice.model';

@Component({
  selector: 'app-invoice-gallery',
  standalone: true,
  templateUrl: './invoice-gallery.component.html',
  styleUrls: ['./invoice-gallery.component.css'],
  imports: [CommonModule, RouterModule]
})
export class InvoiceGalleryComponent implements OnInit {
  invoices: Invoice[] = [];
  loading = true;

  constructor(private invoiceService: InvoiceService, private router: Router) {}

  ngOnInit(): void {
    this.loadInvoices();
  }

  loadInvoices(): void {
    this.loading = true;
    this.invoiceService.getAll().subscribe({
      next: (data: any[]) => {
        this.invoices = data;
        this.loading = false;
        console.log('Loaded invoices:', data);
      },
      error: (error) => {
        console.error('Error loading invoices:', error);
        this.loading = false;
      }
    });
  }

  onRefresh(): void {
    this.loadInvoices();
  }

onEdit(id: string): void {
  this.router.navigate(['edit-invoice', id]);
}

onDelete(invoice: any): void {
  if (confirm('Are you sure you want to delete this invoice?')) {
    this.invoiceService.delete(invoice.id).subscribe({
      next: () => {
        this.invoices = this.invoices.filter(i => i.id !== invoice.id);
        alert('Invoice deleted.');
      },
      error: () => {
        alert('Failed to delete invoice.');
      }
    });
  }
}

}