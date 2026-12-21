import { NextRequest, NextResponse } from "next/server";
import { backendApi, forwardCookieHeader, pickSetCookieHeaders } from "@/lib/server-api";

export async function PATCH(request: NextRequest, { params }: { params: Promise<{ tenantId: string; orderId: string }> }) {
  try {
    const { tenantId, orderId } = await params;
    const body = await request.json();
    const res = await backendApi.patch(`/tenants/${tenantId}/orders/${orderId}/status`, body, {
      headers: { ...forwardCookieHeader(request.headers.get("cookie")) },
    });
    const response = NextResponse.json(res.data, { status: res.status });
    for (const cookie of pickSetCookieHeaders(res.headers)) response.headers.append("set-cookie", cookie);
    return response;
  } catch {
    return NextResponse.json({ success: false, error: "Unable to reach the backend service." }, { status: 502 });
  }
}
