"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import {
  BarChart3,
  Bell,
  Boxes,
  Building2,
  Check,
  CheckCheck,
  ChevronDown,
  Contact,
  History,
  LayoutDashboard,
  LogOut,
  Package2,
  Plus,
  Search,
  ShoppingBag,
  Users,
} from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { useWorkspace } from "@/components/workspace-provider";
import { useLogout, useMe } from "@/hooks/use-auth";
import { useCreateTenant } from "@/hooks/use-tenants";
import {
  useMarkAllNotificationsRead,
  useMarkNotificationRead,
  useNotificationUnreadCount,
  useNotifications,
} from "@/hooks/use-notifications";
import { getErrorMessage, roleLabel } from "@/lib/utils";

const navItems = [
  { label: "Dashboard", href: "/dashboard", icon: LayoutDashboard },
  { label: "Orders", href: "/dashboard/orders", icon: ShoppingBag },
  { label: "Customers", href: "/dashboard/customers", icon: Contact },
  { label: "Products", href: "/dashboard/products", icon: Package2 },
  { label: "Inventory", href: "/dashboard/inventory", icon: Boxes },
  { label: "Team", href: "/dashboard/team", icon: Users },
  { label: "Analytics", href: "/dashboard/analytics", icon: BarChart3 },
  { label: "Activity", href: "/dashboard/activity", icon: History },
  { label: "Notifications", href: "/dashboard/notifications", icon: Bell },
];

function formatNotificationTime(value: string) {
  const d = new Date(value);
  if (Number.isNaN(d.getTime())) return "";
  return new Intl.DateTimeFormat("en-US", {
    month: "short",
    day: "numeric",
    hour: "numeric",
    minute: "2-digit",
  }).format(d);
}

