import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterModule } from '@angular/router';

@Component({
  selector: 'app-upload-invoice',
  standalone: true,
  templateUrl: './upload-invoice.component.html',
  styleUrls: ['./upload-invoice.component.css'],
  imports: [CommonModule, RouterModule ]
})
export class UploadInvoiceComponent {
  files: File[] = [];
  isDragOver = false;

  // Update the files array when the user selects files manually
  onFileChange(event: any): void {
    if (event.target.files && event.target.files.length > 0) {
      this.files = Array.from(event.target.files);
    }
  }

  // Mark the drop zone as active when files are dragged over it
  onDragOver(event: DragEvent): void {
    event.preventDefault();
    event.stopPropagation();
    this.isDragOver = true;
    if (event.dataTransfer && event.dataTransfer.files && event.dataTransfer.files.length > 0) {
      this.files = Array.from(event.dataTransfer.files);
    }
  }

  // Reset the drop zone state when the dragged files leave the area
  onDragLeave(event: DragEvent): void {
    event.preventDefault();
    event.stopPropagation();
    this.isDragOver = false;
  }

  // Handle file selection when files are dropped into the drop zone
  onDrop(event: DragEvent): void {
    event.preventDefault();
    event.stopPropagation();
    this.isDragOver = false;
    if (event.dataTransfer && event.dataTransfer.files && event.dataTransfer.files.length > 0) {
      this.files = Array.from(event.dataTransfer.files);
    }
  }

  // Helper method to join the file names into a single string
  getFileNames(): string {
    return this.files.map(file => file.name).join(', ');
  }

  // Placeholder method for handling the upload process
  uploadFiles(): void {
    console.log('Uploading files:', this.files);
    // Insert your service call here, for example:
    // this.invoiceService.upload(this.files).subscribe(...);
  }
}
