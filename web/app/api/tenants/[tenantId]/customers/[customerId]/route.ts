import { NextRequest, NextResponse } from "next/server";
import { backendApi, forwardCookieHeader, pickSetCookieHeaders } from "@/lib/server-api";

type Params = { params: Promise<{ tenantId: string; customerId: string }> };

export async function GET(request: NextRequest, { params }: Params) {
  try {
    const { tenantId, customerId } = await params;
    const res = await backendApi.get(`/tenants/${tenantId}/customers/${customerId}`, {
      headers: { ...forwardCookieHeader(request.headers.get("cookie")) },
    });
    const response = NextResponse.json(res.data, { status: res.status });
    for (const cookie of pickSetCookieHeaders(res.headers)) response.headers.append("set-cookie", cookie);
    return response;
  } catch {
    return NextResponse.json({ success: false, error: "Unable to reach the backend service." }, { status: 502 });
  }
}

export async function PATCH(request: NextRequest, { params }: Params) {
  try {
    const { tenantId, customerId } = await params;
    const body = await request.json();
    const res = await backendApi.patch(`/tenants/${tenantId}/customers/${customerId}`, body, {
      headers: { ...forwardCookieHeader(request.headers.get("cookie")) },
    });
    const response = NextResponse.json(res.data, { status: res.status });
    for (const cookie of pickSetCookieHeaders(res.headers)) response.headers.append("set-cookie", cookie);
    return response;
  } catch {
    return NextResponse.json({ success: false, error: "Unable to reach the backend service." }, { status: 502 });
  }
}

export async function DELETE(request: NextRequest, { params }: Params) {
  try {
    const { tenantId, customerId } = await params;
    const res = await backendApi.delete(`/tenants/${tenantId}/customers/${customerId}`, {
      headers: { ...forwardCookieHeader(request.headers.get("cookie")) },
    });
    const response = NextResponse.json(res.data, { status: res.status });
    for (const cookie of pickSetCookieHeaders(res.headers)) response.headers.append("set-cookie", cookie);
    return response;
  } catch {
    return NextResponse.json({ success: false, error: "Unable to reach the backend service." }, { status: 502 });
  }
}
