"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import { CheckCircle2, Clock3, DollarSign, Eye, Plus, Search, ShoppingBag } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Field, Select } from "@/components/ui/field";
import { PageHeading } from "@/components/ui/page-heading";
import { Panel, PanelHeader } from "@/components/ui/panel";
import { Pagination } from "@/components/ui/pagination";
import { StatCard } from "@/components/ui/stat-card";
import { StatusPill, statusTone } from "@/components/ui/status-pill";
import { useWorkspace } from "@/components/workspace-provider";
import { useOrder, useCreateOrder, useOrders, useUpdateOrderStatus } from "@/hooks/use-orders";
import { useCustomers } from "@/hooks/use-customers";
import { useProducts } from "@/hooks/use-products";
import { useAnalyticsOrders, useAnalyticsOverview } from "@/hooks/use-analytics";
import { formatMoney, getErrorMessage, newIdempotencyKey, roleLabel } from "@/lib/utils";
import type { MemberRole } from "@/types/auth";
import type { Customer } from "@/types/customer";
import type { CreateOrderPayload, Order, OrderStatus, PaymentStatus } from "@/types/order";
import type { Product } from "@/types/product";

function canWrite(role?: MemberRole) {
  return role === "owner" || role === "admin" || role === "manager";
}

type OrderLine = {
  key: number;
  product_id: string;
  quantity: string;
  discount_amount: string;
};

const newLine = (key: number): OrderLine => ({ key, product_id: "", quantity: "1", discount_amount: "0" });

