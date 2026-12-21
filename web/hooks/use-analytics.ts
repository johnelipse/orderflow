"use client";

import { useMutation, useQuery } from "@tanstack/react-query";
import {
  getAnalyticsOrders,
  getAnalyticsOverview,
  getAnalyticsProducts,
  getAnalyticsSales,
  downloadAnalyticsReport,
} from "@/services/analytics.service";
import type { AnalyticsReportParams, AnalyticsReportType } from "@/services/analytics.service";

export const analyticsKeys = {
  overview: (tenantId: number) => ["tenants", tenantId, "analytics", "overview"] as const,
  sales: (tenantId: number, params?: Record<string, unknown>) => ["tenants", tenantId, "analytics", "sales", params ?? {}] as const,
  products: (tenantId: number, params?: Record<string, unknown>) => ["tenants", tenantId, "analytics", "products", params ?? {}] as const,
  orders: (tenantId: number) => ["tenants", tenantId, "analytics", "orders"] as const,
};

export function useAnalyticsOverview(tenantId?: number, enabled = true) {
  return useQuery({
    queryKey: tenantId ? analyticsKeys.overview(tenantId) : ["tenants", "analytics", "overview", "none"],
    queryFn: () => getAnalyticsOverview(tenantId as number),
    enabled: enabled && typeof tenantId === "number" && tenantId > 0,
    retry: false,
    staleTime: 30 * 1000,
  });
}

export function useAnalyticsSales(tenantId?: number, params?: { start_date?: string; end_date?: string }, enabled = true) {
  return useQuery({
    queryKey: tenantId ? analyticsKeys.sales(tenantId, params as Record<string, unknown>) : ["tenants", "analytics", "sales", "none"],
    queryFn: () => getAnalyticsSales(tenantId as number, params),
    enabled: enabled && typeof tenantId === "number" && tenantId > 0,
    retry: false,
    staleTime: 30 * 1000,
  });
}

export function useAnalyticsProducts(tenantId?: number, params?: { limit?: number }, enabled = true) {
  return useQuery({
    queryKey: tenantId ? analyticsKeys.products(tenantId, params as Record<string, unknown>) : ["tenants", "analytics", "products", "none"],
    queryFn: () => getAnalyticsProducts(tenantId as number, params),
    enabled: enabled && typeof tenantId === "number" && tenantId > 0,
    retry: false,
    staleTime: 30 * 1000,
  });
}

export function useAnalyticsOrders(tenantId?: number, enabled = true) {
  return useQuery({
    queryKey: tenantId ? analyticsKeys.orders(tenantId) : ["tenants", "analytics", "orders", "none"],
    queryFn: () => getAnalyticsOrders(tenantId as number),
    enabled: enabled && typeof tenantId === "number" && tenantId > 0,
    retry: false,
    staleTime: 30 * 1000,
  });
}

export function useExportAnalyticsReport(tenantId?: number) {
  return useMutation({
    mutationFn: ({ report, params }: { report: AnalyticsReportType; params?: AnalyticsReportParams }) => {
      if (!tenantId) throw new Error("No active workspace selected.");
      return downloadAnalyticsReport(tenantId, report, params);
    },
  });
}
