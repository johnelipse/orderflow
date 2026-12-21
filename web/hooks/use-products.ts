"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  archiveProduct,
  createCategory,
  createProduct,
  getCategories,
  getProducts,
  updateCategory,
  updateProduct,
} from "@/services/product.service";
import type {
  CreateCategoryPayload,
  CreateProductPayload,
  ProductsListParams,
  UpdateCategoryPayload,
  UpdateProductPayload,
} from "@/types/product";

export const productKeys = {
  list: (tenantId: number, params?: Record<string, unknown>) => ["tenants", tenantId, "products", params ?? {}] as const,
  categories: (tenantId: number, params?: Record<string, unknown>) => ["tenants", tenantId, "categories", params ?? {}] as const,
};

export function useProducts(tenantId?: number, params?: ProductsListParams, enabled = true) {
  return useQuery({
    queryKey: tenantId ? productKeys.list(tenantId, params as Record<string, unknown>) : ["tenants", "products", "none"],
    queryFn: () => getProducts(tenantId as number, params),
    enabled: enabled && typeof tenantId === "number" && tenantId > 0,
    retry: false,
    staleTime: 20 * 1000,
  });
}

export function useCategories(tenantId?: number, params?: { page?: number; limit?: number }, enabled = true) {
  return useQuery({
    queryKey: tenantId ? productKeys.categories(tenantId, params as Record<string, unknown>) : ["tenants", "categories", "none"],
    queryFn: () => getCategories(tenantId as number, params),
    enabled: enabled && typeof tenantId === "number" && tenantId > 0,
    retry: false,
    staleTime: 60 * 1000,
  });
}

export function useCreateProduct(tenantId: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateProductPayload) => createProduct(tenantId, payload),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["tenants", tenantId, "products"] });
    },
  });
}

export function useUpdateProduct(tenantId: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ productId, payload }: { productId: number; payload: UpdateProductPayload }) =>
      updateProduct(tenantId, productId, payload),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["tenants", tenantId, "products"] });
    },
  });
}

export function useArchiveProduct(tenantId: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (productId: number) => archiveProduct(tenantId, productId),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["tenants", tenantId, "products"] });
    },
  });
}

export function useCreateCategory(tenantId: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateCategoryPayload) => createCategory(tenantId, payload),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["tenants", tenantId, "categories"] });
    },
  });
}

export function useUpdateCategory(tenantId: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ categoryId, payload }: { categoryId: number; payload: UpdateCategoryPayload }) =>
      updateCategory(tenantId, categoryId, payload),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["tenants", tenantId, "categories"] });
    },
  });
}
