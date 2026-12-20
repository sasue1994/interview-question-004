import { HttpClient } from '@angular/common/http';
import { inject, Service } from '@angular/core';
import { Observable } from 'rxjs';

@Service()
export class RegisterService {

private readonly http = inject(HttpClient)

    save(data: any): Observable<any> {
      return this.http.post<any>('http://localhost:8080/api/v1/customer', data);
    }

}
