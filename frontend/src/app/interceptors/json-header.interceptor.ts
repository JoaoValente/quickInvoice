import { Injectable } from '@angular/core';
import { HttpEvent, HttpHandler, HttpInterceptor, HttpRequest } from '@angular/common/http';
import { Observable } from 'rxjs';

@Injectable()
export class JsonHeaderInterceptor implements HttpInterceptor {
  intercept(req: HttpRequest<any>, next: HttpHandler): Observable<HttpEvent<any>> {
    // Don't set Content-Type for FormData (e.g., file uploads)
    if (req.body instanceof FormData) {
      return next.handle(req);
    }

    const cloned = req.clone({
      setHeaders: { 'Content-Type': 'application/json' }
    });
    return next.handle(cloned);
  }
}