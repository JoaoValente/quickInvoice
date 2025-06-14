// src/app/app.routes.ts
import { Routes } from '@angular/router';
import { ManualInvoiceComponent } from '../components/manual-invoice/manual-invoice.component';
import { UploadInvoiceComponent } from '../components/upload-invoice/upload-invoice.component';
import { InvoiceGalleryComponent } from '../components/invoice-gallery/invoice-gallery.component';

export const routes: Routes = [
  { path: 'manual-entry', component: ManualInvoiceComponent },
  { path: 'upload-invoice', component: UploadInvoiceComponent },
  { path: 'invoice-gallery', component: InvoiceGalleryComponent },
  { path: '', redirectTo: 'manual-entry', pathMatch: 'full' }
];
