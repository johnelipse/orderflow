"use client";

import { useEffect, useMemo, useState } from "react";
import { AlertTriangle, Boxes, History, Package2, Plus, SlidersHorizontal } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Field, Select } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { PageHeading } from "@/components/ui/page-heading";
import { Panel, PanelHeader } from "@/components/ui/panel";
import { Pagination } from "@/components/ui/pagination";
import { StatCard } from "@/components/ui/stat-card";
import { StatusPill } from "@/components/ui/status-pill";
import { useWorkspace } from "@/components/workspace-provider";
import { useAdjustStock, useInventory, useLowStock, useStockMovements } from "@/hooks/use-inventory";
import { getErrorMessage, roleLabel } from "@/lib/utils";
import type { MemberRole } from "@/types/auth";

function canAdjust(role?: MemberRole) {
  return role === "owner" || role === "admin";
}

function formatMovementType(type: string) {
  return type.replace(/_/g, " ");
}

export default function InventoryPage() {
  const { activeTenant, activeTenantId } = useWorkspace();
  const role = activeTenant?.role as MemberRole | undefined;
  const writable = canAdjust(role);

  const [tab, setTab] = useState<"inventory" | "low-stock" | "movements">("inventory");
  const [page, setPage] = useState(1);
  const [lowPage, setLowPage] = useState(1);
  const [movementsPage, setMovementsPage] = useState(1);
  const limit = 10;

  const [adjustProductId, setAdjustProductId] = useState<string>("");
  const [delta, setDelta] = useState<string>("");
  const [reason, setReason] = useState<string>("");
  const [adjustOpen, setAdjustOpen] = useState(false);

  useEffect(() => { setPage(1); setLowPage(1); setMovementsPage(1); setAdjustProductId(""); setDelta(""); setReason(""); setAdjustOpen(false); }, [activeTenantId]);

  const inventoryQuery = useInventory(activeTenant?.id, { page, limit }, Boolean(activeTenant?.id));
  const lowStockQuery = useLowStock(activeTenant?.id, { page: lowPage, limit }, Boolean(activeTenant?.id));
  const movementsQuery = useStockMovements(activeTenant?.id, { page: movementsPage, limit }, Boolean(activeTenant?.id));
  const adjustMutation = useAdjustStock(activeTenant?.id ?? 0);

  const items = useMemo(() => (inventoryQuery.data?.success ? inventoryQuery.data.data : []), [inventoryQuery.data]);
  const lowItems = useMemo(() => (lowStockQuery.data?.success ? lowStockQuery.data.data : []), [lowStockQuery.data]);
  const movements = useMemo(() => (movementsQuery.data?.success ? movementsQuery.data.data : []), [movementsQuery.data]);

  const invTotal = inventoryQuery.data?.success ? inventoryQuery.data.meta.total : 0;
  const lowTotal = lowStockQuery.data?.success ? lowStockQuery.data.meta.total : 0;
  const movTotal = movementsQuery.data?.success ? movementsQuery.data.meta.total : 0;

  const invPages = Math.max(1, Math.ceil(invTotal / limit));
  const lowPages = Math.max(1, Math.ceil(lowTotal / limit));
  const movPages = Math.max(1, Math.ceil(movTotal / limit));

  const selectedInventoryItem = useMemo(
    () => items.find((i) => String(i.product_id) === adjustProductId) ?? null,
    [items, adjustProductId]
  );

  const onAdjust = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!activeTenant?.id) return;
    const productId = Number(adjustProductId);
    const d = Number(delta);
    if (!productId) { toast.error("Select a product to adjust."); return; }
    if (!Number.isFinite(d) || d === 0 || !Number.isInteger(d)) { toast.error("Enter a non-zero whole number delta (e.g. 10 or -2)."); return; }
    try {
      const res = await adjustMutation.mutateAsync({ product_id: productId, delta: Math.trunc(d), reason: reason.trim() || undefined });
      if (res.success) {
        toast.success(res.message || "Stock adjusted.");
        setDelta("");
        setReason("");
        setAdjustOpen(false);
      }
    } catch (err) {
      toast.error(getErrorMessage(err, "Unable to adjust stock."));
    }
  };

  if (!activeTenant) return null;

  const activeTotal = tab === "inventory" ? invTotal : tab === "low-stock" ? lowTotal : movTotal;
  const activePage = tab === "inventory" ? page : tab === "low-stock" ? lowPage : movementsPage;
  const activePages = tab === "inventory" ? invPages : tab === "low-stock" ? lowPages : movPages;
  const setActivePage = tab === "inventory" ? setPage : tab === "low-stock" ? setLowPage : setMovementsPage;
  const activeLoading = tab === "inventory" ? inventoryQuery.isLoading : tab === "low-stock" ? lowStockQuery.isLoading : movementsQuery.isLoading;

  return (
    <div className="space-y-6">
      <PageHeading
        eyebrow="Stock"
        title="Inventory"
        description={<>Track stock levels and movements for <span className="font-medium text-foreground">{activeTenant.name}</span>.</>}
        action={
          <div className="flex items-center gap-2">
            <span className="hidden rounded-lg border border-border bg-white/80 px-3 py-2 text-xs font-medium text-muted sm:inline-flex">Role: <span className="ml-1 font-semibold text-foreground">{roleLabel(activeTenant.role)}</span></span>
            {writable && <Button type="button" onClick={() => setAdjustOpen(true)}><SlidersHorizontal className="h-4 w-4" /> Adjust stock</Button>}
          </div>
        }
      />

      <div className="grid gap-4 md:grid-cols-3">
        <StatCard label="Tracked products" value={inventoryQuery.data?.success ? invTotal : "—"} note="With inventory tracking enabled" icon={Boxes} tone="blue" />
        <StatCard label="Low stock" value={lowStockQuery.data?.success ? lowTotal : "—"} note="At or below threshold" icon={AlertTriangle} tone="amber" />
        <StatCard label="Movements" value={movementsQuery.data?.success ? movTotal : "—"} note="Recorded stock changes" icon={History} tone="green" />
      </div>

      {writable && (
        <Dialog open={adjustOpen} onOpenChange={setAdjustOpen}>
          <DialogContent className="max-w-lg">
            <DialogHeader>
              <DialogTitle>Adjust stock</DialogTitle>
              <DialogDescription>Add or remove stock for a product. Use a negative number to reduce.</DialogDescription>
            </DialogHeader>
            <form onSubmit={onAdjust} className="space-y-4">
              <Field label="Product" htmlFor="adjProduct" hint={selectedInventoryItem ? `Available: ${selectedInventoryItem.quantity - selectedInventoryItem.reserved} (qty ${selectedInventoryItem.quantity}, reserved ${selectedInventoryItem.reserved})` : undefined}>
                <Select id="adjProduct" value={adjustProductId} onChange={(e) => setAdjustProductId(e.target.value)}>
                  <option value="">Select a product</option>
                  {items.map((item) => (
                    <option key={item.product_id} value={String(item.product_id)}>{item.product_name} ({item.sku})</option>
                  ))}
                </Select>
              </Field>
              <Field label="Delta" htmlFor="adjDelta" hint="Use a positive number to add stock, negative to reduce.">
                <Input id="adjDelta" type="number" step={1} value={delta} onChange={(e) => setDelta(e.target.value)} placeholder="e.g. 10 or -2" />
              </Field>
              <Field label="Reason (optional)" htmlFor="adjReason">
                <Input id="adjReason" value={reason} onChange={(e) => setReason(e.target.value)} placeholder="Stock count correction" />
              </Field>
              <DialogFooter>
                <Button type="button" variant="secondary" onClick={() => setAdjustOpen(false)}>Cancel</Button>
                <Button type="submit" disabled={adjustMutation.isPending}>
                  <Plus className="h-4 w-4" /> {adjustMutation.isPending ? "Saving..." : "Apply adjustment"}
                </Button>
              </DialogFooter>
            </form>
          </DialogContent>
        </Dialog>
      )}

      <Panel>
        <PanelHeader
          title="Stock records"
          description={`${activeTotal} ${activeTotal === 1 ? "item" : "items"}`}
          action={
            <div className="flex items-center gap-1 rounded-lg border border-border bg-surface-alt p-1">
              {([
                { key: "inventory", label: "Inventory" },
                { key: "low-stock", label: "Low stock" },
                { key: "movements", label: "Movements" },
              ] as const).map((t) => (
                <button
                  key={t.key}
                  type="button"
                  onClick={() => setTab(t.key)}
                  className={`rounded-md px-3 py-1.5 text-sm font-medium transition-colors ${tab === t.key ? "bg-white text-primary" : "text-muted hover:text-foreground"}`}
                >
                  {t.label}
                </button>
              ))}
            </div>
          }
        />

        <div className="overflow-x-auto">
          {tab === "movements" ? (
            <table className="min-w-full text-left">
              <thead>
                <tr className="border-b border-border bg-surface-alt">
                  <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">When</th>
                  <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Product</th>
                  <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Type</th>
                  <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Qty</th>
                  <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Reason</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border">
                {movementsQuery.isLoading ? (
                  Array.from({ length: 6 }).map((_, i) => (<tr key={i}><td colSpan={5} className="px-5 py-4 sm:px-6"><div className="h-5 animate-pulse rounded bg-surface-alt" /></td></tr>))
                ) : movementsQuery.isError ? (
                  <tr><td colSpan={5} className="px-5 py-8 text-sm text-danger sm:px-6">{getErrorMessage(movementsQuery.error, "Unable to load movements.")}</td></tr>
                ) : movements.length === 0 ? (
                  <tr><td colSpan={5} className="px-5 py-10 text-center text-sm text-muted sm:px-6">No stock movements yet.</td></tr>
                ) : (
                  movements.map((m) => (
                    <tr key={m.id} className="hover:bg-surface-alt">
                      <td className="px-5 py-4 text-sm text-muted sm:px-6">{new Date(m.created_at).toLocaleString()}</td>
                      <td className="px-5 py-4 text-sm text-foreground sm:px-6">#{m.product_id}</td>
                      <td className="px-5 py-4 text-sm text-foreground sm:px-6 capitalize">{formatMovementType(m.type)}</td>
                      <td className={`px-5 py-4 text-sm font-medium sm:px-6 ${m.quantity >= 0 ? "text-primary" : "text-danger"}`}>{m.quantity >= 0 ? `+${m.quantity}` : m.quantity}</td>
                      <td className="px-5 py-4 text-sm text-muted sm:px-6">{m.reason || "—"}</td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          ) : (
            <table className="min-w-full text-left">
              <thead>
                <tr className="border-b border-border bg-surface-alt">
                  <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Product</th>
                  <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">SKU</th>
                  <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">On hand</th>
                  <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Reserved</th>
                  <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Available</th>
                  <th className="px-5 py-3 text-xs font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Status</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border">
                {(tab === "inventory" ? inventoryQuery.isLoading : lowStockQuery.isLoading) ? (
                  Array.from({ length: 6 }).map((_, i) => (<tr key={i}><td colSpan={6} className="px-5 py-4 sm:px-6"><div className="h-5 animate-pulse rounded bg-surface-alt" /></td></tr>))
                ) : (tab === "inventory" ? inventoryQuery.isError : lowStockQuery.isError) ? (
                  <tr><td colSpan={6} className="px-5 py-8 text-sm text-danger sm:px-6">{getErrorMessage(tab === "inventory" ? inventoryQuery.error : lowStockQuery.error, "Unable to load inventory.")}</td></tr>
                ) : (tab === "inventory" ? items.length === 0 : lowItems.length === 0) ? (
                  <tr><td colSpan={6} className="px-5 py-10 text-center text-sm text-muted sm:px-6">{tab === "inventory" ? "No tracked inventory items found." : "No low-stock items. Nice work."}</td></tr>
                ) : tab === "inventory" ? (
                  items.map((item) => {
                    const available = item.quantity - item.reserved;
                    return (
                      <tr key={item.product_id} className="hover:bg-surface-alt">
                        <td className="px-5 py-4 sm:px-6">
                          <div className="flex items-center gap-3">
                            <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-primary-soft text-primary"><Package2 className="h-4 w-4" /></div>
                            <p className="text-sm font-medium text-foreground">{item.product_name}</p>
                          </div>
                        </td>
                        <td className="px-5 py-4 font-mono text-[12px] text-foreground sm:px-6">{item.sku}</td>
                        <td className="px-5 py-4 text-sm text-foreground sm:px-6">{item.quantity}</td>
                        <td className="px-5 py-4 text-sm text-muted sm:px-6">{item.reserved}</td>
                        <td className="px-5 py-4 text-sm font-medium text-foreground sm:px-6">{available}</td>
                        <td className="px-5 py-4 sm:px-6">
                          <StatusPill value={item.low_stock ? "Low stock" : "Healthy"} tone={item.low_stock ? "amber" : "green"} />
                        </td>
                      </tr>
                    );
                  })
                ) : (
                  lowItems.map((item) => {
                    const available = item.quantity - item.reserved;
                    return (
                      <tr key={item.product_id} className="hover:bg-surface-alt">
                        <td className="px-5 py-4 sm:px-6"><p className="text-sm font-medium text-foreground">{item.product_name}</p></td>
                        <td className="px-5 py-4 font-mono text-[12px] text-foreground sm:px-6">{item.sku}</td>
                        <td className="px-5 py-4 text-sm text-foreground sm:px-6">{item.quantity}</td>
                        <td className="px-5 py-4 text-sm text-muted sm:px-6">{item.reserved}</td>
                        <td className="px-5 py-4 text-sm font-medium text-danger sm:px-6">{available} <span className="font-normal text-muted">/ {item.threshold}</span></td>
                        <td className="px-5 py-4 sm:px-6"><StatusPill value="Low stock" tone="amber" /></td>
                      </tr>
                    );
                  })
                )}
              </tbody>
            </table>
          )}
        </div>

        <Pagination page={activePage} totalPages={activePages} onChange={setActivePage} disabled={activeLoading} />
      </Panel>
    </div>
  );
}