export default function OrdersPage() {
  const { activeTenant, activeTenantId } = useWorkspace();
  const role = activeTenant?.role as MemberRole | undefined;
  const writable = canWrite(role);
  const currency = activeTenant?.currency || "UGX";

  const [page, setPage] = useState(1);
  const [searchInput, setSearchInput] = useState("");
  const [search, setSearch] = useState("");
  const [status, setStatus] = useState<"all" | OrderStatus>("all");
  const [paymentStatus, setPaymentStatus] = useState<"all" | PaymentStatus>("all");
  const limit = 10;

  const [showCreate, setShowCreate] = useState(false);
  const [customerId, setCustomerId] = useState("");
  const [lines, setLines] = useState<OrderLine[]>([newLine(1)]);
  const [lineKey, setLineKey] = useState(2);
  const [discount, setDiscount] = useState("0");
  const [tax, setTax] = useState("0");
  const [notes, setNotes] = useState("");
  const [orderStatus, setOrderStatus] = useState<Extract<OrderStatus, "pending" | "confirmed" | "processing" | "completed">>("pending");
  const [payment, setPayment] = useState<PaymentStatus>("unpaid");
  const [idempotencyKey, setIdempotencyKey] = useState(newIdempotencyKey);
  const [detailId, setDetailId] = useState<number | null>(null);

  const resetOrderForm = useCallback(() => {
    setCustomerId("");
    setLines([newLine(1)]);
    setLineKey(2);
    setDiscount("0");
    setTax("0");
    setNotes("");
    setOrderStatus("pending");
    setPayment("unpaid");
    setIdempotencyKey(newIdempotencyKey());
  }, []);

  useEffect(() => { setPage(1); }, [activeTenantId, search, status, paymentStatus]);
  useEffect(() => {
    setShowCreate(false);
    setDetailId(null);
    resetOrderForm();
  }, [activeTenantId, resetOrderForm]);

  const orderFormFingerprint = JSON.stringify({
    customerId,
    lines: lines.map((line) => [line.product_id, line.quantity, line.discount_amount]),
    discount,
    tax,
    notes,
    orderStatus,
    payment,
  });
  useEffect(() => {
    if (showCreate) setIdempotencyKey(newIdempotencyKey());
  }, [orderFormFingerprint, showCreate]);

  const params = useMemo(() => ({
    page,
    limit,
    search: search || undefined,
    status: status === "all" ? undefined : status,
    payment_status: paymentStatus === "all" ? undefined : paymentStatus,
  }), [page, limit, search, status, paymentStatus]);

  const ordersQuery = useOrders(activeTenant?.id, params, Boolean(activeTenant?.id));
  const productsQuery = useProducts(activeTenant?.id, { page: 1, limit: 100, status: "active" }, Boolean(activeTenant?.id) && showCreate);
  const customersQuery = useCustomers(
    activeTenant?.id,
    { page: 1, limit: 100, status: "active", sort: "name", direction: "asc" },
    Boolean(activeTenant?.id) && showCreate
  );
  const detailQuery = useOrder(activeTenant?.id, detailId ?? undefined, Boolean(activeTenant?.id) && Boolean(detailId));
  const createOrder = useCreateOrder(activeTenant?.id ?? 0);
  const updateStatus = useUpdateOrderStatus(activeTenant?.id ?? 0);
  const overviewQuery = useAnalyticsOverview(activeTenant?.id, Boolean(activeTenant?.id));
  const orderStatsQuery = useAnalyticsOrders(activeTenant?.id, Boolean(activeTenant?.id));

  const products: Product[] = productsQuery.data?.success ? productsQuery.data.data : [];
  const customers: Customer[] = customersQuery.data?.success ? customersQuery.data.data : [];
  const customerTotal = customersQuery.data?.success ? customersQuery.data.meta.total : 0;
  const orders: Order[] = ordersQuery.data?.success ? ordersQuery.data.data : [];
  const total = ordersQuery.data?.success ? ordersQuery.data.meta.total : 0;
  const totalPages = Math.max(1, Math.ceil(total / limit));
  const detail = detailQuery.data?.success ? detailQuery.data.data : null;
  const overview = overviewQuery.data?.success ? overviewQuery.data.data : null;
  const orderStats = orderStatsQuery.data?.success ? orderStatsQuery.data.data : null;

  const onSearchSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setSearch(searchInput.trim());
    setPage(1);
  };

  const submitOrder = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!activeTenant?.id) return;
    const items = lines.map((line) => ({
      product_id: Number(line.product_id),
      quantity: Number(line.quantity),
      discount_amount: Number(line.discount_amount || "0"),
    }));
    if (items.length === 0 || items.some((item) => !item.product_id || !Number.isInteger(item.quantity) || item.quantity <= 0)) {
      toast.error("Select a product and enter a positive quantity for every line.");
      return;
    }
    if (items.some((item) => !Number.isFinite(item.discount_amount) || item.discount_amount < 0)) {
      toast.error("Discounts must be 0 or more.");
      return;
    }
    const payload: CreateOrderPayload = {
      customer_id: customerId ? Number(customerId) : undefined,
      items,
      discount_amount: Number(discount || "0"),
      tax_amount: Number(tax || "0"),
      notes: notes.trim() || undefined,
      status: orderStatus,
      payment_status: payment,
    };
    try {
      const res = await createOrder.mutateAsync({ payload, idempotencyKey });
      if (res.success) {
        toast.success(res.message || "Order created.");
        setShowCreate(false);
        resetOrderForm();
      }
    } catch (err) {
      toast.error(getErrorMessage(err, "Unable to create order."));
    }
  };

  const changeStatus = async (order: Order, next: OrderStatus) => {
    if (!activeTenant?.id || next === order.status) return;
    if (next === "cancelled" && !confirm(`Cancel order ${order.order_number}? Stock reservations will be released.`)) return;
    try {
      const res = await updateStatus.mutateAsync({ orderId: order.id, payload: { status: next } });
      if (res.success) toast.success(`Order ${order.order_number} is now ${next}.`);
    } catch (err) {
      toast.error(getErrorMessage(err, "Unable to update order status."));
    }
  };

  if (!activeTenant) return null;

  const estimated = lines.reduce((sum, line) => {
    const product = products.find((p) => p.id === Number(line.product_id));
    if (!product) return sum;
    const qty = Number(line.quantity) || 0;
    const lineDiscount = Number(line.discount_amount) || 0;
    return sum + Math.max(0, product.price_minor * qty - lineDiscount);
  }, 0);
  const estimatedTotal = Math.max(0, estimated - (Number(discount) || 0) + (Number(tax) || 0));

  return (
    <div className="space-y-6">
      <PageHeading
        eyebrow="Sales"
        title="Orders"
        description={<>Track orders, stock movements and payments for <span className="font-medium text-foreground">{activeTenant.name}</span>.</>}
        action={
          <>
            <span className="hidden rounded-lg border border-border bg-white/80 px-3 py-2 text-xs font-medium text-muted sm:inline-flex">Role: <span className="ml-1 font-semibold text-foreground">{roleLabel(activeTenant.role)}</span></span>
            {writable && (
              <Button type="button" onClick={() => { resetOrderForm(); setShowCreate(true); setDetailId(null); }}>
                <Plus className="h-4 w-4" /> New order
              </Button>
            )}
          </>
        }
      />

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard label="Total orders" value={overview ? overview.total_orders : "—"} note="All recorded orders" icon={ShoppingBag} tone="blue" />
        <StatCard label="Pending" value={overview ? overview.pending_orders : "—"} note="Need attention" icon={Clock3} tone="amber" />
        <StatCard label="Completed" value={orderStats?.order_counts?.completed ?? "—"} note="Fulfilled successfully" icon={CheckCircle2} tone="green" />
        <StatCard label="Sales value" value={overview ? formatMoney(overview.total_revenue, currency) : "—"} note="Completed order revenue" icon={DollarSign} tone="slate" />
      </div>

      <Dialog open={showCreate && writable} onOpenChange={(open) => setShowCreate(open)}>
        <DialogContent className="max-w-4xl max-h-[90vh] overflow-y-auto">
          <DialogHeader>
            <DialogTitle>New order</DialogTitle>
            <DialogDescription>Prices come from your catalog. Stock is reserved until an order is completed. Repeated submissions of this form are safely ignored.</DialogDescription>
          </DialogHeader>
          <form onSubmit={submitOrder} className="space-y-5">
            {products.length === 0 && !productsQuery.isLoading ? (
              <div className="rounded-xl border border-dashed border-border bg-surface-alt px-5 py-8 text-center">
                <p className="text-sm font-medium text-foreground">No active products available</p>
                <p className="mt-1 text-sm text-muted">Add products in the Products page before creating an order.</p>
              </div>
            ) : (
              <>
                <div className="rounded-xl border border-border bg-surface-alt/40 p-4">
                  <Field
                    label="Customer (optional)"
                    htmlFor="order-customer"
                    hint={
                      customerTotal > customers.length
                        ? `Showing the first ${customers.length} active customers. Manage customers from the Customers page.`
                        : "Leave blank for a walk-in sale, or pick a saved customer."
                    }
                  >
                    <Select id="order-customer" value={customerId} onChange={(e) => setCustomerId(e.target.value)}>
                      <option value="">Walk-in customer</option>
                      {customers.map((customer) => (
                        <option key={customer.id} value={String(customer.id)}>
                          {customer.name}
                          {customer.phone ? ` · ${customer.phone}` : customer.email ? ` · ${customer.email}` : ""}
                        </option>
                      ))}
                    </Select>
                  </Field>
                </div>

                <div className="space-y-3">
                  {lines.map((line, index) => {
                    const product = products.find((p) => p.id === Number(line.product_id));
                    return (
                      <div key={line.key} className="grid gap-3 rounded-xl border border-border bg-surface-alt/40 p-4 md:grid-cols-[2fr_0.7fr_0.8fr_auto] md:items-end">
                        <Field label={`Product ${index + 1}`} htmlFor={`order-product-${line.key}`}>
                          <Select id={`order-product-${line.key}`} value={line.product_id} onChange={(e) => setLines((current) => current.map((l) => l.key === line.key ? { ...l, product_id: e.target.value } : l))}>
                            <option value="">Select product</option>
                            {products.map((p) => <option key={p.id} value={String(p.id)}>{p.name} · {formatMoney(p.price_minor, currency)}</option>)}
                          </Select>
                        </Field>
                        <Field label="Quantity" htmlFor={`order-qty-${line.key}`}>
                          <Input id={`order-qty-${line.key}`} type="number" min={1} value={line.quantity} onChange={(e) => setLines((current) => current.map((l) => l.key === line.key ? { ...l, quantity: e.target.value } : l))} />
                        </Field>
                        <Field label="Discount" htmlFor={`order-discount-${line.key}`}>
                          <Input id={`order-discount-${line.key}`} type="number" min={0} value={line.discount_amount} onChange={(e) => setLines((current) => current.map((l) => l.key === line.key ? { ...l, discount_amount: e.target.value } : l))} />
                        </Field>
                        <button type="button" onClick={() => setLines((current) => current.length === 1 ? [newLine(line.key)] : current.filter((l) => l.key !== line.key))} className="inline-flex h-11 items-center justify-center rounded-lg border border-border px-3 text-sm font-medium text-muted hover:bg-surface-alt hover:text-foreground">
                          {lines.length === 1 ? "Reset" : "Remove"}
                        </button>
                        {product && <p className="text-xs text-muted md:col-span-4">SKU {product.sku} · Price {formatMoney(product.price_minor, currency)}</p>}
                      </div>
                    );
                  })}
                  <Button type="button" variant="secondary" onClick={() => { setLines((current) => [...current, newLine(lineKey)]); setLineKey((k) => k + 1); }}>
                    <Plus className="h-4 w-4" /> Add line
                  </Button>
                </div>

                <div className="grid gap-4 md:grid-cols-4">
                  <Field label="Order discount" htmlFor="order-discount"><Input id="order-discount" type="number" min={0} value={discount} onChange={(e) => setDiscount(e.target.value)} /></Field>
                  <Field label="Tax" htmlFor="order-tax"><Input id="order-tax" type="number" min={0} value={tax} onChange={(e) => setTax(e.target.value)} /></Field>
                  <Field label="Initial status" htmlFor="order-status">
                    <Select id="order-status" value={orderStatus} onChange={(e) => setOrderStatus(e.target.value as typeof orderStatus)}>
                      <option value="pending">Pending</option>
                      <option value="confirmed">Confirmed</option>
                      <option value="processing">Processing</option>
                      <option value="completed">Completed</option>
                    </Select>
                  </Field>
                  <Field label="Payment" htmlFor="order-payment">
                    <Select id="order-payment" value={payment} onChange={(e) => setPayment(e.target.value as PaymentStatus)}>
                      <option value="unpaid">Unpaid</option>
                      <option value="partial">Partial</option>
                      <option value="paid">Paid</option>
                    </Select>
                  </Field>
                  <div className="md:col-span-4">
                    <Field label="Notes (optional)" htmlFor="order-notes"><Input id="order-notes" value={notes} onChange={(e) => setNotes(e.target.value)} placeholder="Delivery details or customer note" /></Field>
                  </div>
                </div>

                <div className="flex flex-col gap-3 border-t border-border pt-4 sm:flex-row sm:items-center sm:justify-between">
                  <p className="text-sm text-muted">Estimated total: <span className="font-semibold text-foreground">{formatMoney(estimatedTotal, currency)}</span></p>
                  <DialogFooter>
                    <Button type="button" variant="secondary" onClick={() => setShowCreate(false)}>Cancel</Button>
                    <Button type="submit" disabled={createOrder.isPending}>{createOrder.isPending ? "Creating..." : "Create order"}</Button>
                  </DialogFooter>
                </div>
              </>
            )}
          </form>
        </DialogContent>
      </Dialog>

      <Dialog open={!!detailId} onOpenChange={(open) => { if (!open) setDetailId(null); }}>
        <DialogContent className="max-w-5xl max-h-[90vh] overflow-y-auto">
          <DialogHeader>
            <DialogTitle>Order detail</DialogTitle>
            <DialogDescription>Items, totals and status history.</DialogDescription>
          </DialogHeader>
          {detailQuery.isLoading ? (
            <div className="space-y-3">{Array.from({ length: 4 }).map((_, i) => <div key={i} className="h-8 animate-pulse rounded bg-surface-alt" />)}</div>
          ) : detailQuery.isError || !detail ? (
            <p className="text-sm text-danger">{getErrorMessage(detailQuery.error, "Unable to load order details.")}</p>
          ) : (
            <div className="grid gap-6 lg:grid-cols-[1.4fr_0.6fr]">
              <div className="overflow-x-auto rounded-xl border border-border">
                <table className="min-w-full text-left">
                  <thead><tr className="border-b border-border bg-surface-alt"><th className="px-4 py-3 text-xs font-semibold uppercase tracking-wide text-muted">Product</th><th className="px-4 py-3 text-xs font-semibold uppercase tracking-wide text-muted">Qty</th><th className="px-4 py-3 text-xs font-semibold uppercase tracking-wide text-muted">Unit price</th><th className="px-4 py-3 text-xs font-semibold uppercase tracking-wide text-muted">Total</th></tr></thead>
                  <tbody className="divide-y divide-border">
                    {(detail.items ?? []).map((item) => (
                      <tr key={item.id}>
                        <td className="px-4 py-3"><p className="text-sm font-medium text-foreground">{item.product_name}</p><p className="text-xs text-muted">{item.sku}</p></td>
                        <td className="px-4 py-3 text-sm text-foreground">{item.quantity}</td>
                        <td className="px-4 py-3 text-sm text-foreground">{formatMoney(item.unit_price, detail.currency)}</td>
                        <td className="px-4 py-3 text-sm font-medium text-foreground">{formatMoney(item.total_price, detail.currency)}</td>
                      </tr>
                    ))}
                    {(detail.items ?? []).length === 0 && <tr><td colSpan={4} className="px-4 py-6 text-center text-sm text-muted">No items.</td></tr>}
                  </tbody>
                </table>
              </div>
              <div className="space-y-4">
                <div className="rounded-xl border border-border p-4">
                  <p className="text-xs uppercase tracking-wide text-muted">Summary</p>
                  <div className="mt-3 space-y-2 text-sm">
                    <div className="flex justify-between gap-3"><span className="text-muted">Customer</span><span className="text-right font-medium text-foreground">{detail.customer_name || "Walk-in customer"}</span></div>
                    <div className="flex justify-between"><span className="text-muted">Subtotal</span><span className="text-foreground">{formatMoney(detail.subtotal, detail.currency)}</span></div>
                    <div className="flex justify-between"><span className="text-muted">Discount</span><span className="text-foreground">-{formatMoney(detail.discount_amount, detail.currency)}</span></div>
                    <div className="flex justify-between"><span className="text-muted">Tax</span><span className="text-foreground">{formatMoney(detail.tax_amount, detail.currency)}</span></div>
                    <div className="flex justify-between border-t border-border pt-2 font-semibold"><span>Total</span><span>{formatMoney(detail.total_amount, detail.currency)}</span></div>
                  </div>
                  <div className="mt-4 flex flex-wrap gap-2"><StatusPill value={detail.status} tone={statusTone(detail.status)} /><StatusPill value={detail.payment_status} tone={statusTone(detail.payment_status)} /></div>
                </div>
                <div className="rounded-xl border border-border p-4">
                  <p className="text-xs uppercase tracking-wide text-muted">History</p>
                  <div className="mt-3 space-y-3">
                    {(detail.history ?? []).map((h) => (
                      <div key={h.id} className="flex items-center justify-between gap-3 text-sm">
                        <span className="text-muted">{h.old_status ? `${h.old_status} → ${h.new_status}` : h.new_status}</span>
                        <span className="text-xs text-muted">{new Date(h.created_at).toLocaleString()}</span>
                      </div>
                    ))}
                    {(detail.history ?? []).length === 0 && <p className="text-sm text-muted">No history yet.</p>}
                  </div>
                </div>
              </div>
            </div>
          )}
        </DialogContent>
      </Dialog>

      <Panel>
        <PanelHeader
          title="Order list"
          description="Search and manage orders in this workspace."
          action={
            <form onSubmit={onSearchSubmit} className="flex flex-col gap-2 sm:flex-row sm:items-center">
            <div className="relative">
              <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted" />
              <Input value={searchInput} onChange={(e) => setSearchInput(e.target.value)} placeholder="Search order number..." className="pl-9 sm:w-56" />
            </div>
            <select value={status} onChange={(e) => setStatus(e.target.value as "all" | OrderStatus)} className="flex h-11 rounded-lg border border-border bg-white/90 px-3.5 py-2 text-sm text-foreground outline-none transition focus:border-primary focus:ring-2 focus:ring-ring/40">
              <option value="all">All statuses</option>
              <option value="pending">Pending</option>
              <option value="confirmed">Confirmed</option>
              <option value="processing">Processing</option>
              <option value="completed">Completed</option>
              <option value="cancelled">Cancelled</option>
            </select>
            <select value={paymentStatus} onChange={(e) => setPaymentStatus(e.target.value as "all" | PaymentStatus)} className="flex h-11 rounded-lg border border-border bg-white/90 px-3.5 py-2 text-sm text-foreground outline-none transition focus:border-primary focus:ring-2 focus:ring-ring/40">
              <option value="all">All payments</option>
              <option value="unpaid">Unpaid</option>
              <option value="partial">Partial</option>
              <option value="paid">Paid</option>
              <option value="refunded">Refunded</option>
            </select>
              <Button type="submit" variant="secondary">Search</Button>
            </form>
          }
        />

        <div className="overflow-x-auto">
          <table className="min-w-full text-left">
            <thead>
              <tr className="border-b border-border bg-surface-alt">
                <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Order</th>
                <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Customer</th>
                <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Date</th>
                <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Items</th>
                <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Status</th>
                <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Payment</th>
                <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Total</th>
                <th className="px-5 py-3 text-right text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {ordersQuery.isLoading ? (
                Array.from({ length: 6 }).map((_, i) => <tr key={i}><td colSpan={8} className="px-5 py-4 sm:px-6"><div className="h-5 animate-pulse rounded bg-surface-alt" /></td></tr>)
              ) : ordersQuery.isError ? (
                <tr><td colSpan={8} className="px-5 py-8 text-sm text-danger sm:px-6">{getErrorMessage(ordersQuery.error, "Unable to load orders.")}</td></tr>
              ) : orders.length === 0 ? (
                <tr><td colSpan={8} className="px-5 py-10 text-center text-sm text-muted sm:px-6">No orders found.</td></tr>
              ) : (
                orders.map((order) => (
                  <tr key={order.id} className="hover:bg-surface-alt">
                    <td className="px-5 py-4 sm:px-6"><p className="font-mono text-[12px] font-medium text-foreground">{order.order_number}</p>{order.notes && <p className="max-w-[260px] truncate text-xs text-muted">{order.notes}</p>}</td>
                    <td className="px-5 py-4 text-sm text-foreground sm:px-6">
                      <span className="block max-w-[180px] truncate" title={order.customer_name || undefined}>
                        {order.customer_name || <span className="text-muted">Walk-in</span>}
                      </span>
                    </td>
                    <td className="px-5 py-4 text-sm text-muted sm:px-6">{new Date(order.created_at).toLocaleDateString()}</td>
                    <td className="px-5 py-4 text-sm text-foreground sm:px-6">{(order.items ?? []).length}</td>
                    <td className="px-5 py-4 sm:px-6"><StatusPill value={order.status} tone={statusTone(order.status)} /></td>
                    <td className="px-5 py-4 sm:px-6"><StatusPill value={order.payment_status} tone={statusTone(order.payment_status)} /></td>
                    <td className="px-5 py-4 text-sm font-medium text-foreground sm:px-6">{formatMoney(order.total_amount, order.currency)}</td>
                    <td className="px-5 py-4 sm:px-6">
                      <div className="flex items-center justify-end gap-2">
                        <button type="button" onClick={() => { setDetailId(order.id); setShowCreate(false); }} className="inline-flex h-8 items-center gap-1 rounded-lg border border-border bg-white px-2.5 text-xs font-medium text-foreground hover:bg-surface-alt"><Eye className="h-3.5 w-3.5" /> View</button>
                        {writable && (
                          <select
                            value={order.status}
                            onChange={(e) => changeStatus(order, e.target.value as OrderStatus)}
                            disabled={updateStatus.isPending}
                            className="h-8 rounded-lg border border-border bg-white px-2 text-xs text-foreground outline-none transition focus:border-primary focus:ring-2 focus:ring-primary/20 disabled:opacity-50"
                          >
                            <option value="pending">Pending</option>
                            <option value="confirmed">Confirmed</option>
                            <option value="processing">Processing</option>
                            <option value="completed">Completed</option>
                            <option value="cancelled">Cancelled</option>
                          </select>
                        )}
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        <Pagination page={page} totalPages={totalPages} onChange={setPage} disabled={ordersQuery.isLoading} />
      </Panel>
    </div>
  );
}
