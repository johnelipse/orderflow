import { NextRequest, NextResponse } from "next/server";
import { backendApi, forwardCookieHeader, pickSetCookieHeaders } from "@/lib/server-api";

export async function GET(
  request: NextRequest,
  { params }: { params: Promise<{ tenantId: string }> }
) {
  try {
    const { tenantId } = await params;
    const search = request.nextUrl.search;
    const res = await backendApi.get(`/tenants/${tenantId}/invitations${search}`, {
      headers: {
        ...forwardCookieHeader(request.headers.get("cookie")),
      },
    });

    const response = NextResponse.json(res.data, { status: res.status });
    const setCookies = pickSetCookieHeaders(res.headers);
    for (const cookie of setCookies) {
      response.headers.append("set-cookie", cookie);
    }
    return response;
  } catch {
    return NextResponse.json(
      { success: false, error: "Unable to reach the backend service." },
      { status: 502 }
    );
  }
}

export async function POST(
  request: NextRequest,
  { params }: { params: Promise<{ tenantId: string }> }
) {
  try {
    const { tenantId } = await params;
    const body = await request.json();
    const res = await backendApi.post(`/tenants/${tenantId}/invitations`, body, {
      headers: {
        ...forwardCookieHeader(request.headers.get("cookie")),
      },
    });

    const response = NextResponse.json(res.data, { status: res.status });
    const setCookies = pickSetCookieHeaders(res.headers);
    for (const cookie of setCookies) {
      response.headers.append("set-cookie", cookie);
    }
    return response;
  } catch {
    return NextResponse.json(
      { success: false, error: "Unable to reach the backend service." },
      { status: 502 }
    );
  }
}
