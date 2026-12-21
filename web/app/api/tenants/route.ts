import { NextRequest, NextResponse } from "next/server";
import { backendApi, forwardCookieHeader, pickSetCookieHeaders } from "@/lib/server-api";

export async function GET(request: NextRequest) {
  try {
    const res = await backendApi.get("/tenants", {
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

export async function POST(request: NextRequest) {
  try {
    const body = await request.json();
    const res = await backendApi.post("/tenants", body, {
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
