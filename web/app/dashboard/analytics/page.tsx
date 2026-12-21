"use client";

import { useEffect, useMemo, useState } from "react";
import { BarChart3, Clock3, DollarSign, Download, Loader2, Package2, ShoppingBag, TrendingUp } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Field } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { PageHeading } from "@/components/ui/page-heading";
import { Panel, PanelHeader } from "@/components/ui/panel";
import { StatCard } from "@/components/ui/stat-card";
import { StatusPill, statusTone } from "@/components/ui/status-pill";
import { useWorkspace } from "@/components/workspace-provider";
import {
  useAnalyticsOrders,
  useAnalyticsOverview,
  useAnalyticsProducts,
  useAnalyticsSales,
  useExportAnalyticsReport,
} from "@/hooks/use-analytics";
import { cn, formatMoney, getErrorMessage, roleLabel } from "@/lib/utils";
import type { MemberRole } from "@/types/auth";
import type { AnalyticsReportType } from "@/services/analytics.service";

function canView(role?: MemberRole) {
  return role === "owner" || role === "admin" || role === "manager";
}

function shortDate(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat("en-US", { month: "short", day: "numeric" }).format(date);
}

const orderStatuses = ["pending", "confirmed", "processing", "completed", "cancelled"] as const;

const reportOptions: { value: AnalyticsReportType; label: string; description: string }[] = [
  {
    value: "sales",
    label: "Sales summary",
    description: "Daily completed-order totals grouped by currency: orders, gross sales, discounts, tax, net sales, and average order value.",
  },
  {
    value: "orders",
    label: "Orders",
    description: "One row per order in the date range, including customer, order status, payment status, gross sales, discounts, tax, and net sales.",
  },
  {
    value: "products",
    label: "Product performance",
    description: "Units sold and item revenue per product across completed orders, grouped by order currency.",
  },
];

