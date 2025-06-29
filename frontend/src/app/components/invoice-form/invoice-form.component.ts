import { Component, Input, OnInit, OnChanges, SimpleChanges } from '@angular/core';
import { InvoiceService } from '../../services/invoice.service';
import { FormBuilder, FormGroup, FormArray, Validators, AbstractControl, ValidationErrors, ValidatorFn } from '@angular/forms';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule } from '@angular/forms';
import { Router, RouterModule } from '@angular/router';
import { Invoice } from '../../models/invoice.model';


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

export function deepStringify(obj: any): any {
  if (Array.isArray(obj)) {
    return obj.map(deepStringify);
  } else if (obj !== null && typeof obj === 'object') {
    const result: any = {};
    for (const key of Object.keys(obj)) {
      result[key] = deepStringify(obj[key]);
    }
    return result;
  } else if (obj !== null && obj !== undefined) {
    return String(obj);
  } else {
    return '';
  }
} 

@Component({
  selector: 'app-invoice-form',
  standalone: true,
  templateUrl: './invoice-form.component.html',
  styleUrl: './invoice-form.component.css',
  imports: [CommonModule, ReactiveFormsModule, RouterModule],
})
export class InvoiceFormComponent implements OnInit, OnChanges{
  @Input() invoice?: Invoice;

  invoiceForm: FormGroup;
  submitting = false;

  constructor(private fb: FormBuilder, private invoiceService: InvoiceService, private router: Router) {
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

  ngOnInit(): void {
    if (this.invoice) {
      this.patchForm(this.invoice);
    }
  }

  ngOnChanges(changes: SimpleChanges): void {
    if (changes['invoice'] && this.invoice) {
      this.patchForm(this.invoice);
    }
  }

  patchForm(invoice: Invoice): void {
    this.invoiceForm.patchValue({
      creditorName: invoice.creditor_name,
      creditorNIF: invoice.creditor_nif,
      debtorName: invoice.debtor_name,
      debtorNIF: invoice.debtor_nif,
      category: invoice.category,
      date: invoice.date,
      total: invoice.total,
      totalWithTaxes: invoice.total_with_taxes
    });

    // Set products
    this.products.clear();
    invoice.products.forEach((p: any) => {
      this.products.push(this.fb.group({
        name: [p.name, [Validators.required]],
        quantity: [p.quantity, [Validators.required, Validators.min(1), intValidator()]],
        price: [p.price, [Validators.required, floatValidator()]],
        vat: [p.vat, [Validators.required, intValidator()]],
        vatValue: [p.vat_value, [Validators.required, floatValidator()]]
      }));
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

  // ...existing code...
onSubmit(): void {
  if (this.invoiceForm.invalid) return;
  this.submitting = true;

  const raw = this.invoiceForm.getRawValue();

  const payload = {
    creditor_name: raw.creditorName,
    creditor_nif: raw.creditorNIF,
    debtor_name: raw.debtorName,
    debtor_nif: raw.debtorNIF,
    category: raw.category,
    date: raw.date,
    products: raw.products.map((p: any) => ({
      name: p.name,
      quantity: p.quantity,
      price: p.price,
      vat: p.vat,
      vat_value: p.vatValue
    })),
    total: raw.total,
    total_with_taxes: raw.totalWithTaxes
  };

  const stringifiedPayload = deepStringify(payload);

  let request$;
  if (this.invoice && this.invoice.id) {
    request$ = this.invoiceService.update(this.invoice.id, stringifiedPayload);
  } else {
    request$ = this.invoiceService.add(stringifiedPayload);
  }

  request$.subscribe({
    next: () => {
      alert(this.invoice ? 'Invoice updated!' : 'Invoice submitted successfully!');
      this.invoiceForm.reset();
      this.submitting = false;
      // Navigate to gallery to see the new invoice
      this.router.navigate(['/invoice-gallery']);
    },
    error: (error) => {
      console.error('Submission error:', error);
      alert('Failed to submit invoice. Please try again.');
      this.submitting = false;
    }
  });
}

}
