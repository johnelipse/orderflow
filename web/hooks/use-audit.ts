"use client";

import { useQuery } from "@tanstack/react-query";
import { getAuditLogs } from "@/services/audit.service";
import type { AuditLogListParams } from "@/types/audit";

export const auditKeys = {
  list: (tenantId: number, params?: Record<string, unknown>) => ["tenants", tenantId, "audit-logs", params ?? {}] as const,
};

export function useAuditLogs(tenantId?: number, params?: AuditLogListParams, enabled = true) {
  return useQuery({
    queryKey: tenantId ? auditKeys.list(tenantId, params as Record<string, unknown>) : ["tenants", "audit-logs", "none"],
    queryFn: () => getAuditLogs(tenantId as number, params),
    enabled: enabled && typeof tenantId === "number" && tenantId > 0,
    retry: false,
    staleTime: 15 * 1000,
  });
}
