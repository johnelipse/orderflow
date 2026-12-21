export type AnalyticsOverview = {
  total_products: number;
  total_orders: number;
  total_revenue: number;
  active_products: number;
  pending_orders: number;
};

export type AnalyticsSalesPoint = {
  date: string;
  revenue: number;
  orders: number;
};

export type AnalyticsSales = {
  start_date: string;
  end_date: string;
  points: AnalyticsSalesPoint[];
};

export type AnalyticsProduct = {
  product_id: number;
  product_name: string;
  sku: string;
  units_sold: number;
  revenue: number;
  low_stock: boolean;
};

export type AnalyticsProducts = {
  products: AnalyticsProduct[];
};

export type AnalyticsOrders = {
  order_counts: Record<string, number>;
  revenue_by_date: Record<string, number>;
};
