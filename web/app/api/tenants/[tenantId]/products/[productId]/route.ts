import { NextRequest, NextResponse } from "next/server";
import { backendApi, forwardCookieHeader, pickSetCookieHeaders } from "@/lib/server-api";

export async function GET(
  request: NextRequest,
  { params }: { params: Promise<{ tenantId: string; productId: string }> }
) {
  try {
    const { tenantId, productId } = await params;
    const res = await backendApi.get(`/tenants/${tenantId}/products/${productId}`, {
      headers: {
        ...forwardCookieHeader(request.headers.get("cookie")),
      },
    });
    const response = NextResponse.json(res.data, { status: res.status });
    const setCookies = pickSetCookieHeaders(res.headers);
    for (const cookie of setCookies) response.headers.append("set-cookie", cookie);
    return response;
  } catch {
    return NextResponse.json({ success: false, error: "Unable to reach the backend service." }, { status: 502 });
  }
}

export async function PATCH(
  request: NextRequest,
  { params }: { params: Promise<{ tenantId: string; productId: string }> }
) {
  try {
    const { tenantId, productId } = await params;
    const body = await request.json();
    const res = await backendApi.patch(`/tenants/${tenantId}/products/${productId}`, body, {
      headers: {
        ...forwardCookieHeader(request.headers.get("cookie")),
      },
    });
    const response = NextResponse.json(res.data, { status: res.status });
    const setCookies = pickSetCookieHeaders(res.headers);
    for (const cookie of setCookies) response.headers.append("set-cookie", cookie);
    return response;
  } catch {
    return NextResponse.json({ success: false, error: "Unable to reach the backend service." }, { status: 502 });
  }
}

export async function DELETE(
  request: NextRequest,
  { params }: { params: Promise<{ tenantId: string; productId: string }> }
) {
  try {
    const { tenantId, productId } = await params;
    const res = await backendApi.delete(`/tenants/${tenantId}/products/${productId}`, {
      headers: {
        ...forwardCookieHeader(request.headers.get("cookie")),
      },
    });
    const response = NextResponse.json(res.data, { status: res.status });
    const setCookies = pickSetCookieHeaders(res.headers);
    for (const cookie of setCookies) response.headers.append("set-cookie", cookie);
    return response;
  } catch {
    return NextResponse.json({ success: false, error: "Unable to reach the backend service." }, { status: 502 });
  }
}
