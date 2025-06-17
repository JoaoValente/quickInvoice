import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';
import { InvoiceService } from '../../services/invoice.service';
import { FormBuilder, FormGroup, FormArray, Validators } from '@angular/forms';
import { RouterModule } from '@angular/router';

@Component({
  selector: 'app-manual-invoice',
  standalone: true,
  templateUrl: './manual-invoice.component.html',
  styleUrls: ['./manual-invoice.component.css'],
  imports: [CommonModule, RouterModule]
  
})
export class ManualInvoiceComponent {
  invoiceForm: FormGroup;
  submitting = false;

  constructor(private fb: FormBuilder, private invoiceService: InvoiceService) {
    this.invoiceForm = this.fb.group({
      creditorName: ['', Validators.required],
      creditorNIF: ['', Validators.required],
      debtorName: ['', Validators.required],
      debtorNIF: ['', Validators.required],
      category: ['', Validators.required],
      date: ['', Validators.required],
      products: this.fb.array([
        this.fb.group({
          name: ['', Validators.required],
          quantity: [1, [Validators.required, Validators.min(1)]],
          price: [0, [Validators.required, Validators.min(0)]],
          vat: [0, [Validators.required, Validators.min(0)]],
          vatValue: [{ value: 0, disabled: true }]
        })
      ]),
      total: [{ value: 0, disabled: true }],
      totalWithTaxes: [{ value: 0, disabled: true }]
    });
  }

  get products(): FormArray {
    return this.invoiceForm.get('products') as FormArray;
  }

  addProduct(): void {
    this.products.push(this.fb.group({
      name: ['', Validators.required],
      quantity: [1, [Validators.required, Validators.min(1)]],
      price: [0, [Validators.required, Validators.min(0)]],
      vat: [0, [Validators.required, Validators.min(0)]],
      vatValue: [{ value: 0, disabled: true }]
    }));
  }

  removeLastProduct(): void {
    if (this.products.length > 1) {
      this.products.removeAt(this.products.length - 1);
    }
  }

  onSubmit(): void {
    if (this.invoiceForm.invalid) return;
    this.submitting = true;
    this.invoiceService.add(this.invoiceForm.getRawValue()).subscribe({
      next: () => {
        alert('Invoice submitted!');
        this.invoiceForm.reset();
        this.submitting = false;
      },
      error: () => {
        alert('Failed to submit invoice.');
        this.submitting = false;
      }
    });
  }
}