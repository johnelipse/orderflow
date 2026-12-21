"use client";

import { useEffect, useMemo, useState } from "react";
import { Activity, Filter, History, Search, ShieldCheck } from "lucide-react";
import { useWorkspace } from "@/components/workspace-provider";
import { useAuditLogs } from "@/hooks/use-audit";
import { PageHeading } from "@/components/ui/page-heading";
import { Panel, PanelHeader } from "@/components/ui/panel";
import { StatCard } from "@/components/ui/stat-card";
import { Pagination } from "@/components/ui/pagination";
import { StatusPill } from "@/components/ui/status-pill";
import { Field, Select } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { getErrorMessage, roleLabel } from "@/lib/utils";
import type { MemberRole } from "@/types/auth";

function canView(role?: MemberRole) {
  return role === "owner" || role === "admin" || role === "manager";
}

function actionLabel(action: string) {
  return action.replace(/[._]/g, " ");
}

function formatDate(value: string) {
  const d = new Date(value);
  if (Number.isNaN(d.getTime())) return value;
  return new Intl.DateTimeFormat("en-US", { month: "short", day: "numeric", year: "numeric", hour: "numeric", minute: "2-digit" }).format(d);
}

function summarizeMetadata(metadata?: Record<string, unknown> | null) {
  if (!metadata) return "—";
  const entries = Object.entries(metadata).filter(([, v]) => v !== null && v !== undefined && v !== "");
  if (entries.length === 0) return "—";
  return entries
    .slice(0, 3)
    .map(([k, v]) => `${k.replace(/_/g, " ")}: ${Array.isArray(v) ? v.join(", ") : String(v)}`)
    .join(" · ");
}

const actionOptions = [
  "",
  "product.created",
  "product.updated",
  "product.archived",
  "category.created",
  "category.updated",
  "order.created",
  "order.status_changed",
  "inventory.adjusted",
  "member.invited",
  "member.role_changed",
  "member.removed",
  "invitation.revoked",
  "customer.created",
  "customer.updated",
  "customer.archived",
  "customer.restored",
  "report.exported",
];

