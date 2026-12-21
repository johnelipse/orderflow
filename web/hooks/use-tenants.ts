"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { authKeys } from "@/hooks/use-auth";
import { acceptInvitation, createTenant, getTenantInvitations, getTenantMembers, inviteTenantMember, revokeTenantInvitation } from "@/services/tenant.service";
import type { AcceptInvitationPayload } from "@/services/tenant.service";
import type { CreateTenantPayload, InviteMemberPayload } from "@/types/tenant";

export const tenantKeys = {
  members: (tenantId: number, params?: Record<string, unknown>) => ["tenants", tenantId, "members", params ?? {}] as const,
  invitations: (tenantId: number, params?: Record<string, unknown>) => ["tenants", tenantId, "invitations", params ?? {}] as const,
};

export function useCreateTenant() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: CreateTenantPayload) => createTenant(payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: authKeys.tenants });
      await queryClient.invalidateQueries({ queryKey: authKeys.me });
    },
  });
}

export function useTenantMembers(
  tenantId?: number,
  params?: { page?: number; limit?: number; status?: string },
  enabled = true
) {
  return useQuery({
    queryKey: tenantId ? tenantKeys.members(tenantId, params) : ["tenants", "members", "none"],
    queryFn: () => getTenantMembers(tenantId as number, params),
    enabled: enabled && typeof tenantId === "number" && tenantId > 0,
    retry: false,
    staleTime: 30 * 1000,
  });
}

export function useTenantInvitations(
  tenantId?: number,
  params?: { page?: number; limit?: number; status?: string },
  enabled = true
) {
  return useQuery({
    queryKey: tenantId ? tenantKeys.invitations(tenantId, params) : ["tenants", "invitations", "none"],
    queryFn: () => getTenantInvitations(tenantId as number, params),
    enabled: enabled && typeof tenantId === "number" && tenantId > 0,
    retry: false,
    staleTime: 30 * 1000,
  });
}

export function useInviteTenantMember(tenantId: number) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: InviteMemberPayload) => inviteTenantMember(tenantId, payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["tenants", tenantId, "members"] });
      await queryClient.invalidateQueries({ queryKey: ["tenants", tenantId, "invitations"] });
    },
  });
}

export function useRevokeTenantInvitation(tenantId: number) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (invitationId: number) => revokeTenantInvitation(tenantId, invitationId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["tenants", tenantId, "invitations"] });
    },
  });
}

export function useAcceptInvitation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: AcceptInvitationPayload) => acceptInvitation(payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: authKeys.tenants });
      await queryClient.invalidateQueries({ queryKey: authKeys.me });
    },
  });
}
