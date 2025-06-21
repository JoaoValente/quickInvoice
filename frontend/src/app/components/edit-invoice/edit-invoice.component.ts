import { Component, OnInit } from '@angular/core';
import { InvoiceFormComponent } from '../invoice-form/invoice-form.component';
import { ActivatedRoute } from '@angular/router';
import { InvoiceService } from '../../services/invoice.service';
import { Invoice } from '../../models/invoice.model';

@Component({
  selector: 'app-edit-invoice',
  standalone: true,
  imports: [InvoiceFormComponent],
  templateUrl: './edit-invoice.component.html',
  styleUrl: './edit-invoice.component.css',

})
export class EditInvoiceComponent implements OnInit{
  invoice?: Invoice;
  loading = true;

  constructor(
    private route: ActivatedRoute,
    private invoiceService: InvoiceService
  ) {}

  ngOnInit(): void {
    const id = this.route.snapshot.paramMap.get('id');
    if (id) {
      this.invoiceService.getById(id).subscribe({
        next: (data: Invoice) => {
          this.invoice = data;
          this.loading = false;
        },
        error: () => {
          this.loading = false;
          alert('Failed to load invoice.');
        }
      });
    } else {
      this.loading = false;
      alert('No invoice ID provided.');
    }
  }
}
