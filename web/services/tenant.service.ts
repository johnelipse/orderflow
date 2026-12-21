import { api } from "@/lib/axios";
import type { ApiSuccess } from "@/types/auth";
import type {
  CreateTenantPayload,
  CreateTenantResponse,
  InviteMemberPayload,
  InviteMemberResponse,
  PaginatedResponse,
  TenantInvitation,
  TenantMember,
} from "@/types/tenant";

export type AcceptInvitationPayload = { token: string };
export type AcceptInvitationResponse = {
  tenant_id: number;
  name: string;
  slug: string;
  role: "owner" | "admin" | "manager" | "staff";
  status: string;
};

export async function createTenant(payload: CreateTenantPayload) {
  const res = await api.post<ApiSuccess<CreateTenantResponse>>("/tenants", payload);
  return res.data;
}

export async function getTenantMembers(tenantId: number, params?: { page?: number; limit?: number; status?: string }) {
  const res = await api.get<PaginatedResponse<TenantMember>>(`/tenants/${tenantId}/members`, { params });
  return res.data;
}

export async function getTenantInvitations(tenantId: number, params?: { page?: number; limit?: number; status?: string }) {
  const res = await api.get<PaginatedResponse<TenantInvitation>>(`/tenants/${tenantId}/invitations`, { params });
  return res.data;
}

export async function inviteTenantMember(tenantId: number, payload: InviteMemberPayload) {
  const res = await api.post<ApiSuccess<InviteMemberResponse>>(`/tenants/${tenantId}/invitations`, payload);
  return res.data;
}

export async function revokeTenantInvitation(tenantId: number, invitationId: number) {
  const res = await api.post<ApiSuccess<TenantInvitation>>(`/tenants/${tenantId}/invitations/${invitationId}/revoke`);
  return res.data;
}

export async function acceptInvitation(payload: AcceptInvitationPayload) {
  const res = await api.post<ApiSuccess<AcceptInvitationResponse>>("/invitations/accept", payload);
  return res.data;
}