export function DashboardShell({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const meQuery = useMe();
  const {
    tenants,
    activeTenant,
    activeTenantId,
    setActiveTenantId,
    isLoading: workspaceLoading,
  } = useWorkspace();
  const logout = useLogout();
  const createTenant = useCreateTenant();
  const [mobileNavOpen, setMobileNavOpen] = useState(false);
  const [workspaceMenuOpen, setWorkspaceMenuOpen] = useState(false);
  const [showCreateWorkspace, setShowCreateWorkspace] = useState(false);
  const [newTenantName, setNewTenantName] = useState("");
  const [notificationsOpen, setNotificationsOpen] = useState(false);
  const unreadCountQuery = useNotificationUnreadCount(
    activeTenantId ?? undefined,
    !!activeTenantId,
  );
  const notificationsQuery = useNotifications(
    activeTenantId ?? undefined,
    { page: 1, limit: 8 },
    !!activeTenantId && notificationsOpen,
  );
  const markOneRead = useMarkNotificationRead(activeTenantId ?? 0);
  const markAllRead = useMarkAllNotificationsRead(activeTenantId ?? 0);

  const user = meQuery.data?.success ? meQuery.data.data : null;

  useEffect(() => {
    if (meQuery.isError) router.replace("/login");
  }, [meQuery.isError, router]);

  useEffect(() => {
    if (!workspaceLoading && tenants.length === 0)
      router.replace("/onboarding");
  }, [workspaceLoading, tenants, router]);

  useEffect(() => {
    setWorkspaceMenuOpen(false);
  }, [activeTenantId]);

  useEffect(() => {
    setMobileNavOpen(false);
    setWorkspaceMenuOpen(false);
    setNotificationsOpen(false);
  }, [pathname]);

  const unreadCount = unreadCountQuery.data?.success
    ? unreadCountQuery.data.data.unread_count
    : 0;
  const notificationItems = notificationsQuery.data?.success
    ? notificationsQuery.data.data
    : [];

  const handleMarkAllRead = async () => {
    if (!activeTenantId || unreadCount === 0) return;
    try {
      await markAllRead.mutateAsync();
      toast.success("All notifications marked as read.");
    } catch (err) {
      toast.error(
        getErrorMessage(err, "Unable to mark notifications as read."),
      );
    }
  };

  const handleMarkNotificationRead = async (id: number) => {
    if (!activeTenantId) return;
    try {
      await markOneRead.mutateAsync(id);
    } catch (err) {
      toast.error(getErrorMessage(err, "Unable to update notification."));
    }
  };

  const handleLogout = async () => {
    try {
      await logout.mutateAsync();
      toast.success("Signed out.");
      router.push("/login");
      router.refresh();
    } catch (err) {
      toast.error(getErrorMessage(err, "Unable to sign out."));
    }
  };

  const handleCreateWorkspace = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const name = newTenantName.trim();
    if (name.length < 2) {
      toast.error("Workspace name must be at least 2 characters.");
      return;
    }
    try {
      const res = await createTenant.mutateAsync({ name });
      if (res.success) {
        toast.success(res.message || "Workspace created.");
        setNewTenantName("");
        setShowCreateWorkspace(false);
        if (res.data?.tenant_id) setActiveTenantId(res.data.tenant_id);
      }
    } catch (err) {
      toast.error(getErrorMessage(err, "Unable to create workspace."));
    }
  };

  if (meQuery.isLoading || workspaceLoading) {
    return (
      <div className="app-gradient-bg min-h-screen p-6">
        <div className="mx-auto max-w-[1600px] animate-pulse">
          <div className="grid gap-6 lg:grid-cols-[280px_1fr]">
            <div className="hidden h-[calc(100vh-3rem)] rounded-2xl border border-[#1b6f73]/20 bg-[linear-gradient(180deg,#0b4f53_0%,#083e42_100%)] lg:block" />
            <div className="space-y-6">
              <div className="h-20 rounded-xl border border-border bg-white/80" />
              <div className="h-80 rounded-xl border border-border bg-white/80" />
            </div>
          </div>
        </div>
      </div>
    );
  }

  if (!user || !activeTenant) return null;

  const initials = user.name
    .split(" ")
    .filter(Boolean)
    .slice(0, 2)
    .map((p) => p[0]?.toUpperCase())
    .join("");
  const today = new Intl.DateTimeFormat("en-US", {
    weekday: "long",
    month: "long",
    day: "numeric",
    year: "numeric",
  }).format(new Date());

  return (
    <div className="app-gradient-bg min-h-screen lg:h-screen lg:overflow-hidden">
      <div className="mx-auto flex max-w-[1680px] gap-0 lg:h-full">
        <aside className="hidden w-[280px] shrink-0 border-r border-[#d6e8e8] text-black lg:sticky lg:top-0 lg:flex lg:h-screen lg:flex-col">
          <div className="border-b border-white/15">
            <div className="relative">
              <button
                type="button"
                onClick={() => setWorkspaceMenuOpen((v) => !v)}
                className="flex w-full items-center gap-3 rounded-none border border-white/15 text-black bg-white/10 px-3 py-2.5 text-left backdrop-blur-sm transition-colors hover:bg-white/14"
                aria-haspopup="listbox"
                aria-expanded={workspaceMenuOpen}
                aria-label="Select workspace"
              >
                <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-white/15 text-black ring-1 ring-white/10">
                  <span className="text-xs font-semibold">
                    {activeTenant.name.charAt(0).toUpperCase()}
                  </span>
                </div>
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-semibold text-black">
                    {activeTenant.name}
                  </p>
                  <p className="truncate text-[11px] text-black/72">
                    {activeTenant.role
                      ? `${roleLabel(activeTenant.role)} access`
                      : "Workspace"}
                  </p>
                </div>
                <ChevronDown
                  className={`h-4 w-4 shrink-0 text-black/75 transition-transform ${workspaceMenuOpen ? "rotate-180" : ""}`}
                />
              </button>

              {workspaceMenuOpen && (
                <>
                  <button
                    type="button"
                    className="fixed inset-0 z-20 cursor-default"
                    aria-label="Close workspace menu"
                    onClick={() => setWorkspaceMenuOpen(false)}
                  />
                  <div className="absolute left-0 right-0 top-[calc(100%+8px)] z-30 rounded-xl border border-border bg-white p-1.5 shadow-[0_12px_30px_rgba(16,37,38,0.10)]">
                    <div className="max-h-56 overflow-y-auto">
                      {tenants.map((t) => {
                        const selected = t.id === activeTenantId;
                        return (
                          <button
                            key={t.id}
                            type="button"
                            onClick={() => {
                              setActiveTenantId(t.id);
                              setWorkspaceMenuOpen(false);
                            }}
                            className={`flex w-full items-center gap-3 rounded-lg px-2.5 py-2 text-left transition-colors ${selected ? "bg-primary-soft" : "hover:bg-[#f4f9f9]"}`}
                          >
                            <div
                              className={`flex h-8 w-8 shrink-0 items-center justify-center rounded-lg ${selected ? "bg-white text-primary border border-[#cde3e3]" : "bg-[#f2f6f6] text-muted"}`}
                            >
                              <span className="text-[10px] font-semibold">
                                {t.name.charAt(0).toUpperCase()}
                              </span>
                            </div>
                            <div className="min-w-0 flex-1">
                              <p
                                className={`truncate text-xs ${selected ? "font-semibold text-foreground" : "font-medium text-foreground"}`}
                              >
                                {t.name}
                              </p>
                              <p className="truncate text-[11px] text-muted">
                                {roleLabel(t.role)}
                              </p>
                            </div>
                            {selected && (
                              <Check className="h-4 w-4 shrink-0 text-primary" />
                            )}
                          </button>
                        );
                      })}
                    </div>
                    <div className="mt-1.5 border-t border-border pt-1.5">
                      <button
                        type="button"
                        onClick={() => {
                          setWorkspaceMenuOpen(false);
                          setShowCreateWorkspace(true);
                        }}
                        className="flex w-full items-center gap-2 rounded-lg px-2.5 py-2 text-sm font-medium text-foreground hover:bg-[#f4f9f9]"
                      >
                        <span className="flex h-7 w-7 items-center justify-center rounded-md border border-dashed border-border text-muted">
                          <Plus className="h-3.5 w-3.5" />
                        </span>
                        Create workspace
                      </button>
                    </div>
                  </div>
                </>
              )}
            </div>
          </div>

          <div className="px-4 py-5 border-b border-gray-500">
            <p className="px-3 text-[11px] font-semibold uppercase tracking-[0.16em] text-slate-400">
              Main menu
            </p>
            <nav className="mt-3 space-y-1.5">
              {navItems.map((item) => {
                const Icon = item.icon;
                const active =
                  item.href === "/dashboard"
                    ? pathname === "/dashboard"
                    : pathname.startsWith(item.href);
                return (
                  <Link
                    key={item.label}
                    href={item.href}
                    className={`flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-[13px] transition-colors ${
                      active
                        ? "bg-white/14 font-semibold text-gray-600 ring-1 ring-gray-600/10"
                        : "text-gray-600/78 hover:bg-text-gray-600/8 hover:text-gray-600"
                    }`}
                  >
                    <Icon className="h-[18px] w-[18px]" />
                    <span>{item.label}</span>
                    {active && (
                      <span className="ml-auto h-1.5 w-1.5 rounded-full bg-[#28cfc1]" />
                    )}
                  </Link>
                );
              })}
            </nav>
          </div>

          <div className="rounded-none bg-white/8 p-0 backdrop-blur-sm gap-4 mt-18 pl-8 ml-36 flex text-right">
            <button
              type="button"
              onClick={handleLogout}
              className="inline-flex w-full text-right items-center text-xs font-medium text-red-600 border-none"
            >
              <LogOut className="h-4 w-4" />
              Sign out
            </button>
          </div>
        </aside>

        <div className="min-w-0 flex-1 lg:overflow-y-auto">
          <header className="sticky top-0 z-10 border-b border-border/80 bg-white/85 backdrop-blur-md">
            <div className="flex h-[76px] items-center justify-between gap-4 px-4 sm:px-6 lg:px-8">
              <div className="flex items-center gap-3">
                <button
                  type="button"
                  className="inline-flex h-10 w-10 items-center justify-center rounded-lg border border-border bg-white text-foreground lg:hidden"
                  onClick={() => setMobileNavOpen((v) => !v)}
                  aria-label="Toggle menu"
                >
                  <LayoutDashboard className="h-5 w-5" />
                </button>
                <div>
                  <p className="text-xs text-muted">{today}</p>
                  <p className="text-sm font-semibold text-foreground">
                    {activeTenant.name}
                  </p>
                </div>
              </div>
              <div className="flex items-center gap-2 sm:gap-3">
                <div className="hidden h-10 items-center gap-2 rounded-lg border border-border bg-surface-alt/80 px-3 md:flex">
                  <Search className="h-4 w-4 text-muted" />
                  <span className="text-sm text-muted">
                    Search workspace...
                  </span>
                </div>
                <div className="relative">
                  <button
                    type="button"
                    className="relative inline-flex h-10 w-10 items-center justify-center rounded-lg border border-border bg-white text-muted transition-colors hover:text-foreground"
                    aria-label="Notifications"
                    onClick={() => {
                      setNotificationsOpen((v) => !v);
                      setWorkspaceMenuOpen(false);
                    }}
                  >
                    <Bell className="h-4 w-4" />
                    {unreadCount > 0 && (
                      <span className="absolute -right-1 -top-1 inline-flex min-w-[18px] items-center justify-center rounded-full bg-[#0e8388] px-1 py-0.5 text-[10px] font-bold leading-none text-white">
                        {unreadCount > 99 ? "99+" : unreadCount}
                      </span>
                    )}
                  </button>
                  {notificationsOpen && (
                    <div className="absolute right-0 top-full z-30 mt-2 w-[360px] max-w-[calc(100vw-2rem)] overflow-hidden rounded-xl border border-border bg-white shadow-[0_18px_40px_-28px_rgba(16,37,38,0.45)]">
                      <div className="flex items-center justify-between gap-3 border-b border-border bg-[linear-gradient(180deg,rgba(240,250,250,0.95)_0%,rgba(255,255,255,1)_100%)] px-4 py-3">
                        <div>
                          <p className="text-sm font-semibold text-foreground">
                            Notifications
                          </p>
                          <p className="text-xs text-muted">
                            {unreadCount} unread
                          </p>
                        </div>
                        <button
                          type="button"
                          onClick={handleMarkAllRead}
                          disabled={markAllRead.isPending || unreadCount === 0}
                          className="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs font-medium text-primary hover:bg-primary-soft disabled:opacity-50"
                        >
                          <CheckCheck className="h-3.5 w-3.5" /> Mark all
                        </button>
                      </div>
                      <div className="max-h-[360px] overflow-y-auto">
                        {notificationsQuery.isLoading ? (
                          <div className="space-y-3 p-4">
                            {Array.from({ length: 3 }).map((_, i) => (
                              <div key={i} className="space-y-2">
                                <div className="h-3 w-2/3 animate-pulse rounded bg-surface-alt" />
                                <div className="h-3 w-full animate-pulse rounded bg-surface-alt" />
                              </div>
                            ))}
                          </div>
                        ) : notificationItems.length === 0 ? (
                          <div className="px-4 py-10 text-center">
                            <div className="mx-auto flex h-10 w-10 items-center justify-center rounded-xl bg-primary-soft text-primary">
                              <Bell className="h-5 w-5" />
                            </div>
                            <p className="mt-3 text-sm font-medium text-foreground">
                              No notifications
                            </p>
                            <p className="mt-1 text-xs text-muted">
                              You&apos;re all caught up.
                            </p>
                          </div>
                        ) : (
                          <div className="divide-y divide-border">
                            {notificationItems.map((n) => (
                              <div
                                key={n.id}
                                className={`px-4 py-3 ${n.read_at ? "" : "bg-primary-soft/20"}`}
                              >
                                <div className="flex items-start gap-3">
                                  <div
                                    className={`mt-1 h-2 w-2 shrink-0 rounded-full ${n.read_at ? "bg-transparent" : "bg-[#0e8388]"}`}
                                  />
                                  <div className="min-w-0 flex-1">
                                    <p
                                      className={`text-sm ${n.read_at ? "font-medium text-foreground" : "font-semibold text-foreground"}`}
                                    >
                                      {n.title}
                                    </p>
                                    <p className="mt-0.5 line-clamp-2 text-xs text-muted">
                                      {n.body}
                                    </p>
                                    <div className="mt-1.5 flex items-center justify-between gap-2">
                                      <span className="text-[11px] text-muted">
                                        {formatNotificationTime(n.created_at)}
                                      </span>
                                      {!n.read_at && (
                                        <button
                                          type="button"
                                          onClick={() =>
                                            handleMarkNotificationRead(n.id)
                                          }
                                          className="text-[11px] font-medium text-primary hover:underline"
                                        >
                                          Mark read
                                        </button>
                                      )}
                                    </div>
                                  </div>
                                </div>
                              </div>
                            ))}
                          </div>
                        )}
                      </div>
                      <div className="border-t border-border bg-surface-alt/40 px-4 py-2.5">
                        <Link
                          href="/dashboard/notifications"
                          className="text-xs font-semibold text-primary hover:underline"
                        >
                          View all notifications
                        </Link>
                      </div>
                    </div>
                  )}
                </div>
                <div className="hidden items-center gap-2 rounded-lg border border-border bg-white px-2 py-1.5 sm:flex">
                  <div className="flex h-7 w-7 items-center justify-center rounded-full bg-primary-soft text-[11px] font-semibold text-primary">
                    {initials || "U"}
                  </div>
                  <span className="max-w-[140px] truncate text-sm font-medium text-foreground">
                    {user.name}
                  </span>
                  <ChevronDown className="h-4 w-4 text-muted" />
                </div>
              </div>
            </div>
            {mobileNavOpen && (
              <div className="border-t border-border bg-surface px-4 py-3 lg:hidden">
                <div className="grid grid-cols-2 gap-2">
                  {navItems.map((item) => {
                    const Icon = item.icon;
                    const active =
                      item.href === "/dashboard"
                        ? pathname === "/dashboard"
                        : pathname.startsWith(item.href);
                    return (
                      <Link
                        key={item.label}
                        href={item.href}
                        onClick={() => setMobileNavOpen(false)}
                        className={`flex items-center gap-2 rounded-lg px-3 py-2 text-sm ${active ? "bg-primary-soft text-primary font-medium" : "text-muted"}`}
                      >
                        <Icon className="h-4 w-4" />
                        {item.label}
                      </Link>
                    );
                  })}
                </div>
                <button
                  type="button"
                  onClick={handleLogout}
                  className="mt-3 inline-flex w-full items-center justify-center gap-2 rounded-lg border border-border bg-white px-3 py-2 text-sm font-medium text-foreground"
                >
                  <LogOut className="h-4 w-4" /> Sign out
                </button>
              </div>
            )}
          </header>

          <main className="px-4 py-6 sm:px-6 lg:px-8">{children}</main>
        </div>
      </div>

      <Dialog open={showCreateWorkspace} onOpenChange={setShowCreateWorkspace}>
        <DialogContent className="max-w-md">
          <DialogHeader>
            <div className="flex items-start gap-3">
              <div className="mt-0.5 flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-primary-soft text-primary">
                <Building2 className="h-5 w-5" />
              </div>
              <div>
                <DialogTitle>Create a new workspace</DialogTitle>
                <DialogDescription>
                  You&apos;ll become the owner of the new workspace
                  automatically.
                </DialogDescription>
              </div>
            </div>
          </DialogHeader>
          <form onSubmit={handleCreateWorkspace} className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="newTenantName">Workspace name</Label>
              <Input
                id="newTenantName"
                name="newTenantName"
                placeholder="e.g. Acme Store"
                value={newTenantName}
                onChange={(e) => setNewTenantName(e.target.value)}
                maxLength={100}
                autoFocus
              />
            </div>
            <DialogFooter>
              <Button
                type="button"
                variant="secondary"
                onClick={() => setShowCreateWorkspace(false)}
              >
                Cancel
              </Button>
              <Button type="submit" disabled={createTenant.isPending}>
                {createTenant.isPending ? "Creating..." : "Create workspace"}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </div>
  );
}
