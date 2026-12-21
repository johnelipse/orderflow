import { api } from "@/lib/axios";
import type { AuditLogListParams, PaginatedAuditLogsResponse } from "@/types/audit";

export async function getAuditLogs(tenantId: number, params?: AuditLogListParams) {
  const res = await api.get<PaginatedAuditLogsResponse>(`/tenants/${tenantId}/audit-logs`, { params });
  return res.data;
}
