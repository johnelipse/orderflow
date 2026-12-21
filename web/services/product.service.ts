import { api } from "@/lib/axios";
import type { ApiSuccess } from "@/types/auth";
import type {
  Category,
  CreateCategoryPayload,
  CreateProductPayload,
  PaginatedCategoriesResponse,
  PaginatedProductsResponse,
  Product,
  ProductsListParams,
  UpdateCategoryPayload,
  UpdateProductPayload,
} from "@/types/product";

export async function getProducts(tenantId: number, params?: ProductsListParams) {
  const res = await api.get<PaginatedProductsResponse>(`/tenants/${tenantId}/products`, { params });
  return res.data;
}

export async function createProduct(tenantId: number, payload: CreateProductPayload) {
  const res = await api.post<ApiSuccess<Product>>(`/tenants/${tenantId}/products`, payload);
  return res.data;
}

export async function updateProduct(tenantId: number, productId: number, payload: UpdateProductPayload) {
  const res = await api.patch<ApiSuccess<Product>>(`/tenants/${tenantId}/products/${productId}`, payload);
  return res.data;
}

export async function archiveProduct(tenantId: number, productId: number) {
  const res = await api.delete<ApiSuccess<Product>>(`/tenants/${tenantId}/products/${productId}`);
  return res.data;
}

export async function getCategories(tenantId: number, params?: { page?: number; limit?: number }) {
  const res = await api.get<PaginatedCategoriesResponse>(`/tenants/${tenantId}/categories`, { params });
  return res.data;
}

export async function createCategory(tenantId: number, payload: CreateCategoryPayload) {
  const res = await api.post<ApiSuccess<Category>>(`/tenants/${tenantId}/categories`, payload);
  return res.data;
}

export async function updateCategory(tenantId: number, categoryId: number, payload: UpdateCategoryPayload) {
  const res = await api.patch<ApiSuccess<Category>>(`/tenants/${tenantId}/categories/${categoryId}`, payload);
  return res.data;
}
