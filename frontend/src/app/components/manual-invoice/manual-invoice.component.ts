// ...existing imports...
import { Component } from '@angular/core';
import { InvoiceFormComponent } from '../invoice-form/invoice-form.component'; 

@Component({
  selector: 'app-manual-invoice',
  standalone: true,
  templateUrl: './manual-invoice.component.html',
  styleUrls: ['./manual-invoice.component.css'],
  imports: [InvoiceFormComponent]
})
export class ManualInvoiceComponent {
  


}