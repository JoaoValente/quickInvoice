import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';
import { InvoiceService } from '../../services/invoice.service';
import { FormBuilder, FormGroup, FormArray, Validators, AbstractControl, ValidationErrors } from '@angular/forms';
import { RouterModule } from '@angular/router';

function nineDigitNumberValidator(control: AbstractControl): ValidationErrors | null {
  const value = control.value;
  return /^\d{9}$/.test(value) ? null : { nineDigit: true };
}

function lettersOnlyValidator(control: AbstractControl): ValidationErrors | null {
  const value = control.value;
  return /^[A-Za-z\s]+$/.test(value) ? null : { lettersOnly: true };
}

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
      creditorName: ['', [Validators.required]],
      creditorNIF: ['', [Validators.required, nineDigitNumberValidator]],
      debtorName: ['', [Validators.required]],
      debtorNIF: ['', [Validators.required, nineDigitNumberValidator]],
      category: ['', [Validators.required, lettersOnlyValidator]],
      date: [new Date().toISOString().substring(0, 10), [Validators.required]],
      products: this.fb.array([
        this.fb.group({
          name: ['', [Validators.required]],
          quantity: [1, [Validators.required, Validators.pattern(/^\d+$/), Validators.min(1)]],
          price: [0.0, [Validators.required, Validators.pattern(/^\d+(\.\d+)?$/)]],
          vat: [0, [Validators.required, Validators.pattern(/^\d+$/)]],
          vatValue: [0.0, [Validators.required, Validators.pattern(/^\d+(\.\d+)?$/)]]
        })
      ]),
      total: [0.0, [Validators.required, Validators.pattern(/^\d+(\.\d+)?$/)]],
      totalWithTaxes: [0.0, [Validators.required, Validators.pattern(/^\d+(\.\d+)?$/)]]
    });
  }

  get products(): FormArray {
    return this.invoiceForm.get('products') as FormArray;
  }

  addProduct(): void {
    this.products.push(this.fb.group({
      name: ['', [Validators.required]],
      quantity: [1, [Validators.required, Validators.pattern(/^\d+$/), Validators.min(1)]],
      price: [0.0, [Validators.required, Validators.pattern(/^\d+(\.\d+)?$/)]],
      vat: [0, [Validators.required, Validators.pattern(/^\d+$/)]],
      vatValue: [0.0, [Validators.required, Validators.pattern(/^\d+(\.\d+)?$/)]]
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