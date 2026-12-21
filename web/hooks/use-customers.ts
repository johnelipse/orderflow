"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  archiveCustomer,
  createCustomer,
  getCustomer,
  getCustomerOrders,
  getCustomers,
  restoreCustomer,
  updateCustomer,
} from "@/services/customer.service";
import type {
  CreateCustomerPayload,
  CustomerOrdersParams,
  CustomersListParams,
  UpdateCustomerPayload,
} from "@/types/customer";

export const customerKeys = {
  list: (tenantId: number, params?: Record<string, unknown>) => ["tenants", tenantId, "customers", params ?? {}] as const,
  detail: (tenantId: number, customerId: number) => ["tenants", tenantId, "customers", "detail", customerId] as const,
  orders: (tenantId: number, customerId: number, params?: Record<string, unknown>) =>
    ["tenants", tenantId, "customers", customerId, "orders", params ?? {}] as const,
};

export function useCustomers(tenantId?: number, params?: CustomersListParams, enabled = true) {
  return useQuery({
    queryKey: tenantId ? customerKeys.list(tenantId, params as Record<string, unknown>) : ["tenants", "customers", "none"],
    queryFn: () => getCustomers(tenantId as number, params),
    enabled: enabled && typeof tenantId === "number" && tenantId > 0,
    retry: false,
    staleTime: 20 * 1000,
  });
}

export function useCustomer(tenantId?: number, customerId?: number, enabled = true) {
  return useQuery({
    queryKey: tenantId && customerId ? customerKeys.detail(tenantId, customerId) : ["tenants", "customers", "detail", "none"],
    queryFn: () => getCustomer(tenantId as number, customerId as number),
    enabled: enabled && typeof tenantId === "number" && tenantId > 0 && typeof customerId === "number" && customerId > 0,
    retry: false,
    staleTime: 20 * 1000,
  });
}

export function useCustomerOrders(tenantId?: number, customerId?: number, params?: CustomerOrdersParams, enabled = true) {
  return useQuery({
    queryKey:
      tenantId && customerId
        ? customerKeys.orders(tenantId, customerId, params as Record<string, unknown>)
        : ["tenants", "customers", "orders", "none"],
    queryFn: () => getCustomerOrders(tenantId as number, customerId as number, params),
    enabled: enabled && typeof tenantId === "number" && tenantId > 0 && typeof customerId === "number" && customerId > 0,
    retry: false,
    staleTime: 15 * 1000,
  });
}

function useInvalidateCustomers(tenantId: number) {
  const qc = useQueryClient();
  return async () => {
    await qc.invalidateQueries({ queryKey: ["tenants", tenantId, "customers"] });
    await qc.invalidateQueries({ queryKey: ["tenants", tenantId, "orders"] });
  };
}

export function useCreateCustomer(tenantId: number) {
  const invalidate = useInvalidateCustomers(tenantId);
  return useMutation({
    mutationFn: (payload: CreateCustomerPayload) => createCustomer(tenantId, payload),
    onSuccess: invalidate,
  });
}

export function useUpdateCustomer(tenantId: number) {
  const invalidate = useInvalidateCustomers(tenantId);
  return useMutation({
    mutationFn: ({ customerId, payload }: { customerId: number; payload: UpdateCustomerPayload }) =>
      updateCustomer(tenantId, customerId, payload),
    onSuccess: invalidate,
  });
}

export function useArchiveCustomer(tenantId: number) {
  const invalidate = useInvalidateCustomers(tenantId);
  return useMutation({
    mutationFn: (customerId: number) => archiveCustomer(tenantId, customerId),
    onSuccess: invalidate,
  });
}

export function useRestoreCustomer(tenantId: number) {
  const invalidate = useInvalidateCustomers(tenantId);
  return useMutation({
    mutationFn: (customerId: number) => restoreCustomer(tenantId, customerId),
    onSuccess: invalidate,
  });
}
