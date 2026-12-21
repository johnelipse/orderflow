"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { getNotificationUnreadCount, getNotifications, markAllNotificationsRead, markNotificationRead } from "@/services/notification.service";
import type { NotificationListParams } from "@/types/notification";

export const notificationKeys = {
  list: (tenantId: number, params?: Record<string, unknown>) => ["tenants", tenantId, "notifications", params ?? {}] as const,
  unreadCount: (tenantId: number) => ["tenants", tenantId, "notifications", "unread-count"] as const,
};

export function useNotifications(tenantId?: number, params?: NotificationListParams, enabled = true) {
  return useQuery({
    queryKey: tenantId ? notificationKeys.list(tenantId, params as Record<string, unknown>) : ["tenants", "notifications", "none"],
    queryFn: () => getNotifications(tenantId as number, params),
    enabled: enabled && typeof tenantId === "number" && tenantId > 0,
    retry: false,
    staleTime: 10 * 1000,
    refetchInterval: 30 * 1000,
  });
}

export function useNotificationUnreadCount(tenantId?: number, enabled = true) {
  return useQuery({
    queryKey: tenantId ? notificationKeys.unreadCount(tenantId) : ["tenants", "notifications", "unread-count", "none"],
    queryFn: () => getNotificationUnreadCount(tenantId as number),
    enabled: enabled && typeof tenantId === "number" && tenantId > 0,
    retry: false,
    staleTime: 10 * 1000,
    refetchInterval: 30 * 1000,
  });
}

export function useMarkNotificationRead(tenantId: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (notificationId: number) => markNotificationRead(tenantId, notificationId),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["tenants", tenantId, "notifications"] });
    },
  });
}

export function useMarkAllNotificationsRead(tenantId: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => markAllNotificationsRead(tenantId),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["tenants", tenantId, "notifications"] });
    },
  });
}
