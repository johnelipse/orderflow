import { api } from "@/lib/axios";
import type { ApiSuccess } from "@/types/auth";
import type {
  CreateCustomerPayload,
  Customer,
  CustomerOrdersParams,
  CustomerOrdersResponse,
  CustomersListParams,
  PaginatedCustomersResponse,
  UpdateCustomerPayload,
} from "@/types/customer";

export async function getCustomers(tenantId: number, params?: CustomersListParams) {
  const res = await api.get<PaginatedCustomersResponse>(`/tenants/${tenantId}/customers`, { params });
  return res.data;
}

export async function getCustomer(tenantId: number, customerId: number) {
  const res = await api.get<ApiSuccess<Customer>>(`/tenants/${tenantId}/customers/${customerId}`);
  return res.data;
}

export async function createCustomer(tenantId: number, payload: CreateCustomerPayload) {
  const res = await api.post<ApiSuccess<Customer>>(`/tenants/${tenantId}/customers`, payload);
  return res.data;
}

export async function updateCustomer(tenantId: number, customerId: number, payload: UpdateCustomerPayload) {
  const res = await api.patch<ApiSuccess<Customer>>(`/tenants/${tenantId}/customers/${customerId}`, payload);
  return res.data;
}

export async function archiveCustomer(tenantId: number, customerId: number) {
  const res = await api.delete<ApiSuccess<Customer>>(`/tenants/${tenantId}/customers/${customerId}`);
  return res.data;
}

export async function restoreCustomer(tenantId: number, customerId: number) {
  const res = await api.post<ApiSuccess<Customer>>(`/tenants/${tenantId}/customers/${customerId}/restore`);
  return res.data;
}

export async function getCustomerOrders(tenantId: number, customerId: number, params?: CustomerOrdersParams) {
  const res = await api.get<CustomerOrdersResponse>(`/tenants/${tenantId}/customers/${customerId}/orders`, { params });
  return res.data;
}
