import { api } from "@/lib/axios";
import type { ApiSuccess } from "@/types/auth";
import type {
  CreateOrderPayload,
  Order,
  OrderListParams,
  PaginatedOrdersResponse,
  UpdateOrderStatusPayload,
} from "@/types/order";

export async function getOrders(tenantId: number, params?: OrderListParams) {
  const res = await api.get<PaginatedOrdersResponse>(`/tenants/${tenantId}/orders`, { params });
  return res.data;
}

export async function getOrder(tenantId: number, orderId: number) {
  const res = await api.get<ApiSuccess<Order>>(`/tenants/${tenantId}/orders/${orderId}`);
  return res.data;
}

export async function createOrder(tenantId: number, payload: CreateOrderPayload, idempotencyKey: string) {
  const res = await api.post<ApiSuccess<Order>>(`/tenants/${tenantId}/orders`, payload, {
    headers: { "Idempotency-Key": idempotencyKey },
  });
  return res.data;
}

export async function updateOrderStatus(tenantId: number, orderId: number, payload: UpdateOrderStatusPayload) {
  const res = await api.patch<ApiSuccess<Order>>(`/tenants/${tenantId}/orders/${orderId}/status`, payload);
  return res.data;
}
