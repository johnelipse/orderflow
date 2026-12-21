import { NextRequest, NextResponse } from "next/server";
import { backendApi, forwardCookieHeader, pickSetCookieHeaders } from "@/lib/server-api";

export async function POST(request: NextRequest, { params }: { params: Promise<{ tenantId: string; customerId: string }> }) {
  try {
    const { tenantId, customerId } = await params;
    const res = await backendApi.post(`/tenants/${tenantId}/customers/${customerId}/restore`, {}, {
      headers: { ...forwardCookieHeader(request.headers.get("cookie")) },
    });
    const response = NextResponse.json(res.data, { status: res.status });
    for (const cookie of pickSetCookieHeaders(res.headers)) response.headers.append("set-cookie", cookie);
    return response;
  } catch {
    return NextResponse.json({ success: false, error: "Unable to reach the backend service." }, { status: 502 });
  }
}
