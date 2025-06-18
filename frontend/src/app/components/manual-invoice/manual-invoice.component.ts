import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule } from '@angular/forms';
import { InvoiceService } from '../../services/invoice.service';
import { FormBuilder, FormGroup, FormArray, Validators, AbstractControl, ValidationErrors, ValidatorFn } from '@angular/forms';
import { RouterModule } from '@angular/router';

// Validator for exactly 9 digits
export function nineDigitNumberValidator(): ValidatorFn {
  return (control: AbstractControl): ValidationErrors | null => {
    const value = control.value;
    return /^\d{9}$/.test(value) ? null : { nineDigit: true };
  };
}

// Validator for letters and spaces only
export function lettersOnlyValidator(): ValidatorFn {
  return (control: AbstractControl): ValidationErrors | null => {
    const value = control.value;
    return /^[A-Za-z\s]+$/.test(value) ? null : { lettersOnly: true };
  };
}

// Validator for float numbers
export function floatValidator(): ValidatorFn {
  return (control: AbstractControl): ValidationErrors | null => {
    const value = control.value;
    return /^-?\d+(\.\d+)?$/.test(value) ? null : { float: true };
  };
}

// Validator for integer numbers
export function intValidator(): ValidatorFn {
  return (control: AbstractControl): ValidationErrors | null => {
    const value = control.value;
    return /^-?\d+$/.test(value) ? null : { int: true };
  };
}

@Component({
  selector: 'app-manual-invoice',
  standalone: true,
  templateUrl: './manual-invoice.component.html',
  styleUrls: ['./manual-invoice.component.css'],
  imports: [CommonModule, RouterModule, ReactiveFormsModule]
})
export class ManualInvoiceComponent {
  invoiceForm: FormGroup;
  submitting = false;

  constructor(private fb: FormBuilder, private invoiceService: InvoiceService) {
    this.invoiceForm = this.fb.group({
      creditorName: ['', [Validators.required]],
      creditorNIF: ['', [Validators.required, nineDigitNumberValidator()]],
      debtorName: ['', [Validators.required]],
      debtorNIF: ['', [Validators.required, nineDigitNumberValidator()]],
      category: ['', [Validators.required, lettersOnlyValidator()]],
      date: ['', [Validators.required]],
      products: this.fb.array([
        this.fb.group({
          name: ['', [Validators.required]],
          quantity: [null, [Validators.required, Validators.min(1), intValidator()]],
          price: [null, [Validators.required, floatValidator()]],
          vat: [null, [Validators.required, intValidator()]],
          vatValue: [null, [Validators.required, floatValidator()]]
        })
      ]),
      total: [null, [Validators.required, floatValidator()]],
      totalWithTaxes: [null, [Validators.required, floatValidator()]]
    });
  }

  get products(): FormArray {
    return this.invoiceForm.get('products') as FormArray;
  }

  addProduct(): void {
    this.products.push(this.fb.group({
      name: ['', [Validators.required]],
      quantity: [null, [Validators.required, Validators.min(1), intValidator()]],
      price: [null, [Validators.required, floatValidator()]],
      vat: [null, [Validators.required, intValidator()]],
      vatValue: [null, [Validators.required, floatValidator()]]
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