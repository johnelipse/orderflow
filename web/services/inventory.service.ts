import { api } from "@/lib/axios";
import type { ApiSuccess } from "@/types/auth";
import type {
  AdjustStockPayload,
  InventoryItem,
  InventoryListParams,
  MovementListParams,
  PaginatedInventoryResponse,
  PaginatedLowStockResponse,
  PaginatedMovementsResponse,
} from "@/types/inventory";

export async function getInventory(tenantId: number, params?: InventoryListParams) {
  const res = await api.get<PaginatedInventoryResponse>(`/tenants/${tenantId}/inventory`, { params });
  return res.data;
}

export async function getLowStock(tenantId: number, params?: InventoryListParams) {
  const res = await api.get<PaginatedLowStockResponse>(`/tenants/${tenantId}/inventory/low-stock`, { params });
  return res.data;
}

export async function getStockMovements(tenantId: number, params?: MovementListParams) {
  const res = await api.get<PaginatedMovementsResponse>(`/tenants/${tenantId}/inventory/movements`, { params });
  return res.data;
}

export async function adjustStock(tenantId: number, payload: AdjustStockPayload) {
  const res = await api.post<ApiSuccess<InventoryItem>>(`/tenants/${tenantId}/inventory/adjustments`, payload);
  return res.data;
}
