export type MemberRole = "owner" | "admin" | "manager" | "staff";

export type User = {
  id: number;
  name: string;
  email: string;
  phone: string;
  image?: string | null;
  is_verified?: boolean;
  created_at?: string;
  updated_at?: string;
};

export type TenantMembership = {
  id: number;
  tenant_id: number;
  user_id: number;
  role: MemberRole;
  status?: string;
  tenant?: {
    id: number;
    name: string;
    slug: string;
    status?: string;
  };
};

export type AuthUser = User & {
  memberships?: TenantMembership[];
};

export type ApiSuccess<T> = {
  success: true;
  message: string;
  data: T;
};

export type ApiError = {
  success: false;
  error?: string;
  message?: string;
};

export type MeResponse = ApiSuccess<AuthUser> | ApiError;

export type LoginPayload = {
  email: string;
  password: string;
};

export type RegisterPayload = {
  name: string;
  email: string;
  password: string;
};
