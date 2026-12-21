"use client";

import { useEffect, useMemo, useState } from "react";
import { Bell, Check, CheckCheck, Clock3, Package2, ShoppingBag, Users } from "lucide-react";
import { toast } from "sonner";
import { useWorkspace } from "@/components/workspace-provider";
import { useMarkAllNotificationsRead, useMarkNotificationRead, useNotifications } from "@/hooks/use-notifications";
import { PageHeading } from "@/components/ui/page-heading";
import { Panel, PanelHeader } from "@/components/ui/panel";
import { Pagination } from "@/components/ui/pagination";
import { StatCard } from "@/components/ui/stat-card";
import { Button } from "@/components/ui/button";
import { Field, Select } from "@/components/ui/field";
import { getErrorMessage, roleLabel } from "@/lib/utils";


function formatDate(value: string) {
  const d = new Date(value);
  if (Number.isNaN(d.getTime())) return value;
  return new Intl.DateTimeFormat("en-US", { month: "short", day: "numeric", year: "numeric", hour: "numeric", minute: "2-digit" }).format(d);
}

function typeIcon(type: string) {
  if (type.startsWith("order.")) return ShoppingBag;
  if (type.startsWith("inventory.")) return Package2;
  if (type.startsWith("member.") || type.startsWith("invitation.")) return Users;
  return Bell;
}

export default function NotificationsPage() {
  const { activeTenant, activeTenantId } = useWorkspace();
  const [page, setPage] = useState(1);
  const [unreadOnly, setUnreadOnly] = useState("false");
  const limit = 20;

  useEffect(() => { setPage(1); setUnreadOnly("false"); }, [activeTenantId]);
  useEffect(() => { setPage(1); }, [unreadOnly]);

  const params = useMemo(() => ({ page, limit, unread_only: unreadOnly === "true" ? true : undefined }), [page, unreadOnly]);
  const query = useNotifications(activeTenantId ?? undefined, params, !!activeTenantId);
  const markOne = useMarkNotificationRead(activeTenantId ?? 0);
  const markAll = useMarkAllNotificationsRead(activeTenantId ?? 0);

  const items = query.data?.success ? query.data.data : [];
  const meta = query.data?.success ? query.data.meta : null;
  const unreadCount = query.data?.success ? query.data.unread_count : 0;
  const totalPages = meta ? Math.max(1, Math.ceil(meta.total / meta.limit)) : 1;

  if (!activeTenant) return null;

  const handleMarkAll = async () => {
    if (!activeTenantId) return;
    try {
      await markAll.mutateAsync();
      toast.success("All notifications marked as read.");
    } catch (err) {
      toast.error(getErrorMessage(err, "Unable to mark notifications as read."));
    }
  };

  const handleMarkOne = async (id: number) => {
    if (!activeTenantId) return;
    try {
      await markOne.mutateAsync(id);
    } catch (err) {
      toast.error(getErrorMessage(err, "Unable to update notification."));
    }
  };

  return (
    <div className="space-y-6">
      <PageHeading
        eyebrow="Notifications"
        title="Notifications center"
        description={`Stay on top of important activity in ${activeTenant.name}.`}
        action={
          <div className="flex items-center gap-2">
            <span className="hidden rounded-lg border border-border bg-white/80 px-3 py-2 text-xs font-medium text-muted sm:inline-flex">Role: <span className="ml-1 font-semibold text-foreground">{roleLabel(activeTenant.role)}</span></span>
            <Button type="button" variant="secondary" onClick={handleMarkAll} disabled={markAll.isPending || unreadCount === 0}>
              <CheckCheck className="h-4 w-4" /> {markAll.isPending ? "Updating..." : "Mark all read"}
            </Button>
          </div>
        }
      />

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
        <StatCard label="Unread" value={unreadCount} icon={Bell} tone="green" />
        <StatCard label="Total (current view)" value={meta?.total ?? "â€”"} icon={Clock3} tone="blue" />
        <StatCard label="Workspace" value={activeTenant.name} icon={Users} tone="green" />
      </div>

      <Panel>
        <PanelHeader
          title="Inbox"
          description="Order updates, low-stock alerts, and team activity."
          action={
            <div className="w-full sm:w-52">
              <Field label="Filter" htmlFor="notif-filter">
                <Select id="notif-filter" value={unreadOnly} onChange={(e) => setUnreadOnly(e.target.value)}>
                  <option value="false">All notifications</option>
                  <option value="true">Unread only</option>
                </Select>
              </Field>
            </div>
          }
        />
        <div className="divide-y divide-border">
          {query.isLoading ? (
            Array.from({ length: 6 }).map((_, i) => (
              <div key={i} className="px-5 py-4 sm:px-6"><div className="h-4 w-2/3 animate-pulse rounded bg-surface-alt" /><div className="mt-2 h-3 w-1/2 animate-pulse rounded bg-surface-alt" /></div>
            ))
          ) : query.isError ? (
            <div className="px-6 py-12 text-center text-sm text-danger">{getErrorMessage(query.error, "Unable to load notifications.")}</div>
          ) : items.length === 0 ? (
            <div className="px-6 py-14 text-center">
              <div className="mx-auto flex h-12 w-12 items-center justify-center rounded-xl bg-primary-soft text-primary"><Bell className="h-6 w-6" /></div>
              <p className="mt-4 text-sm font-medium text-foreground">No notifications</p>
              <p className="mt-1 text-sm text-muted">You&apos;re all caught up. New alerts will appear here.</p>
            </div>
          ) : (
            items.map((n) => {
              const Icon = typeIcon(n.type);
              const unread = !n.read_at;
              return (
                <div key={n.id} className={`flex items-start gap-4 px-5 py-4 sm:px-6 ${unread ? "bg-primary-soft/25" : "bg-transparent"}`}>
                  <div className={`mt-0.5 flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border ${unread ? "border-[#cde3e3] bg-white text-primary" : "border-border bg-surface-alt text-muted"}`}>
                    <Icon className="h-4 w-4" />
                  </div>
                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <p className={`text-sm ${unread ? "font-semibold text-foreground" : "font-medium text-foreground"}`}>{n.title}</p>
                      {unread && <span className="inline-flex rounded-full bg-primary/10 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-primary">New</span>}
                    </div>
                    <p className="mt-1 text-sm text-muted">{n.body}</p>
                    <div className="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted">
                      <span>{formatDate(n.created_at)}</span>
                      <span className="capitalize">{n.type.replace(/[._]/g, " ")}</span>
                      {n.entity_type && <span className="capitalize">{n.entity_type}{n.entity_id ? ` #${n.entity_id}` : ""}</span>}
                    </div>
                  </div>
                  <div className="shrink-0">
                    {unread ? (
                      <button
                        type="button"
                        onClick={() => handleMarkOne(n.id)}
                        disabled={markOne.isPending}
                        className="inline-flex items-center gap-1.5 rounded-lg border border-border bg-white px-3 py-2 text-xs font-medium text-foreground hover:bg-surface-alt disabled:opacity-60"
                      >
                        <Check className="h-3.5 w-3.5" /> Mark read
                      </button>
                    ) : (
                      <span className="inline-flex items-center gap-1.5 rounded-lg px-3 py-2 text-xs text-muted">
                        <CheckCheck className="h-3.5 w-3.5" /> Read
                      </span>
                    )}
                  </div>
                </div>
              );
            })
          )}
        </div>
        {meta && <Pagination page={meta.page} totalPages={totalPages} onChange={setPage} disabled={query.isFetching} label="Notifications page" />}
      </Panel>
    </div>
  );
}


