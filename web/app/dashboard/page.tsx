"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import {
  ArrowRight,
  ArrowUpRight,
  BarChart3,
  Boxes,
  ClipboardList,
  DollarSign,
  Package2,
  ShoppingBag,
  TrendingUp,
  TriangleAlert,
  Users,
} from "lucide-react";
import { useMe } from "@/hooks/use-auth";
import {
  useAnalyticsOverview,
  useAnalyticsProducts,
  useAnalyticsSales,
} from "@/hooks/use-analytics";
import { useLowStock } from "@/hooks/use-inventory";
import { useOrders } from "@/hooks/use-orders";
import { useTenantMembers } from "@/hooks/use-tenants";
import { useWorkspace } from "@/components/workspace-provider";
import { PageHeading } from "@/components/ui/page-heading";
import { Panel, PanelHeader } from "@/components/ui/panel";
import { StatCard } from "@/components/ui/stat-card";
import { StatusPill, statusTone } from "@/components/ui/status-pill";
import { formatMoney, getErrorMessage, roleLabel } from "@/lib/utils";
import type { MemberRole } from "@/types/auth";

type FocusItem = {
  title: string;
  description: string;
  icon: typeof Boxes;
  href: string;
  tag: string;
};

const roleFocus: Record<MemberRole, FocusItem[]> = {
  owner: [
    {
      title: "Review team access",
      description: "Check roles and invitations across the workspace.",
      icon: Users,
      href: "/dashboard/team",
      tag: "People",
    },
    {
      title: "Monitor performance",
      description: "Follow revenue, orders, and product movement.",
      icon: BarChart3,
      href: "/dashboard/analytics",
      tag: "Insights",
    },
    {
      title: "Oversee operations",
      description: "Keep catalog, inventory, and fulfillment in sync.",
      icon: Boxes,
      href: "/dashboard/inventory",
      tag: "Operations",
    },
  ],
  admin: [
    {
      title: "Coordinate the team",
      description: "Invite members and keep access up to date.",
      icon: Users,
      href: "/dashboard/team",
      tag: "People",
    },
    {
      title: "Maintain catalog",
      description: "Keep product details accurate and searchable.",
      icon: Package2,
      href: "/dashboard/products",
      tag: "Catalog",
    },
    {
      title: "Track orders",
      description: "Review order progress and resolve blockers.",
      icon: ClipboardList,
      href: "/dashboard/orders",
      tag: "Orders",
    },
  ],
  manager: [
    {
      title: "Watch inventory health",
      description: "Resolve low-stock alerts before they impact sales.",
      icon: Boxes,
      href: "/dashboard/inventory",
      tag: "Inventory",
    },
    {
      title: "Manage order flow",
      description: "Move orders through each stage with stock control.",
      icon: ShoppingBag,
      href: "/dashboard/orders",
      tag: "Orders",
    },
    {
      title: "Keep catalog current",
      description: "Update products and categories as things change.",
      icon: Package2,
      href: "/dashboard/products",
      tag: "Catalog",
    },
  ],
  staff: [
    {
      title: "Handle orders",
      description: "Follow order updates and support customers.",
      icon: ShoppingBag,
      href: "/dashboard/orders",
      tag: "Orders",
    },
    {
      title: "Find products quickly",
      description: "Look up product details when you need them.",
      icon: Package2,
      href: "/dashboard/products",
      tag: "Catalog",
    },
    {
      title: "Check stock levels",
      description: "See availability without changing records.",
      icon: Boxes,
      href: "/dashboard/inventory",
      tag: "Stock",
    },
  ],
};

function shortDate(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat("en-US", {
    month: "short",
    day: "numeric",
  }).format(date);
}

