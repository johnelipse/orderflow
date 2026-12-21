import type { PaginationMeta } from "@/types/tenant";

export type AppNotification = {
  id: number;
  tenant_id: number;
  type: string;
  title: string;
  body: string;
  entity_type?: string | null;
  entity_id?: number | null;
  metadata?: Record<string, unknown> | null;
  read_at?: string | null;
  created_at: string;
};

export type NotificationListParams = {
  page?: number;
  limit?: number;
  unread_only?: boolean;
};

export type PaginatedNotificationsResponse = {
  success: true;
  message: string;
  data: AppNotification[];
  meta: PaginationMeta;
  unread_count: number;
};

export type UnreadCountResponse = {
  success: true;
  message: string;
  data: { unread_count: number };
};
