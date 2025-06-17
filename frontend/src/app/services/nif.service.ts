import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { environment } from '../../environment';
import { Observable } from 'rxjs';

@Injectable({ providedIn: 'root' })
export class NifService {
  private baseUrl = environment.nifsUrl;

  constructor(private http: HttpClient) {}

  validate(nif: string): Observable<any> {
    return this.http.get(`${this.baseUrl}/validate?nif=${nif}`);
  }

  addList(nifList: any[]): Observable<any> {
    return this.http.post(`${this.baseUrl}/add-list`, nifList);
  }
}