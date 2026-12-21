import axios from "axios";

const BACKEND_API_URL = process.env.BACKEND_API_URL || "http://localhost:8080/api/v1";

export const backendApi = axios.create({
  baseURL: BACKEND_API_URL,
  headers: {
    "Content-Type": "application/json",
  },
  // We forward cookies manually; do not let axios manage them.
  validateStatus: () => true,
});

export function forwardCookieHeader(cookieHeader: string | null) {
  return cookieHeader ? { Cookie: cookieHeader } : {};
}

export function pickSetCookieHeaders(headers: unknown): string[] {
  if (!headers || typeof headers !== "object") return [];
  const h = headers as Record<string, unknown>;

  // Node/undici style: getSetCookie()
  const maybeGetSetCookie = (h as { getSetCookie?: () => string[] }).getSetCookie;
  if (typeof maybeGetSetCookie === "function") {
    const values = maybeGetSetCookie.call(h);
    if (Array.isArray(values)) return values.filter(Boolean);
  }

  // Axios normalized headers
  const setCookie = h["set-cookie"];
  if (Array.isArray(setCookie)) return setCookie.filter((v): v is string => typeof v === "string");
  if (typeof setCookie === "string") return [setCookie];
  return [];
}
