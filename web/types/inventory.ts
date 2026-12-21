import type { PaginationMeta } from "@/types/tenant";

export type InventoryItem = {
  product_id: number;
  product_name: string;
  sku: string;
  quantity: number;
  reserved: number;
  reorder_level: number;
  low_stock: boolean;
};

export type LowStockItem = {
  product_id: number;
  product_name: string;
  sku: string;
  quantity: number;
  reserved: number;
  threshold: number;
};

export type StockMovement = {
  id: number;
  product_id: number;
  type: string;
  quantity: number;
  reason?: string | null;
  created_by: string;
  created_at: string;
};

export type AdjustStockPayload = {
  product_id: number;
  delta: number;
  reason?: string;
};

export type PaginatedInventoryResponse = {
  success: true;
  message: string;
  data: InventoryItem[];
  meta: PaginationMeta;
};

export type PaginatedLowStockResponse = {
  success: true;
  message: string;
  data: LowStockItem[];
  meta: PaginationMeta;
};

export type PaginatedMovementsResponse = {
  success: true;
  message: string;
  data: StockMovement[];
  meta: PaginationMeta;
};

export type InventoryListParams = { page?: number; limit?: number };
export type MovementListParams = { page?: number; limit?: number; product_id?: number; type?: string };
