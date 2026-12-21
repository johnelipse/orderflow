"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { Suspense, useEffect, useState } from "react";
import { Building2, CheckCircle2, Loader2, Package2 } from "lucide-react";
import { useAcceptInvitation } from "@/hooks/use-tenants";
import { getErrorMessage } from "@/lib/utils";

function AcceptInvitationContent() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const token = (searchParams.get("token") || "").trim();
  const invitedEmail = (searchParams.get("email") || "").trim();
  const acceptInvitation = useAcceptInvitation();
  const [status, setStatus] = useState<"loading" | "success" | "error" | "no-token" | "auth-required">(
    token ? "loading" : "no-token"
  );
  const [message, setMessage] = useState<string>("");

  useEffect(() => {
    if (!token) return;
    let cancelled = false;

    (async () => {
      try {
        const res = await acceptInvitation.mutateAsync({ token });
        if (cancelled) return;
        if (res?.success) {
          setStatus("success");
          setMessage(res.message || "Invitation accepted.");
          setTimeout(() => {
            router.replace("/dashboard");
            router.refresh();
          }, 1200);
          return;
        }
        setStatus("error");
        setMessage(res?.message || "Unable to accept invitation.");
      } catch (err) {
        if (cancelled) return;
        const msg = getErrorMessage(err, "Unable to accept invitation.");
        const lower = msg.toLowerCase();
        if (lower.includes("unauthorized") || lower.includes("log in")) {
          const next = `/accept-invitation?token=${encodeURIComponent(token)}${invitedEmail ? `&email=${encodeURIComponent(invitedEmail)}` : ""}`;
          const registerUrl = `/register?next=${encodeURIComponent(next)}${invitedEmail ? `&email=${encodeURIComponent(invitedEmail)}` : ""}`;
          router.replace(registerUrl);
          return;
        }
        // Auto-accept on login/signup may have already accepted it.
        if (lower.includes("already a member") || lower.includes("no longer pending") || lower.includes("already accepted")) {
          setStatus("success");
          setMessage("This invitation has already been accepted. Taking you to your workspace...");
          setTimeout(() => {
            router.replace("/dashboard");
            router.refresh();
          }, 1000);
          return;
        }
        setStatus("error");
        setMessage(msg);
      }
    })();

    return () => {
      cancelled = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [token, invitedEmail]);

  return (
    <div className="min-h-screen bg-[#f4f6f8] px-4 py-10">
      <div className="mx-auto flex min-h-[calc(100vh-5rem)] max-w-lg items-center justify-center">
        <div className="w-full rounded-2xl border border-border bg-surface p-8">
          <div className="flex items-center gap-3">
            <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-primary text-white">
              <Package2 className="h-5 w-5" />
            </div>
            <span className="text-lg font-semibold tracking-tight text-foreground">OrderFlow</span>
          </div>

          <div className="mt-8">
            {status === "loading" && (
              <div className="flex flex-col items-start">
                <div className="flex h-12 w-12 items-center justify-center rounded-xl bg-primary-soft text-primary">
                  <Loader2 className="h-6 w-6 animate-spin" />
                </div>
                <h1 className="mt-5 text-2xl font-semibold tracking-tight text-foreground">Accepting invitation</h1>
                <p className="mt-2 text-sm leading-6 text-muted">Please wait while we add you to the workspace.</p>
              </div>
            )}

            {status === "success" && (
              <div className="flex flex-col items-start">
                <div className="flex h-12 w-12 items-center justify-center rounded-xl bg-[#eaf4f1] text-primary">
                  <CheckCircle2 className="h-6 w-6" />
                </div>
                <h1 className="mt-5 text-2xl font-semibold tracking-tight text-foreground">Invitation accepted</h1>
                <p className="mt-2 text-sm leading-6 text-muted">{message || "You now have access to the workspace. Redirecting you to the dashboard..."}</p>
              </div>
            )}

            {(status === "error" || status === "no-token" || status === "auth-required") && (
              <div className="flex flex-col items-start">
                <div className={`flex h-12 w-12 items-center justify-center rounded-xl ${status === "auth-required" ? "bg-primary-soft text-primary" : "bg-[#fbf3f3] text-[#a14a4a]"}`}>
                  <Building2 className="h-6 w-6" />
                </div>
                <h1 className="mt-5 text-2xl font-semibold tracking-tight text-foreground">
                  {status === "no-token"
                    ? "Invitation token missing"
                    : status === "auth-required"
                      ? "Sign in to accept invitation"
                      : "Could not accept invitation"}
                </h1>
                <p className="mt-2 text-sm leading-6 text-muted">
                  {status === "no-token"
                    ? "This invitation link is missing a token. Please use the full link from your email or paste the token on the onboarding page."
                    : status === "auth-required"
                      ? "Sign in or create an account with the invited email address to join this workspace. If you use the invited email, you may be added automatically after signing in."
                      : message}
                </p>
                <div className="mt-6 flex flex-wrap gap-3">
                  <Link
                    href={token ? `/login?next=${encodeURIComponent(`/accept-invitation?token=${encodeURIComponent(token)}${invitedEmail ? `&email=${encodeURIComponent(invitedEmail)}` : ""}`)}${invitedEmail ? `&email=${encodeURIComponent(invitedEmail)}` : ""}` : "/login"}
                    className="inline-flex h-11 items-center justify-center gap-2 rounded-lg bg-primary px-4 text-sm font-semibold text-white transition-colors duration-150 hover:bg-primary-hover"
                  >
                    Sign in
                  </Link>
                  <Link
                    href={token ? `/register?next=${encodeURIComponent(`/accept-invitation?token=${encodeURIComponent(token)}${invitedEmail ? `&email=${encodeURIComponent(invitedEmail)}` : ""}`)}${invitedEmail ? `&email=${encodeURIComponent(invitedEmail)}` : ""}` : "/register"}
                    className="inline-flex h-11 items-center justify-center gap-2 rounded-lg border border-border bg-white px-4 text-sm font-semibold text-foreground transition-colors duration-150 hover:bg-surface-alt"
                  >
                    Create account
                  </Link>
                </div>
                {status !== "no-token" && (
                  <p className="mt-4 text-xs text-muted">
                    You can also paste the token on the <Link href={token ? `/onboarding?token=${encodeURIComponent(token)}` : "/onboarding"} className="font-medium text-primary hover:text-primary-hover">onboarding page</Link> after signing in.
                  </p>
                )}
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

export default function AcceptInvitationPage() {
  return (
    <Suspense
      fallback={
        <div className="min-h-screen bg-[#f4f6f8] px-4 py-10">
          <div className="mx-auto flex min-h-[calc(100vh-5rem)] max-w-lg items-center justify-center">
            <div className="w-full rounded-2xl border border-border bg-surface p-8">
              <div className="h-10 w-10 animate-pulse rounded-xl bg-[#eef1f3]" />
              <div className="mt-8 h-7 w-48 animate-pulse rounded bg-[#eef1f3]" />
              <div className="mt-3 h-4 w-full animate-pulse rounded bg-[#f3f5f7]" />
            </div>
          </div>
        </div>
      }
    >
      <AcceptInvitationContent />
    </Suspense>
  );
}