export default function DashboardPage() {
  const { activeTenant } = useWorkspace();
  const meQuery = useMe();
  const [greeting, setGreeting] = useState("Welcome");

  const role = (activeTenant?.role as MemberRole | undefined) ?? "staff";
  const currency = activeTenant?.currency || "UGX";
  const canManage = role === "owner" || role === "admin";

  const overviewQuery = useAnalyticsOverview(
    activeTenant?.id,
    Boolean(activeTenant?.id),
  );
  const salesQuery = useAnalyticsSales(
    activeTenant?.id,
    undefined,
    Boolean(activeTenant?.id),
  );
  const productAnalyticsQuery = useAnalyticsProducts(
    activeTenant?.id,
    { limit: 5 },
    Boolean(activeTenant?.id),
  );
  const lowStockQuery = useLowStock(
    activeTenant?.id,
    { page: 1, limit: 5 },
    Boolean(activeTenant?.id),
  );
  const ordersQuery = useOrders(
    activeTenant?.id,
    { page: 1, limit: 5 },
    Boolean(activeTenant?.id),
  );
  const membersQuery = useTenantMembers(
    activeTenant?.id,
    { page: 1, limit: 1, status: "active" },
    Boolean(activeTenant?.id) && canManage,
  );

  useEffect(() => {
    const hour = new Date().getHours();
    setGreeting(
      hour < 12
        ? "Good morning"
        : hour < 18
          ? "Good afternoon"
          : "Good evening",
    );
  }, []);

  const overview = overviewQuery.data?.success ? overviewQuery.data.data : null;
  const sales = salesQuery.data?.success ? salesQuery.data.data : null;
  const topProducts = useMemo(
    () =>
      productAnalyticsQuery.data?.success
        ? productAnalyticsQuery.data.data.products
        : [],
    [productAnalyticsQuery.data],
  );
  const lowStockItems = useMemo(
    () => (lowStockQuery.data?.success ? lowStockQuery.data.data : []),
    [lowStockQuery.data],
  );
  const lowStockTotal = lowStockQuery.data?.success
    ? lowStockQuery.data.meta.total
    : 0;
  const recentOrders = useMemo(
    () => (ordersQuery.data?.success ? ordersQuery.data.data : []),
    [ordersQuery.data],
  );
  const memberTotal = membersQuery.data?.success
    ? membersQuery.data.meta.total
    : 0;
  const user = meQuery.data?.success ? meQuery.data.data : null;
  const firstName = user?.name.split(" ")[0] || "there";
  const averageOrder =
    overview && overview.total_orders > 0
      ? Math.round(overview.total_revenue / overview.total_orders)
      : 0;
  const salesPoints = (sales?.points ?? []).slice(-14);
  const maxRevenue = Math.max(...salesPoints.map((p) => p.revenue), 1);

  if (!activeTenant) return null;

  return (
    <div className="space-y-6">
      <PageHeading
        eyebrow={activeTenant.name}
        title={`${greeting}, ${firstName}`}
        description="Here is what is happening across your workspace today."
        action={
          <>
            <Link
              href="/dashboard/analytics"
              className="inline-flex h-11 items-center gap-2 rounded-sm border border-border bg-white px-4 text-xs font-semibold text-foreground transition-colors hover:bg-surface-alt"
            >
              <BarChart3 className="h-4 w-4" /> View analytics
            </Link>
            <Link
              href="/dashboard/orders"
              className="inline-flex h-11 items-center gap-2 rounded-sm bg-primary px-4 text-xs font-semibold text-white transition-colors hover:bg-primary-hover"
            >
              <ShoppingBag className="h-4 w-4" /> Manage orders
            </Link>
          </>
        }
      />

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard
          label="Total sales"
          value={overview ? formatMoney(overview.total_revenue, currency) : "—"}
          note="Revenue from completed orders"
          icon={DollarSign}
          tone="green"
        />
        <StatCard
          label="Total orders"
          value={overview ? overview.total_orders.toLocaleString() : "—"}
          note={`${overview?.pending_orders ?? 0} awaiting attention`}
          icon={ShoppingBag}
          tone="blue"
        />
        <StatCard
          label="Average order value"
          value={overview ? formatMoney(averageOrder, currency) : "—"}
          note="Sales divided by order count"
          icon={TrendingUp}
          tone="amber"
        />
        <StatCard
          label="Low stock alerts"
          value={lowStockQuery.data?.success ? lowStockTotal : "—"}
          note="Products at or below threshold"
          icon={TriangleAlert}
          tone="red"
        />
      </div>

      <div className="grid gap-6 xl:grid-cols-[1.6fr_1fr]">
        <Panel>
          <PanelHeader
            title="Revenue trend"
            description={
              sales
                ? `${shortDate(sales.start_date)} – ${shortDate(sales.end_date)} · ${sales.points.length} data points`
                : "Revenue by day from completed orders"
            }
            action={
              <span className="inline-flex items-center gap-1.5 rounded-sm border border-border bg-surface-alt px-3 py-2 text-xs font-medium text-muted">
                <span className="h-2 w-2 rounded-full bg-primary" /> Revenue
              </span>
            }
          />
          <div className="px-5 py-6 sm:px-6">
            {salesQuery.isLoading ? (
              <div className="flex h-56 items-end gap-2">
                {Array.from({ length: 10 }).map((_, i) => (
                  <div
                    key={i}
                    className="h-full flex-1 animate-pulse rounded-t-md bg-[#f1f4f7]"
                  />
                ))}
              </div>
            ) : salesQuery.isError ? (
              <div className="rounded-xl border border-[#f0d6d5] bg-[#fdf0f0] p-4 text-sm text-[#a84a47]">
                {getErrorMessage(
                  salesQuery.error,
                  "Unable to load sales data.",
                )}
              </div>
            ) : salesPoints.length === 0 ? (
              <div className="flex h-56 flex-col items-center justify-center rounded-xl border border-dashed border-border bg-surface-alt text-center">
                <TrendingUp className="h-5 w-5 text-muted" />
                <p className="mt-3 text-sm font-semibold text-foreground">
                  No sales yet
                </p>
                <p className="mt-1 text-xs text-muted">
                  Revenue will appear here when completed orders are recorded.
                </p>
              </div>
            ) : (
              <div className="flex h-56 items-end gap-1.5 sm:gap-2">
                {salesPoints.map((point) => {
                  const height = Math.max(
                    4,
                    Math.round((point.revenue / maxRevenue) * 100),
                  );
                  return (
                    <div
                      key={point.date}
                      className="flex h-full min-w-0 flex-1 flex-col items-center gap-2"
                    >
                      <div
                        className="relative flex h-full w-full items-end"
                        title={`${point.date}: ${formatMoney(point.revenue, currency)} from ${point.orders} orders`}
                      >
                        <div
                          className="w-full rounded-t-md bg-primary/85 transition-colors hover:bg-primary"
                          style={{ height: `${height}%` }}
                        />
                      </div>
                      <span className="w-full truncate text-center text-[10px] text-muted">
                        {shortDate(point.date)}
                      </span>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        </Panel>

        <Panel>
          <PanelHeader
            title="Low stock alerts"
            description="Products that need a stock check"
            action={
              <Link
                href="/dashboard/inventory"
                className="text-xs font-semibold text-primary hover:text-primary-hover"
              >
                View all
              </Link>
            }
          />
          <div className="divide-y divide-border">
            {lowStockQuery.isLoading ? (
              Array.from({ length: 4 }).map((_, i) => (
                <div key={i} className="px-5 py-4">
                  <div className="h-10 animate-pulse rounded-lg bg-surface-alt" />
                </div>
              ))
            ) : lowStockItems.length === 0 ? (
              <div className="px-5 py-12 text-center">
                <div className="mx-auto flex h-10 w-10 items-center justify-center rounded-full bg-[#eaf7f0] text-primary">
                  <Package2 className="h-5 w-5" />
                </div>
                <p className="mt-3 text-sm font-semibold text-foreground">
                  Stock levels look healthy
                </p>
                <p className="mt-1 text-xs text-muted">
                  No products are below their threshold.
                </p>
              </div>
            ) : (
              lowStockItems.map((item) => {
                const pct = Math.min(
                  100,
                  Math.round(
                    (item.quantity / Math.max(item.threshold, 1)) * 100,
                  ),
                );
                return (
                  <div key={item.product_id} className="px-5 py-4 sm:px-6">
                    <div className="flex items-center justify-between gap-3">
                      <div className="min-w-0">
                        <p className="truncate text-sm font-semibold text-foreground">
                          {item.product_name}
                        </p>
                        <p className="truncate text-xs text-muted">
                          {item.sku}
                        </p>
                      </div>
                      <StatusPill
                        value={`${item.quantity} left`}
                        tone="amber"
                      />
                    </div>
                    <div className="mt-3 h-1.5 overflow-hidden rounded-full bg-[#f1f4f7]">
                      <div
                        className="h-full rounded-full bg-[#e2a13c]"
                        style={{ width: `${pct}%` }}
                      />
                    </div>
                    <p className="mt-1.5 text-[11px] text-muted">
                      Threshold: {item.threshold} units
                    </p>
                  </div>
                );
              })
            )}
          </div>
        </Panel>
      </div>

      <div className="grid gap-6 xl:grid-cols-[1.6fr_1fr]">
        <Panel>
          <PanelHeader
            title="Recent orders"
            description="Latest activity in this workspace"
            action={
              <Link
                href="/dashboard/orders"
                className="inline-flex items-center gap-1 text-xs font-semibold text-primary hover:text-primary-hover"
              >
                All orders <ArrowRight className="h-3.5 w-3.5" />
              </Link>
            }
          />
          <div className="overflow-x-auto">
            <table className="min-w-full text-left">
              <thead>
                <tr className="border-b border-border bg-surface-alt">
                  <th className="px-5 py-3 text-[11px] font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">
                    Order
                  </th>
                  <th className="px-5 py-3 text-[11px] font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">
                    Date
                  </th>
                  <th className="px-5 py-3 text-[11px] font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">
                    Status
                  </th>
                  <th className="px-5 py-3 text-right text-[11px] font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">
                    Total
                  </th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border">
                {ordersQuery.isLoading ? (
                  Array.from({ length: 5 }).map((_, i) => (
                    <tr key={i}>
                      <td colSpan={4} className="px-5 py-4 sm:px-6">
                        <div className="h-5 animate-pulse rounded bg-surface-alt" />
                      </td>
                    </tr>
                  ))
                ) : recentOrders.length === 0 ? (
                  <tr>
                    <td
                      colSpan={4}
                      className="px-5 py-10 text-center text-xs text-muted sm:px-6"
                    >
                      No orders yet. Create one from the Orders page.
                    </td>
                  </tr>
                ) : (
                  recentOrders.map((order) => (
                    <tr
                      key={order.id}
                      className="transition-colors hover:bg-surface-alt"
                    >
                      <td className="px-5 py-4 font-mono text-[12px] font-medium text-foreground sm:px-6">
                        {order.order_number}
                      </td>
                      <td className="px-5 py-4 text-sm text-muted sm:px-6">
                        {shortDate(order.created_at)}
                      </td>
                      <td className="px-5 py-4 sm:px-6">
                        <StatusPill
                          value={order.status}
                          tone={statusTone(order.status)}
                        />
                      </td>
                      <td className="px-5 py-4 text-right text-sm font-semibold text-foreground sm:px-6">
                        {formatMoney(order.total_amount, order.currency)}
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
        </Panel>

        <Panel>
          <PanelHeader
            title="Top products"
            description="By units sold"
            action={
              <Link
                href="/dashboard/analytics"
                className="text-xs font-semibold text-primary hover:text-primary-hover"
              >
                Full report
              </Link>
            }
          />
          <div className="divide-y divide-border">
            {productAnalyticsQuery.isLoading ? (
              Array.from({ length: 5 }).map((_, i) => (
                <div key={i} className="px-5 py-4">
                  <div className="h-9 animate-pulse rounded-lg bg-surface-alt" />
                </div>
              ))
            ) : topProducts.length === 0 ? (
              <div className="px-5 py-12 text-center text-xs text-muted">
                Product performance will appear after orders are completed.
              </div>
            ) : (
              topProducts.map((product, index) => (
                <div
                  key={product.product_id}
                  className="flex items-center gap-3 px-5 py-4 sm:px-6"
                >
                  <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-primary-soft text-xs font-bold text-primary">
                    {index + 1}
                  </span>
                  <div className="min-w-0 flex-1">
                    <p className="truncate text-sm font-semibold text-foreground">
                      {product.product_name}
                    </p>
                    <p className="truncate text-xs text-muted">{product.sku}</p>
                  </div>
                  <div className="shrink-0 text-right">
                    <p className="text-sm font-semibold text-foreground">
                      {product.units_sold}
                    </p>
                    <p className="text-[11px] text-muted">units</p>
                  </div>
                </div>
              ))
            )}
          </div>
        </Panel>
      </div>

      <div className="grid gap-6 lg:grid-cols-3">
        <Panel className="lg:col-span-2">
          <PanelHeader
            title={`${roleLabel(role)} focus`}
            description="Shortcuts for your current workspace role"
          />
          <div className="grid gap-3 p-5 sm:grid-cols-3 sm:p-6">
            {roleFocus[role].map((item) => {
              const Icon = item.icon;
              return (
                <Link
                  key={item.title}
                  href={item.href}
                  className="group rounded-xl border border-border bg-surface-alt p-4 transition-colors hover:border-[#cfe0da] hover:bg-primary-soft"
                >
                  <div className="flex items-start justify-between gap-3">
                    <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-white text-primary">
                      <Icon className="h-4 w-4" />
                    </div>
                    <ArrowUpRight className="h-4 w-4 text-muted transition-colors group-hover:text-primary" />
                  </div>
                  <p className="mt-3 text-sm font-semibold text-foreground">
                    {item.title}
                  </p>
                  <p className="mt-1 text-xs leading-5 text-muted">
                    {item.description}
                  </p>
                  <span className="mt-3 inline-block rounded-md bg-white px-2 py-1 text-[10px] font-semibold uppercase tracking-wide text-muted">
                    {item.tag}
                  </span>
                </Link>
              );
            })}
          </div>
        </Panel>

        <Panel>
          <PanelHeader title="Workspace snapshot" description="At a glance" />
          <div className="space-y-4 p-5 sm:p-6">
            <div className="flex items-center justify-between gap-4 text-sm">
              <span className="text-muted">Workspace</span>
              <span className="max-w-[160px] text-xs truncate font-semibold text-foreground">
                {activeTenant.name}
              </span>
            </div>
            <div className="flex items-center justify-between gap-4 text-sm">
              <span className="text-muted">Your role</span>
              <span className="font-semibold text-xs text-foreground">
                {roleLabel(activeTenant.role)}
              </span>
            </div>
            <div className="flex items-center justify-between gap-4 text-sm">
              <span className="text-muted">Active products</span>
              <span className="font-semibold text-foreground">
                {overview?.active_products ?? "—"}
              </span>
            </div>
            {canManage && (
              <div className="flex items-center justify-between gap-4 text-sm">
                <span className="text-muted">Team members</span>
                <span className="font-semibold text-foreground">
                  {membersQuery.data?.success ? memberTotal : "—"}
                </span>
              </div>
            )}
            <Link
              href={canManage ? "/dashboard/team" : "/dashboard/products"}
              className="mt-2 inline-flex w-full items-center justify-center gap-2 rounded-sm border border-border bg-white px-3 py-2 text-xs font-semibold text-foreground transition-colors hover:bg-surface-alt"
            >
              {canManage ? "Manage team" : "Browse catalog"}{" "}
              <ArrowRight className="h-4 w-4" />
            </Link>
          </div>
        </Panel>
      </div>
    </div>
  );
}
