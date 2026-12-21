import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export function getErrorMessage(error: unknown, fallback = "Something went wrong. Please try again.") {
  if (typeof error === "string") return error;
  if (error && typeof error === "object") {
    const e = error as {
      message?: string;
      error?: string;
      response?: { data?: { error?: string; message?: string } };
    };
    return e.response?.data?.error || e.response?.data?.message || e.error || e.message || fallback;
  }
  return fallback;
}

export function roleLabel(role?: string) {
  switch (role) {
    case "owner":
      return "Owner";
    case "admin":
      return "Admin";
    case "manager":
      return "Manager";
    case "staff":
      return "Staff";
    default:
      return "Member";
  }
}

export function roleHome() {
  // Single dashboard page with role-based content.
  return "/dashboard";
}

export function newIdempotencyKey(prefix = "order") {
  const random =
    typeof crypto !== "undefined" && typeof crypto.randomUUID === "function"
      ? crypto.randomUUID()
      : `${Date.now().toString(36)}-${Math.random().toString(36).slice(2)}`;
  return `${prefix}_${random}`;
}

const WHOLE_UNIT_CURRENCIES = new Set(["UGX", "KES", "JPY", "XOF", "XAF", "RWF", "TZS"]);

export function formatMoney(minor: number, currency = "UGX") {
  const wholeUnits = WHOLE_UNIT_CURRENCIES.has(currency.toUpperCase());
  const value = wholeUnits ? minor : minor / 100;
  try {
    return new Intl.NumberFormat("en-US", {
      style: "currency",
      currency: currency.toUpperCase(),
      maximumFractionDigits: wholeUnits ? 0 : 2,
      minimumFractionDigits: wholeUnits ? 0 : 2,
    }).format(value);
  } catch {
    return `${currency} ${minor.toLocaleString()}`;
  }
}
