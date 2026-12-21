import { NextRequest, NextResponse } from "next/server";
import { backendApi, forwardCookieHeader, pickSetCookieHeaders } from "@/lib/server-api";

const REPORTS = new Set(["sales", "orders", "products"]);

export async function GET(request: NextRequest, { params }: { params: Promise<{ tenantId: string; report: string }> }) {
  try {
    const { tenantId, report } = await params;
    if (!REPORTS.has(report)) {
      return NextResponse.json({ success: false, error: "Unknown report type." }, { status: 404 });
    }
    const search = request.nextUrl.search;
    const res = await backendApi.get(`/tenants/${tenantId}/analytics/export/${report}${search}`, {
      headers: { ...forwardCookieHeader(request.headers.get("cookie")) },
      responseType: "arraybuffer",
    });
    const headers = new Headers();
    const contentType = res.headers["content-type"];
    const contentDisposition = res.headers["content-disposition"];
    if (typeof contentType === "string") headers.set("content-type", contentType);
    if (typeof contentDisposition === "string") headers.set("content-disposition", contentDisposition);
    headers.set("cache-control", "no-store");
    const response = new NextResponse(Buffer.from(res.data), { status: res.status, headers });
    for (const cookie of pickSetCookieHeaders(res.headers)) response.headers.append("set-cookie", cookie);
    return response;
  } catch {
    return NextResponse.json({ success: false, error: "Unable to reach the backend service." }, { status: 502 });
  }
}
