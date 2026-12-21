"use client";

import { createContext, useContext, useEffect, useMemo, useState } from "react";
import { useTenants } from "@/hooks/use-auth";
import type { TenantSummary } from "@/services/auth.service";
import type { MemberRole } from "@/types/auth";

type WorkspaceContextValue = {
  tenants: TenantSummary[];
  activeTenant: TenantSummary | null;
  activeTenantId: number | null;
  setActiveTenantId: (id: number) => void;
  isLoading: boolean;
};

const WorkspaceContext = createContext<WorkspaceContextValue | null>(null);

const STORAGE_KEY = "orderflow_active_tenant_id";

const rolePriority: Record<MemberRole, number> = {
  owner: 4,
  admin: 3,
  manager: 2,
  staff: 1,
};

function pickDefaultTenant(tenants: TenantSummary[]) {
  if (!tenants.length) return null;
  return [...tenants].sort((a, b) => {
    const ra = a.role ? rolePriority[a.role] : 0;
    const rb = b.role ? rolePriority[b.role] : 0;
    if (rb !== ra) return rb - ra;
    return a.name.localeCompare(b.name);
  })[0];
}

export function WorkspaceProvider({ children }: { children: React.ReactNode }) {
  const tenantsQuery = useTenants(true);
  const tenants = useMemo(
    () => (tenantsQuery.data?.success ? tenantsQuery.data.data : []),
    [tenantsQuery.data]
  );
  const [activeTenantId, setActiveTenantIdState] = useState<number | null>(null);
  const [hydrated, setHydrated] = useState(false);

  useEffect(() => {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    const parsed = raw ? Number(raw) : NaN;
    if (Number.isFinite(parsed) && parsed > 0) {
      setActiveTenantIdState(parsed);
    }
    setHydrated(true);
  }, []);

  useEffect(() => {
    if (!hydrated || tenantsQuery.isLoading) return;
    if (!tenants.length) {
      if (activeTenantId !== null) setActiveTenantIdState(null);
      return;
    }

    const stored = activeTenantId ? tenants.find((t) => t.id === activeTenantId) : null;
    if (stored) return;

    const fallback = pickDefaultTenant(tenants);
    if (fallback) {
      setActiveTenantIdState(fallback.id);
      window.localStorage.setItem(STORAGE_KEY, String(fallback.id));
    }
  }, [hydrated, tenantsQuery.isLoading, tenants, activeTenantId]);

  const setActiveTenantId = (id: number) => {
    setActiveTenantIdState(id);
    window.localStorage.setItem(STORAGE_KEY, String(id));
  };

  const activeTenant = useMemo(() => {
    if (!tenants.length) return null;
    if (activeTenantId) {
      const found = tenants.find((t) => t.id === activeTenantId);
      if (found) return found;
    }
    return pickDefaultTenant(tenants);
  }, [tenants, activeTenantId]);

  const value = useMemo<WorkspaceContextValue>(
    () => ({
      tenants,
      activeTenant,
      activeTenantId: activeTenant?.id ?? null,
      setActiveTenantId,
      isLoading: tenantsQuery.isLoading || !hydrated,
    }),
    [tenants, activeTenant, tenantsQuery.isLoading, hydrated]
  );

  return <WorkspaceContext.Provider value={value}>{children}</WorkspaceContext.Provider>;
}

export function useWorkspace() {
  const ctx = useContext(WorkspaceContext);
  if (!ctx) {
    throw new Error("useWorkspace must be used within WorkspaceProvider");
  }
  return ctx;
}
