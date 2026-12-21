import { NextRequest, NextResponse } from "next/server";
import { backendApi, forwardCookieHeader, pickSetCookieHeaders } from "@/lib/server-api";

export async function PATCH(
  request: NextRequest,
  { params }: { params: Promise<{ tenantId: string; categoryId: string }> }
) {
  try {
    const { tenantId, categoryId } = await params;
    const body = await request.json();
    const res = await backendApi.patch(`/tenants/${tenantId}/categories/${categoryId}`, body, {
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
