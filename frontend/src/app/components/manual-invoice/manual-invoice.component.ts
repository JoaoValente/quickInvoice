import { CommonModule } from '@angular/common';
import { Component } from '@angular/core';
import { FormArray, FormBuilder, FormGroup, Validators } from '@angular/forms';

@Component({
  selector: 'app-manual-invoice',
  standalone: true,
  imports: [CommonModule],
  templateUrl: './manual-invoice.component.html',
  styleUrls: ['./manual-invoice.component.css']
})
export class ManualInvoiceComponent {
  invoiceForm: FormGroup;

  constructor(private fb: FormBuilder) {
    this.invoiceForm = this.fb.group({
      creditorName: ['', Validators.required],
      creditorNIF: ['', Validators.required],
      debtorName: ['', Validators.required],
      debtorNIF: ['', Validators.required],
      category: ['', Validators.required],
      date: ['', Validators.required],
      products: this.fb.array([this.createProduct()]),
      total: [{ value: '', disabled: true }],
      totalWithTaxes: [{ value: '', disabled: true }]
    });

    this.invoiceForm.get('products')?.valueChanges.subscribe(() => {
      this.updateTotals();
    });
  }

  get products() {
    return this.invoiceForm.get('products') as FormArray;
  }

  createProduct(): FormGroup {
    return this.fb.group({
      name: ['', Validators.required],
      quantity: [1, [Validators.required, Validators.min(1)]],
      price: [0, [Validators.required, Validators.min(0)]],
      vat: [0, [Validators.required, Validators.min(0)]],
      vatValue: [{ value: 0, disabled: true }]
    });
  }

  addProduct() {
    this.products.push(this.createProduct());
  }

  removeLastProduct() {
  if (this.products.length > 1) {
    this.products.removeAt(this.products.length - 1);
    this.updateTotals();
  }
}

  updateTotals() {
    let total = 0;
    let totalWithTaxes = 0;
    this.products.controls.forEach((product: any) => {
      const price = product.get('price').value || 0;
      const quantity = product.get('quantity').value || 0;
      const vat = product.get('vat').value || 0;
      const vatValue = (price * quantity * vat) / 100;
      product.get('vatValue').setValue(vatValue, { emitEvent: false });
      total += price * quantity;
      totalWithTaxes += price * quantity + vatValue;
    });
    this.invoiceForm.get('total')?.setValue(total, { emitEvent: false });
    this.invoiceForm.get('totalWithTaxes')?.setValue(totalWithTaxes, { emitEvent: false });
  }

  onSubmit() {
    if (this.invoiceForm.valid) {
      alert(JSON.stringify(this.invoiceForm.getRawValue(), null, 2));
    }
  }
}