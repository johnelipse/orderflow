export type MemberRole = "owner" | "admin" | "manager" | "staff";
export type MemberStatus = "active" | "pending" | "removed";
export type InvitationStatus = "pending" | "accepted" | "expired" | "revoked";

export type TenantSummary = {
  id: number;
  name: string;
  slug: string;
  status?: string;
  role?: MemberRole;
  currency?: string;
  timezone?: string;
};

export type CreateTenantPayload = {
  name: string;
  currency?: string;
  timezone?: string;
};

export type CreateTenantResponse = {
  tenant_id: number;
  name: string;
  slug: string;
  currency: string;
  timezone: string;
  status: string;
  role: MemberRole;
};

export type TenantMember = {
  id: number;
  tenant_id: number;
  user_id: number;
  name: string;
  email: string;
  role: MemberRole;
  status: MemberStatus;
  joined_at?: string | null;
  created_at: string;
};

export type InviteMemberPayload = {
  email: string;
  role: MemberRole;
};

export type InviteMemberResponse = {
  invitation_id: number;
  tenant_id: number;
  email: string;
  role: MemberRole;
  status: InvitationStatus;
  expires_at: string;
  token?: string;
};

export type TenantInvitation = {
  id: number;
  tenant_id: number;
  email: string;
  role: MemberRole;
  status: InvitationStatus;
  invited_by: string;
  expires_at: string;
  accepted_at?: string | null;
  created_at: string;
};

export type PaginationMeta = {
  page: number;
  limit: number;
  total: number;
};

export type PaginatedResponse<T> = {
  success: true;
  message: string;
  data: T[];
  meta: PaginationMeta;
};
