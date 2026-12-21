import type { PaginationMeta } from "@/types/tenant";

export type AuditActor = {
  id: number;
  name: string;
  email: string;
};

export type AuditLog = {
  id: number;
  tenant_id: number;
  user_id?: number | null;
  actor?: AuditActor | null;
  action: string;
  entity_type: string;
  entity_id?: number | null;
  metadata?: Record<string, unknown> | null;
  ip_address?: string | null;
  created_at: string;
};

export type AuditLogListParams = {
  page?: number;
  limit?: number;
  action?: string;
  entity_type?: string;
  entity_id?: number;
};

export type PaginatedAuditLogsResponse = {
  success: true;
  message: string;
  data: AuditLog[];
  meta: PaginationMeta;
};
