import type { PaginatedOrdersResponse } from "@/types/order";
import type { PaginationMeta } from "@/types/tenant";

export type CustomerStatusFilter = "active" | "archived" | "all";

export type Customer = {
  id: number;
  tenant_id: number;
  name: string;
  email?: string | null;
  phone?: string | null;
  address?: string | null;
  notes?: string | null;
  archived_at?: string | null;
  created_at: string;
  updated_at: string;
};

export type CreateCustomerPayload = {
  name: string;
  email?: string;
  phone?: string;
  address?: string;
  notes?: string;
};

export type UpdateCustomerPayload = Partial<CreateCustomerPayload>;

export type CustomersListParams = {
  page?: number;
  limit?: number;
  search?: string;
  status?: CustomerStatusFilter;
  sort?: "name" | "created_at";
  direction?: "asc" | "desc";
};

export type PaginatedCustomersResponse = {
  success: true;
  message: string;
  data: Customer[];
  meta: PaginationMeta;
};

export type CustomerOrdersParams = {
  page?: number;
  limit?: number;
};

export type CustomerOrdersResponse = PaginatedOrdersResponse;
