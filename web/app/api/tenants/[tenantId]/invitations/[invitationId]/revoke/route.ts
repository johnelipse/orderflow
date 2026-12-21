import { NextRequest, NextResponse } from "next/server";
import { backendApi, forwardCookieHeader, pickSetCookieHeaders } from "@/lib/server-api";

export async function POST(
  request: NextRequest,
  { params }: { params: Promise<{ tenantId: string; invitationId: string }> }
) {
  try {
    const { tenantId, invitationId } = await params;
    const res = await backendApi.post(`/tenants/${tenantId}/invitations/${invitationId}/revoke`, {}, {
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
