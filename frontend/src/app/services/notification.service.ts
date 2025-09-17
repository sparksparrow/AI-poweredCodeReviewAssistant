import { Injectable } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable, BehaviorSubject } from 'rxjs';

export interface Notification {
  id: string;
  user_id: string;
  type: string;
  title: string;
  message: string;
  priority: string;
  channel: string;
  is_read: boolean;
  metadata?: any;
  created_at: string;
  updated_at: string;
}

export interface SendNotificationRequest {
  user_id: string;
  type: string;
  title: string;
  message: string;
  priority?: string;
  channel?: string;
  metadata?: any;
}

export interface ListNotificationsResponse {
  notifications: Notification[];
  total: number;
  page: number;
  page_size: number;
}

@Injectable({
  providedIn: 'root'
})
export class NotificationService {
  private readonly API_URL = 'http://localhost:8080/api/v1/api/notifications';
  private unreadCountSubject = new BehaviorSubject<number>(0);
  public unreadCount$ = this.unreadCountSubject.asObservable();

  constructor(private http: HttpClient) {
    // Initialize unread count
    this.updateUnreadCount();
  }

  listNotifications(userId?: string, page: number = 1, pageSize: number = 10, unreadOnly: boolean = false): Observable<ListNotificationsResponse> {
    let params = new HttpParams()
      .set('page', page.toString())
      .set('page_size', pageSize.toString())
      .set('unread_only', unreadOnly.toString());

    if (userId) {
      params = params.set('user_id', userId);
    }

    return this.http.get<ListNotificationsResponse>(this.API_URL, { params });
  }

  getNotification(id: string): Observable<Notification> {
    return this.http.get<Notification>(`${this.API_URL}/${id}`);
  }

  markAsRead(id: string): Observable<{ message: string }> {
    return this.http.put<{ message: string }>(`${this.API_URL}/${id}/read`, {});
  }

  deleteNotification(id: string): Observable<{ message: string }> {
    return this.http.delete<{ message: string }>(`${this.API_URL}/${id}`);
  }

  sendNotification(request: SendNotificationRequest): Observable<Notification> {
    return this.http.post<Notification>(`${this.API_URL}/send`, request);
  }

  updateUnreadCount(): void {
    this.listNotifications(undefined, 1, 1, true).subscribe({
      next: (response) => {
        this.unreadCountSubject.next(response.total);
      },
      error: (error) => {
        console.error('Failed to update unread count:', error);
      }
    });
  }

  getTypeIcon(type: string): string {
    switch (type.toLowerCase()) {
      case 'info': return 'info';
      case 'warning': return 'warning';
      case 'error': return 'error';
      case 'success': return 'check_circle';
      case 'analysis': return 'analytics';
      case 'system': return 'settings';
      default: return 'notifications';
    }
  }

  getTypeColor(type: string): string {
    switch (type.toLowerCase()) {
      case 'info': return '#2196f3';
      case 'warning': return '#ff9800';
      case 'error': return '#f44336';
      case 'success': return '#4caf50';
      case 'analysis': return '#9c27b0';
      case 'system': return '#607d8b';
      default: return '#757575';
    }
  }

  getPriorityIcon(priority: string): string {
    switch (priority.toLowerCase()) {
      case 'critical': return 'priority_high';
      case 'high': return 'keyboard_arrow_up';
      case 'medium': return 'remove';
      case 'low': return 'keyboard_arrow_down';
      default: return 'help';
    }
  }

  formatRelativeTime(dateString: string): string {
    const date = new Date(dateString);
    const now = new Date();
    const diffInSeconds = Math.floor((now.getTime() - date.getTime()) / 1000);

    if (diffInSeconds < 60) {
      return 'Just now';
    } else if (diffInSeconds < 3600) {
      const minutes = Math.floor(diffInSeconds / 60);
      return `${minutes} minute${minutes > 1 ? 's' : ''} ago`;
    } else if (diffInSeconds < 86400) {
      const hours = Math.floor(diffInSeconds / 3600);
      return `${hours} hour${hours > 1 ? 's' : ''} ago`;
    } else if (diffInSeconds < 2592000) {
      const days = Math.floor(diffInSeconds / 86400);
      return `${days} day${days > 1 ? 's' : ''} ago`;
    } else {
      return date.toLocaleDateString();
    }
  }
}
