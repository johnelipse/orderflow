"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { getMe, getTenants, login, logout, register } from "@/services/auth.service";
import type { LoginPayload, RegisterPayload } from "@/types/auth";

export const authKeys = {
  me: ["auth", "me"] as const,
  tenants: ["auth", "tenants"] as const,
};

export function useMe() {
  return useQuery({
    queryKey: authKeys.me,
    queryFn: getMe,
    retry: false,
    staleTime: 60 * 1000,
  });
}

export function useTenants(enabled = true) {
  return useQuery({
    queryKey: authKeys.tenants,
    queryFn: getTenants,
    enabled,
    retry: false,
    staleTime: 60 * 1000,
  });
}

export function useLogin() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: LoginPayload) => login(payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: authKeys.me });
      await queryClient.invalidateQueries({ queryKey: authKeys.tenants });
    },
  });
}

export function useRegister() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: RegisterPayload) => register(payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: authKeys.me });
      await queryClient.invalidateQueries({ queryKey: authKeys.tenants });
    },
  });
}

export function useLogout() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => logout(),
    onSuccess: async () => {
      queryClient.setQueryData(authKeys.me, null);
      queryClient.setQueryData(authKeys.tenants, null);
      await queryClient.invalidateQueries({ queryKey: authKeys.me });
      await queryClient.invalidateQueries({ queryKey: authKeys.tenants });
    },
  });
}
