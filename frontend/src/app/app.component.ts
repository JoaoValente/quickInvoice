import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterModule } from '@angular/router';
import { FormsModule, ReactiveFormsModule } from '@angular/forms';
// ...other imports
import { ManualInvoiceComponent } from './components/manual-invoice/manual-invoice.component';
import { UploadInvoiceComponent } from './components/upload-invoice/upload-invoice.component';
import { InvoiceGalleryComponent } from './components/invoice-gallery/invoice-gallery.component';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule, FormsModule, RouterModule, ManualInvoiceComponent, UploadInvoiceComponent, InvoiceGalleryComponent],
  templateUrl: './app.component.html',
  styleUrl: './app.component.css'
})
export class AppComponent {
  title = 'Invoice Management';
}