export default function ActivityPage() {
  const { activeTenant, activeTenantId } = useWorkspace();
  const [page, setPage] = useState(1);
  const [action, setAction] = useState("");
  const [entityType, setEntityType] = useState("");
  const [entityId, setEntityId] = useState("");
  const limit = 20;

  useEffect(() => { setPage(1); setAction(""); setEntityType(""); setEntityId(""); }, [activeTenantId]);
  useEffect(() => { setPage(1); }, [action, entityType, entityId]);

  const readable = canView(activeTenant?.role);
  const parsedEntityId = entityId.trim() ? Number(entityId) : undefined;
  const validEntityId = parsedEntityId && Number.isInteger(parsedEntityId) && parsedEntityId > 0 ? parsedEntityId : undefined;

  const logsQuery = useAuditLogs(activeTenantId ?? undefined, {
    page,
    limit,
    action: action || undefined,
    entity_type: entityType || undefined,
    entity_id: validEntityId,
  }, readable);

  const logs = useMemo(() => (logsQuery.data?.success ? logsQuery.data.data : []), [logsQuery.data]);
  const meta = logsQuery.data?.success ? logsQuery.data.meta : null;
  const totalPages = meta ? Math.max(1, Math.ceil(meta.total / meta.limit)) : 1;

  const actionCounts = useMemo(() => {
    const counts = { total: meta?.total ?? 0, orders: 0, inventory: 0, team: 0 };
    for (const l of logs) {
      if (l.entity_type === "order") counts.orders += 1;
      if (l.entity_type === "product" && l.action.startsWith("inventory")) counts.inventory += 1;
      if (["member", "invitation"].includes(l.entity_type)) counts.team += 1;
    }
    return counts;
  }, [logs, meta?.total]);

  if (!activeTenant) return null;

  if (!readable) {
    return (
      <div className="mx-auto max-w-3xl space-y-4">
        <PageHeading eyebrow="Activity" title="Audit log" description="Track important actions across this workspace." />
        <Panel className="p-8 text-center">
          <div className="mx-auto flex h-12 w-12 items-center justify-center rounded-xl bg-primary-soft text-primary"><ShieldCheck className="h-6 w-6" /></div>
          <h2 className="mt-4 text-lg font-semibold text-foreground">Access restricted</h2>
          <p className="mx-auto mt-2 max-w-md text-sm text-muted">Audit logs are available to owners, admins, and managers. Your role is <span className="font-medium text-foreground">{roleLabel(activeTenant.role)}</span>.</p>
        </Panel>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <PageHeading
        eyebrow="Activity"
        title="Audit log"
        description={`See who changed what in ${activeTenant.name}. This helps with accountability and troubleshooting.`}
        action={<span className="hidden rounded-lg border border-border bg-white/80 px-3 py-2 text-xs font-medium text-muted sm:inline-flex">Role: <span className="ml-1 font-semibold text-foreground">{roleLabel(activeTenant.role)}</span></span>}
      />

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard label="Events (total)" value={meta?.total ?? "—"} icon={History} tone="green" />
        <StatCard label="Order events (page)" value={actionCounts.orders} icon={Activity} tone="blue" />
        <StatCard label="Inventory events (page)" value={actionCounts.inventory} icon={Filter} tone="amber" />
        <StatCard label="Team events (page)" value={actionCounts.team} icon={ShieldCheck} tone="green" />
      </div>

      <Panel>
        <PanelHeader
          title="Activity timeline"
          description="Newest actions first. Use filters to narrow down by action or entity."
          action={
            <div className="grid w-full gap-3 md:w-auto md:grid-cols-3">
              <Field label="Action" htmlFor="audit-action">
                <Select id="audit-action" value={action} onChange={(e) => setAction(e.target.value)}>
                  <option value="">All actions</option>
                  {actionOptions.filter(Boolean).map((a) => <option key={a} value={a}>{actionLabel(a)}</option>)}
                </Select>
              </Field>
              <Field label="Entity type" htmlFor="audit-entity">
                <Select id="audit-entity" value={entityType} onChange={(e) => setEntityType(e.target.value)}>
                  <option value="">All entities</option>
                  <option value="product">Product</option>
                  <option value="category">Category</option>
                  <option value="order">Order</option>
                  <option value="member">Member</option>
                  <option value="invitation">Invitation</option>
                </Select>
              </Field>
              <Field label="Entity ID" htmlFor="audit-entity-id">
                <div className="relative">
                  <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted" />
                  <Input id="audit-entity-id" value={entityId} onChange={(e) => setEntityId(e.target.value.replace(/[^\d]/g, ""))} placeholder="e.g. 12" className="pl-9" />
                </div>
              </Field>
            </div>
          }
        />
        <div className="overflow-x-auto">
          <table className="min-w-full text-left">
            <thead>
              <tr className="border-b border-border bg-surface-alt/70">
                <th className="px-5 py-3.5 text-xs font-semibold uppercase tracking-[0.08em] text-muted sm:px-6">When</th>
                <th className="px-5 py-3.5 text-xs font-semibold uppercase tracking-[0.08em] text-muted sm:px-6">Actor</th>
                <th className="px-5 py-3.5 text-xs font-semibold uppercase tracking-[0.08em] text-muted sm:px-6">Action</th>
                <th className="px-5 py-3.5 text-xs font-semibold uppercase tracking-[0.08em] text-muted sm:px-6">Entity</th>
                <th className="px-5 py-3.5 text-xs font-semibold uppercase tracking-[0.08em] text-muted sm:px-6">Details</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {logsQuery.isLoading ? (
                Array.from({ length: 6 }).map((_, i) => (
                  <tr key={i}>{Array.from({ length: 5 }).map((__, j) => <td key={j} className="px-5 py-4 sm:px-6"><div className="h-4 w-full max-w-[180px] animate-pulse rounded bg-surface-alt" /></td>)}</tr>
                ))
              ) : logsQuery.isError ? (
                <tr><td colSpan={5} className="px-6 py-12 text-center text-sm text-danger">{getErrorMessage(logsQuery.error, "Unable to load audit logs.")}</td></tr>
              ) : logs.length === 0 ? (
                <tr><td colSpan={5} className="px-6 py-14 text-center"><p className="text-sm font-medium text-foreground">No activity found</p><p className="mt-1 text-sm text-muted">Actions like product updates, order changes, and team changes will appear here.</p></td></tr>
              ) : (
                logs.map((log) => (
                  <tr key={log.id} className="transition-colors hover:bg-surface-alt/40">
                    <td className="px-5 py-4 text-sm text-foreground sm:px-6">{formatDate(log.created_at)}</td>
                    <td className="px-5 py-4 sm:px-6">
                      <p className="text-sm font-medium text-foreground">{log.actor?.name || "System / Unknown"}</p>
                      <p className="text-xs text-muted">{log.actor?.email || "Ã¢â‚¬â€"}</p>
                    </td>
                    <td className="px-5 py-4 sm:px-6"><StatusPill value={actionLabel(log.action)} tone={log.action.includes("removed") || log.action.includes("archived") || log.action.includes("revoked") ? "red" : log.action.includes("created") ? "green" : "blue"} /></td>
                    <td className="px-5 py-4 sm:px-6">
                      <p className="text-sm text-foreground capitalize">{log.entity_type}</p>
                      <p className="text-xs text-muted">{log.entity_id ? `#${log.entity_id}` : "Ã¢â‚¬â€"}</p>
                    </td>
                    <td className="px-5 py-4 text-sm text-muted sm:px-6">{summarizeMetadata(log.metadata as Record<string, unknown> | null | undefined)}</td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
        {meta && <Pagination page={meta.page} totalPages={totalPages} onChange={setPage} disabled={logsQuery.isFetching} label="Activity page" />}
      </Panel>
    </div>
  );
}




