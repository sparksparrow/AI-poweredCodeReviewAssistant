import { Injectable } from '@angular/core';
import { HttpInterceptor, HttpRequest, HttpHandler, HttpEvent, HttpErrorResponse } from '@angular/common/http';
import { Observable, throwError } from 'rxjs';
import { catchError, switchMap } from 'rxjs/operators';
import { AuthService } from '../services/auth.service';
import { Router } from '@angular/router';

@Injectable()
export class AuthInterceptor implements HttpInterceptor {
  constructor(
    private authService: AuthService,
    private router: Router
  ) {}

  intercept(request: HttpRequest<any>, next: HttpHandler): Observable<HttpEvent<any>> {
    // Skip auth for login and register endpoints
    if (request.url.includes('/auth/login') || request.url.includes('/auth/register')) {
      return next.handle(request);
    }

    const token = this.authService.getToken();
    if (token) {
      request = request.clone({
        setHeaders: {
          Authorization: `Bearer ${token}`
        }
      });
    }

    return next.handle(request).pipe(
      catchError((error: HttpErrorResponse) => {
        if (error.status === 401) {
          // Token expired, try to refresh
          const refreshToken = this.authService.getRefreshToken();
          if (refreshToken) {
            return this.authService.refreshToken().pipe(
              switchMap((response) => {
                // Retry the original request with new token
                const newRequest = request.clone({
                  setHeaders: {
                    Authorization: `Bearer ${response.access_token}`
                  }
                });
                return next.handle(newRequest);
              }),
              catchError((refreshError) => {
                // Refresh failed, redirect to login
                this.authService.logout();
                this.router.navigate(['/login']);
                return throwError(refreshError);
              })
            );
          } else {
            // No refresh token, redirect to login
            this.authService.logout();
            this.router.navigate(['/login']);
          }
        }
        return throwError(error);
      })
    );
  }
}
