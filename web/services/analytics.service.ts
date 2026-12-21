import axios from "axios";
import { api } from "@/lib/axios";
import type { ApiSuccess } from "@/types/auth";
import type { AnalyticsOrders, AnalyticsOverview, AnalyticsProducts, AnalyticsSales } from "@/types/analytics";

export type AnalyticsReportType = "sales" | "orders" | "products";

export type AnalyticsReportParams = {
  start_date?: string;
  end_date?: string;
  status?: string;
};

export type AnalyticsReportDownload = {
  blob: Blob;
  filename: string;
};

export async function getAnalyticsOverview(tenantId: number) {
  const res = await api.get<ApiSuccess<AnalyticsOverview>>(`/tenants/${tenantId}/analytics/overview`);
  return res.data;
}

export async function getAnalyticsSales(tenantId: number, params?: { start_date?: string; end_date?: string }) {
  const res = await api.get<ApiSuccess<AnalyticsSales>>(`/tenants/${tenantId}/analytics/sales`, { params });
  return res.data;
}

export async function getAnalyticsProducts(tenantId: number, params?: { limit?: number }) {
  const res = await api.get<ApiSuccess<AnalyticsProducts>>(`/tenants/${tenantId}/analytics/products`, { params });
  return res.data;
}

export async function getAnalyticsOrders(tenantId: number) {
  const res = await api.get<ApiSuccess<AnalyticsOrders>>(`/tenants/${tenantId}/analytics/orders`);
  return res.data;
}

function filenameFromDisposition(header?: string) {
  if (!header) return null;
  const match = /filename="?([^";]+)"?/i.exec(header);
  const value = match?.[1]?.trim();
  return value ? value : null;
}

export async function downloadAnalyticsReport(
  tenantId: number,
  report: AnalyticsReportType,
  params?: AnalyticsReportParams
): Promise<AnalyticsReportDownload> {
  try {
    const res = await api.get<Blob>(`/tenants/${tenantId}/analytics/export/${report}`, {
      params,
      responseType: "blob",
    });
    const disposition = res.headers["content-disposition"];
    const filename =
      filenameFromDisposition(typeof disposition === "string" ? disposition : undefined) ??
      `orderflow-${report}-report.csv`;
    return { blob: res.data, filename };
  } catch (error) {
    if (axios.isAxiosError(error) && error.response?.data instanceof Blob) {
      let message = "Unable to export report.";
      try {
        const text = await error.response.data.text();
        const parsed = JSON.parse(text) as { error?: string; message?: string };
        message = parsed.error || parsed.message || message;
      } catch {
        // Keep the generic message when the error body is not JSON.
      }
      throw new Error(message);
    }
    throw error;
  }
}
