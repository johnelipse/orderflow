"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createOrder, getOrder, getOrders, updateOrderStatus } from "@/services/order.service";
import type { CreateOrderPayload, OrderListParams, UpdateOrderStatusPayload } from "@/types/order";

export const orderKeys = {
  list: (tenantId: number, params?: Record<string, unknown>) => ["tenants", tenantId, "orders", params ?? {}] as const,
  detail: (tenantId: number, orderId: number) => ["tenants", tenantId, "orders", "detail", orderId] as const,
};

export function useOrders(tenantId?: number, params?: OrderListParams, enabled = true) {
  return useQuery({
    queryKey: tenantId ? orderKeys.list(tenantId, params as Record<string, unknown>) : ["tenants", "orders", "none"],
    queryFn: () => getOrders(tenantId as number, params),
    enabled: enabled && typeof tenantId === "number" && tenantId > 0,
    retry: false,
    staleTime: 15 * 1000,
  });
}

export function useOrder(tenantId?: number, orderId?: number, enabled = true) {
  return useQuery({
    queryKey: tenantId && orderId ? orderKeys.detail(tenantId, orderId) : ["tenants", "orders", "detail", "none"],
    queryFn: () => getOrder(tenantId as number, orderId as number),
    enabled: enabled && typeof tenantId === "number" && tenantId > 0 && typeof orderId === "number" && orderId > 0,
    retry: false,
    staleTime: 15 * 1000,
  });
}

function useInvalidateOrders(tenantId: number) {
  const qc = useQueryClient();
  return async () => {
    await qc.invalidateQueries({ queryKey: ["tenants", tenantId, "orders"] });
    await qc.invalidateQueries({ queryKey: ["tenants", tenantId, "analytics"] });
    await qc.invalidateQueries({ queryKey: ["tenants", tenantId, "inventory"] });
    await qc.invalidateQueries({ queryKey: ["tenants", tenantId, "products"] });
  };
}

export function useCreateOrder(tenantId: number) {
  const invalidate = useInvalidateOrders(tenantId);
  return useMutation({
    mutationFn: ({ payload, idempotencyKey }: { payload: CreateOrderPayload; idempotencyKey: string }) =>
      createOrder(tenantId, payload, idempotencyKey),
    onSuccess: invalidate,
  });
}

export function useUpdateOrderStatus(tenantId: number) {
  const invalidate = useInvalidateOrders(tenantId);
  return useMutation({
    mutationFn: ({ orderId, payload }: { orderId: number; payload: UpdateOrderStatusPayload }) =>
      updateOrderStatus(tenantId, orderId, payload),
    onSuccess: invalidate,
  });
}
