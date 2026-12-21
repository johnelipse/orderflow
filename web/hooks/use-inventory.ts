"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { adjustStock, getInventory, getLowStock, getStockMovements } from "@/services/inventory.service";
import type { AdjustStockPayload, InventoryListParams, MovementListParams } from "@/types/inventory";

export const inventoryKeys = {
  list: (tenantId: number, params?: Record<string, unknown>) => ["tenants", tenantId, "inventory", params ?? {}] as const,
  lowStock: (tenantId: number, params?: Record<string, unknown>) => ["tenants", tenantId, "inventory", "low-stock", params ?? {}] as const,
  movements: (tenantId: number, params?: Record<string, unknown>) => ["tenants", tenantId, "inventory", "movements", params ?? {}] as const,
};

export function useInventory(tenantId?: number, params?: InventoryListParams, enabled = true) {
  return useQuery({
    queryKey: tenantId ? inventoryKeys.list(tenantId, params as Record<string, unknown>) : ["tenants", "inventory", "none"],
    queryFn: () => getInventory(tenantId as number, params),
    enabled: enabled && typeof tenantId === "number" && tenantId > 0,
    retry: false,
    staleTime: 20 * 1000,
  });
}

export function useLowStock(tenantId?: number, params?: InventoryListParams, enabled = true) {
  return useQuery({
    queryKey: tenantId ? inventoryKeys.lowStock(tenantId, params as Record<string, unknown>) : ["tenants", "inventory", "low-stock", "none"],
    queryFn: () => getLowStock(tenantId as number, params),
    enabled: enabled && typeof tenantId === "number" && tenantId > 0,
    retry: false,
    staleTime: 20 * 1000,
  });
}

export function useStockMovements(tenantId?: number, params?: MovementListParams, enabled = true) {
  return useQuery({
    queryKey: tenantId ? inventoryKeys.movements(tenantId, params as Record<string, unknown>) : ["tenants", "inventory", "movements", "none"],
    queryFn: () => getStockMovements(tenantId as number, params),
    enabled: enabled && typeof tenantId === "number" && tenantId > 0,
    retry: false,
    staleTime: 20 * 1000,
  });
}

export function useAdjustStock(tenantId: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: AdjustStockPayload) => adjustStock(tenantId, payload),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["tenants", tenantId, "inventory"] });
      await qc.invalidateQueries({ queryKey: ["tenants", tenantId, "products"] });
    },
  });
}
