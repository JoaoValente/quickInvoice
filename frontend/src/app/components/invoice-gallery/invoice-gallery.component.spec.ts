import { ComponentFixture, TestBed } from '@angular/core/testing';

import { InvoiceGalleryComponent } from './invoice-gallery.component';

describe('InvoiceGalleryComponent', () => {
  let component: InvoiceGalleryComponent;
  let fixture: ComponentFixture<InvoiceGalleryComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [InvoiceGalleryComponent]
    })
    .compileComponents();

    fixture = TestBed.createComponent(InvoiceGalleryComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
