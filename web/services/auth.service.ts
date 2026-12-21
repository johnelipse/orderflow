import { api } from "@/lib/axios";
import type { ApiSuccess, AuthUser, LoginPayload, RegisterPayload } from "@/types/auth";

export type TenantSummary = {
  id: number;
  name: string;
  slug: string;
  currency?: string;
  status?: string;
  role?: "owner" | "admin" | "manager" | "staff";
};

export async function login(payload: LoginPayload) {
  const res = await api.post<ApiSuccess<{ user: AuthUser }>>("/auth/login", payload);
  return res.data;
}

export async function register(payload: RegisterPayload) {
  const res = await api.post<ApiSuccess<{ user: AuthUser }>>("/auth/register", payload);
  return res.data;
}

export async function logout() {
  const res = await api.post<ApiSuccess<null>>("/auth/logout");
  return res.data;
}

export async function getMe() {
  const res = await api.get<ApiSuccess<AuthUser>>("/auth/me");
  return res.data;
}

export async function getTenants() {
  const res = await api.get<ApiSuccess<TenantSummary[]>>("/tenants");
  return res.data;
}
