import type { PaginationMeta } from "@/types/tenant";

export type ProductStatus = "active" | "draft" | "archived";

export type Category = {
  id: number;
  tenant_id: number;
  name: string;
  description?: string | null;
  parent_id?: number | null;
  created_at: string;
  updated_at: string;
};

export type Product = {
  id: number;
  tenant_id: number;
  category_id?: number | null;
  name: string;
  description?: string | null;
  sku: string;
  price_minor: number;
  cost_price_minor?: number | null;
  track_inventory: boolean;
  low_stock_threshold: number;
  status: ProductStatus;
  created_at: string;
  updated_at: string;
};

export type CreateCategoryPayload = {
  name: string;
  description?: string;
  parent_id?: number | null;
};

export type UpdateCategoryPayload = Partial<CreateCategoryPayload>;

export type CreateProductPayload = {
  name: string;
  sku: string;
  category_id?: number | null;
  description?: string;
  price_minor: number;
  cost_price_minor?: number | null;
  track_inventory?: boolean;
  low_stock_threshold?: number;
};

export type UpdateProductPayload = Partial<CreateProductPayload> & {
  status?: ProductStatus;
};

export type ProductsListParams = {
  page?: number;
  limit?: number;
  search?: string;
  status?: ProductStatus | "all";
  category_id?: number;
};

export type PaginatedProductsResponse = {
  success: true;
  message: string;
  data: Product[];
  meta: PaginationMeta;
};

export type PaginatedCategoriesResponse = {
  success: true;
  message: string;
  data: Category[];
  meta: PaginationMeta;
};
