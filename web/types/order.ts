import type { PaginationMeta } from "@/types/tenant";

export type OrderStatus = "pending" | "confirmed" | "processing" | "completed" | "cancelled";
export type PaymentStatus = "unpaid" | "paid" | "partial" | "refunded";

export type OrderItem = {
  id: number;
  tenant_id: number;
  order_id: number;
  product_id: number | null;
  product_name: string;
  sku: string;
  quantity: number;
  unit_price: number;
  discount_amount: number;
  total_price: number;
};

export type OrderStatusHistory = {
  id: number;
  old_status: OrderStatus | null;
  new_status: OrderStatus;
  changed_by: number;
  comment?: string | null;
  created_at: string;
};

export type Order = {
  id: number;
  tenant_id: number;
  customer_id?: number | null;
  customer_name?: string | null;
  order_number: string;
  status: OrderStatus;
  payment_status: PaymentStatus;
  currency: string;
  subtotal: number;
  discount_amount: number;
  tax_amount: number;
  total_amount: number;
  notes?: string | null;
  created_by: number;
  created_at: string;
  updated_at: string;
  items?: OrderItem[];
  history?: OrderStatusHistory[];
};

export type CreateOrderItemPayload = {
  product_id: number;
  quantity: number;
  discount_amount?: number;
};

export type CreateOrderPayload = {
  customer_id?: number;
  items: CreateOrderItemPayload[];
  discount_amount?: number;
  tax_amount?: number;
  notes?: string;
  status?: Extract<OrderStatus, "pending" | "confirmed" | "processing" | "completed">;
  payment_status?: PaymentStatus;
};

export type UpdateOrderStatusPayload = {
  status: OrderStatus;
  payment_status?: PaymentStatus;
  comment?: string;
};

export type OrderListParams = {
  page?: number;
  limit?: number;
  status?: OrderStatus;
  payment_status?: PaymentStatus;
  search?: string;
  start_date?: string;
  end_date?: string;
};

export type PaginatedOrdersResponse = {
  success: true;
  message: string;
  data: Order[];
  meta: PaginationMeta;
};
