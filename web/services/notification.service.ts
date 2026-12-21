import { api } from "@/lib/axios";
import type { ApiSuccess } from "@/types/auth";
import type { NotificationListParams, PaginatedNotificationsResponse, UnreadCountResponse } from "@/types/notification";

export async function getNotifications(tenantId: number, params?: NotificationListParams) {
  const res = await api.get<PaginatedNotificationsResponse>(`/tenants/${tenantId}/notifications`, { params });
  return res.data;
}

export async function getNotificationUnreadCount(tenantId: number) {
  const res = await api.get<UnreadCountResponse>(`/tenants/${tenantId}/notifications/unread-count`);
  return res.data;
}

export async function markNotificationRead(tenantId: number, notificationId: number) {
  const res = await api.post<ApiSuccess<null>>(`/tenants/${tenantId}/notifications/${notificationId}/read`);
  return res.data;
}

export async function markAllNotificationsRead(tenantId: number) {
  const res = await api.post<ApiSuccess<null>>(`/tenants/${tenantId}/notifications/read-all`);
  return res.data;
}