export default function AnalyticsPage() {
  const { activeTenant, activeTenantId } = useWorkspace();
  const role = activeTenant?.role as MemberRole | undefined;
  const allowed = canView(role);
  const currency = activeTenant?.currency || "UGX";

  const [startDate, setStartDate] = useState("");
  const [endDate, setEndDate] = useState("");
  const [appliedRange, setAppliedRange] = useState<{ start_date?: string; end_date?: string }>({});

  const [showExport, setShowExport] = useState(false);
  const [exportReport, setExportReport] = useState<AnalyticsReportType>("sales");
  const [exportStart, setExportStart] = useState("");
  const [exportEnd, setExportEnd] = useState("");

  useEffect(() => {
    setShowExport(false);
    setStartDate("");
    setEndDate("");
    setAppliedRange({});
  }, [activeTenantId]);

  const overviewQuery = useAnalyticsOverview(activeTenant?.id, Boolean(activeTenant?.id) && allowed);
  const ordersQuery = useAnalyticsOrders(activeTenant?.id, Boolean(activeTenant?.id) && allowed);
  const productsQuery = useAnalyticsProducts(activeTenant?.id, { limit: 10 }, Boolean(activeTenant?.id) && allowed);
  const salesQuery = useAnalyticsSales(activeTenant?.id, appliedRange, Boolean(activeTenant?.id) && allowed);
  const exportReportMutation = useExportAnalyticsReport(activeTenant?.id);

  const overview = overviewQuery.data?.success ? overviewQuery.data.data : null;
  const orderStats = ordersQuery.data?.success ? ordersQuery.data.data : null;
  const topProducts = useMemo(() => (productsQuery.data?.success ? productsQuery.data.data.products : []), [productsQuery.data]);
  const sales = salesQuery.data?.success ? salesQuery.data.data : null;
  const salesPoints = (sales?.points ?? []).slice(-14);
  const maxRevenue = Math.max(...salesPoints.map((p) => p.revenue), 1);
  const statusRows = orderStatuses.map((status) => ({
    status,
    count: orderStats?.order_counts?.[status] ?? 0,
  }));
  const totalStatusOrders = Math.max(statusRows.reduce((sum, row) => sum + row.count, 0), 1);

  if (!activeTenant) return null;

  const openExport = () => {
    setExportReport("sales");
    setExportStart(appliedRange.start_date ?? "");
    setExportEnd(appliedRange.end_date ?? "");
    setShowExport(true);
  };

  const submitExport = async (e: React.FormEvent) => {
    e.preventDefault();
    if (exportStart && exportEnd && exportEnd < exportStart) {
      toast.error("End date must be on or after start date.");
      return;
    }
    try {
      const { blob, filename } = await exportReportMutation.mutateAsync({
        report: exportReport,
        params: {
          start_date: exportStart || undefined,
          end_date: exportEnd || undefined,
        },
      });
      const url = URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download = filename;
      document.body.appendChild(link);
      link.click();
      link.remove();
      URL.revokeObjectURL(url);
      toast.success("Report downloaded.");
      setShowExport(false);
    } catch (err) {
      toast.error(getErrorMessage(err, "Unable to export report."));
    }
  };

  const selectedReport = reportOptions.find((option) => option.value === exportReport) ?? reportOptions[0];

  if (!allowed) {
    return (
      <div className="space-y-6">
        <PageHeading
          eyebrow="Insights"
          title="Analytics"
          description={`Performance overview for ${activeTenant.name}.`}
        />
        <Panel>
          <div className="px-5 py-14 text-center sm:px-6">
            <div className="mx-auto flex h-11 w-11 items-center justify-center rounded-xl bg-primary-soft text-primary">
              <BarChart3 className="h-5 w-5" />
            </div>
            <p className="mt-4 text-base font-semibold text-foreground">Insights are restricted</p>
            <p className="mx-auto mt-2 max-w-md text-sm leading-6 text-muted">
              Analytics are available to owners, admins, and managers. Your role ({roleLabel(role)}) has view access to other areas.
            </p>
          </div>
        </Panel>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <PageHeading
        eyebrow="Insights"
        title="Analytics"
        description={<>Performance overview for <span className="font-medium text-foreground">{activeTenant.name}</span>.</>}
        action={
          <>
            <span className="hidden rounded-lg border border-border bg-white px-3 py-2 text-xs font-medium text-muted sm:inline-flex">
              Role: <span className="ml-1 font-semibold text-foreground">{roleLabel(activeTenant.role)}</span>
            </span>
            <Button type="button" variant="secondary" onClick={openExport}>
              <Download className="h-4 w-4" /> Export CSV
            </Button>
          </>
        }
      />

      <Dialog open={showExport && allowed} onOpenChange={setShowExport}>
        <DialogContent className="max-w-xl max-h-[90vh] overflow-y-auto">
          <DialogHeader>
            <DialogTitle>Export report</DialogTitle>
            <DialogDescription>
              Download a CSV for {activeTenant.name}. Files include a UTF-8 BOM so names display correctly in spreadsheet apps.
            </DialogDescription>
          </DialogHeader>
          <form onSubmit={submitExport} className="space-y-5">
            <div className="space-y-2">
              <p className="text-[13px] font-medium text-foreground">Report type</p>
              <div className="grid gap-2">
                {reportOptions.map((option) => (
                  <label
                    key={option.value}
                    className={cn(
                      "flex cursor-pointer items-start gap-3 rounded-xl border px-3.5 py-3 transition-colors",
                      exportReport === option.value
                        ? "border-primary bg-primary-soft/70"
                        : "border-border bg-white hover:bg-surface-alt"
                    )}
                  >
                    <input
                      type="radio"
                      name="report"
                      value={option.value}
                      checked={exportReport === option.value}
                      onChange={() => setExportReport(option.value)}
                      className="mt-1 h-4 w-4 accent-[var(--primary)]"
                    />
                    <span className="min-w-0">
                      <span className="block text-sm font-semibold text-foreground">{option.label}</span>
                      <span className="mt-0.5 block text-xs leading-5 text-muted">{option.description}</span>
                    </span>
                  </label>
                ))}
              </div>
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
              <Field label="Start date (optional)" htmlFor="export-start">
                <Input
                  id="export-start"
                  type="date"
                  value={exportStart}
                  onChange={(e) => setExportStart(e.target.value)}
                />
              </Field>
              <Field label="End date (optional)" htmlFor="export-end">
                <Input
                  id="export-end"
                  type="date"
                  value={exportEnd}
                  onChange={(e) => setExportEnd(e.target.value)}
                />
              </Field>
            </div>

            <div className="rounded-xl border border-border bg-surface-alt/60 px-3.5 py-3 text-xs leading-5 text-muted">
              <p className="font-semibold text-foreground">Metric definitions</p>
              <p className="mt-1">
                <span className="font-medium text-foreground">Gross sales</span> is the order subtotal before discounts.{" "}
                <span className="font-medium text-foreground">Discounts</span> are order-level discounts.{" "}
                <span className="font-medium text-foreground">Tax</span> is order tax.{" "}
                <span className="font-medium text-foreground">Net sales</span> is gross sales minus discounts plus tax.
              </p>
              <p className="mt-1">
                Monetary columns are exported in integer minor units. {selectedReport.value === "orders"
                  ? "Orders includes every status unless you narrow the range."
                  : "This report includes completed orders only."}
              </p>
            </div>

            <DialogFooter>
              <Button type="button" variant="secondary" onClick={() => setShowExport(false)} disabled={exportReportMutation.isPending}>
                Cancel
              </Button>
              <Button type="submit" disabled={exportReportMutation.isPending}>
                {exportReportMutation.isPending ? (
                  <>
                    <Loader2 className="h-4 w-4 animate-spin" /> Preparing CSV...
                  </>
                ) : (
                  <>
                    <Download className="h-4 w-4" /> Download CSV
                  </>
                )}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
        <StatCard label="Total revenue" value={overview ? formatMoney(overview.total_revenue, currency) : "—"} note="Completed orders" icon={DollarSign} tone="green" />
        <StatCard label="Total orders" value={overview ? overview.total_orders.toLocaleString() : "—"} note="All order records" icon={ShoppingBag} tone="blue" />
        <StatCard label="Pending orders" value={overview ? overview.pending_orders.toLocaleString() : "—"} note="Need attention" icon={Clock3} tone="amber" />
        <StatCard
          label="Products"
          value={overview ? `${overview.active_products} / ${overview.total_products}` : "—"}
          note="Active / total products"
          icon={Package2}
          tone="slate"
        />
      </div>

      <div className="grid gap-6 xl:grid-cols-[1.25fr_0.75fr]">
        <Panel>
          <PanelHeader
            title="Sales trend"
            description="Net sales by day from completed orders (after discounts and tax)"
            action={
              <form
                className="flex flex-col gap-2 sm:flex-row sm:items-end"
                onSubmit={(e) => {
                  e.preventDefault();
                  setAppliedRange({ start_date: startDate || undefined, end_date: endDate || undefined });
                }}
              >
                <Field label="Start" htmlFor="startDate" className="w-[130px]">
                  <Input id="startDate" type="date" value={startDate} onChange={(e) => setStartDate(e.target.value)} className="h-9" />
                </Field>
                <Field label="End" htmlFor="endDate" className="w-[130px]">
                  <Input id="endDate" type="date" value={endDate} onChange={(e) => setEndDate(e.target.value)} className="h-9" />
                </Field>
                <Button type="submit" variant="secondary" className="h-9 sm:mb-[1px]">Apply</Button>
              </form>
            }
          />
          <div className="px-5 py-6 sm:px-6">
            {salesQuery.isLoading ? (
              <div className="flex h-56 items-end gap-2">
                {Array.from({ length: 10 }).map((_, i) => <div key={i} className="h-full flex-1 animate-pulse rounded-t-md bg-surface-alt" />)}
              </div>
            ) : salesQuery.isError ? (
              <div className="rounded-xl border border-[#f0d6d5] bg-danger-soft p-4 text-sm text-danger">
                {getErrorMessage(salesQuery.error, "Unable to load sales data.")}
              </div>
            ) : salesPoints.length === 0 ? (
              <div className="flex h-56 flex-col items-center justify-center rounded-xl border border-dashed border-border bg-surface-alt text-center">
                <TrendingUp className="h-5 w-5 text-muted" />
                <p className="mt-3 text-sm font-semibold text-foreground">No sales points yet</p>
                <p className="mt-1 text-sm text-muted">Sales data appears here when completed orders are recorded.</p>
              </div>
            ) : (
              <div className="flex h-56 items-end gap-1.5 sm:gap-2">
                {salesPoints.map((point) => {
                  const height = Math.max(4, Math.round((point.revenue / maxRevenue) * 100));
                  return (
                    <div key={point.date} className="flex h-full min-w-0 flex-1 flex-col items-center gap-2">
                      <div
                        className="relative flex h-full w-full items-end"
                        title={`${point.date}: ${formatMoney(point.revenue, currency)} from ${point.orders} orders`}
                      >
                        <div className="w-full rounded-t-md bg-primary/85 transition-colors hover:bg-primary" style={{ height: `${height}%` }} />
                      </div>
                      <span className="w-full truncate text-center text-[10px] text-muted">{shortDate(point.date)}</span>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        </Panel>

        <Panel>
          <PanelHeader title="Orders by status" description="Current order distribution" />
          <div className="space-y-3 p-5 sm:p-6">
            {ordersQuery.isLoading ? (
              Array.from({ length: 5 }).map((_, i) => <div key={i} className="h-12 animate-pulse rounded-xl bg-surface-alt" />)
            ) : ordersQuery.isError ? (
              <div className="rounded-xl border border-[#f0d6d5] bg-danger-soft p-4 text-sm text-danger">
                {getErrorMessage(ordersQuery.error, "Unable to load order analytics.")}
              </div>
            ) : (
              statusRows.map((row) => {
                const percentage = Math.round((row.count / totalStatusOrders) * 100);
                return (
                  <div key={row.status} className="rounded-xl border border-border p-3.5">
                    <div className="flex items-center justify-between gap-3">
                      <StatusPill value={row.status} tone={statusTone(row.status)} />
                      <p className="text-sm font-semibold text-foreground">
                        {row.count} <span className="text-xs font-normal text-muted">{row.count === 1 ? "order" : "orders"}</span>
                      </p>
                    </div>
                    <div className="mt-3 h-1.5 overflow-hidden rounded-full bg-surface-alt">
                      <div className="h-full rounded-full bg-primary/80" style={{ width: `${percentage}%` }} />
                    </div>
                  </div>
                );
              })
            )}
          </div>
        </Panel>
      </div>

      <Panel>
        <PanelHeader title="Top products" description="Product performance by units sold and revenue" />
        <div className="overflow-x-auto">
          <table className="min-w-full text-left">
            <thead>
              <tr className="border-b border-border bg-surface-alt">
                <th className="px-5 py-3 text-[11px] font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Product</th>
                <th className="px-5 py-3 text-[11px] font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">SKU</th>
                <th className="px-5 py-3 text-[11px] font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Units sold</th>
                <th className="px-5 py-3 text-[11px] font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Revenue</th>
                <th className="px-5 py-3 text-[11px] font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Stock</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {productsQuery.isLoading ? (
                Array.from({ length: 5 }).map((_, i) => (
                  <tr key={i}><td colSpan={5} className="px-5 py-4 sm:px-6"><div className="h-5 animate-pulse rounded bg-surface-alt" /></td></tr>
                ))
              ) : productsQuery.isError ? (
                <tr><td colSpan={5} className="px-5 py-8 text-sm text-danger sm:px-6">{getErrorMessage(productsQuery.error, "Unable to load product analytics.")}</td></tr>
              ) : topProducts.length === 0 ? (
                <tr><td colSpan={5} className="px-5 py-10 text-center text-sm text-muted sm:px-6">No product performance data yet.</td></tr>
              ) : (
                topProducts.map((p) => (
                  <tr key={p.product_id} className="transition-colors hover:bg-surface-alt">
                    <td className="px-5 py-4 text-sm font-semibold text-foreground sm:px-6">{p.product_name}</td>
                    <td className="px-5 py-4 font-mono text-[12px] text-muted sm:px-6">{p.sku}</td>
                    <td className="px-5 py-4 text-sm text-foreground sm:px-6">{p.units_sold}</td>
                    <td className="px-5 py-4 text-sm font-medium text-foreground sm:px-6">{formatMoney(p.revenue, currency)}</td>
                    <td className="px-5 py-4 sm:px-6">
                      <StatusPill value={p.low_stock ? "Low stock" : "OK"} tone={p.low_stock ? "amber" : "green"} />
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </Panel>
    </div>
  );
}
