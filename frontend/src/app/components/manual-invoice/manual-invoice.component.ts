import { Component } from '@angular/core';
import { FormBuilder, FormGroup, Validators, ReactiveFormsModule, FormsModule } from '@angular/forms';
import { CommonModule } from '@angular/common';
import { InvoiceService } from '../../services/invoice.service';
import { Invoice } from '../../models/invoice.model';

@Component({
  selector: 'app-manual-invoice',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule, FormsModule],
  templateUrl: './manual-invoice.component.html'
})
export class ManualInvoiceComponent {
  invoiceForm: FormGroup;
  editingInvoice: Invoice | null = null;

  constructor(
    private fb: FormBuilder,
    private invoiceService: InvoiceService
  ) {
    this.invoiceForm = this.fb.group({
      id: [''],
      clientName: ['', Validators.required],
      amount: ['', Validators.required],
      date: ['', Validators.required],
      description: ['']
    });
  }

  onSubmit() {
    if (this.invoiceForm.invalid) {
      return;
    }
    let invoice: Invoice = this.invoiceForm.value;
    if (this.editingInvoice) {
      this.invoiceService.updateInvoice(invoice);
      this.editingInvoice = null;
    } else {
      invoice.id = new Date().getTime().toString();
      this.invoiceService.addInvoice(invoice);
    }
    this.invoiceForm.reset();
  }

  onEdit(invoice: Invoice) {
    this.editingInvoice = invoice;
    this.invoiceForm.patchValue(invoice);
  }

  onCancelEdit() {
    this.editingInvoice = null;
    this.invoiceForm.reset();
  }
}
