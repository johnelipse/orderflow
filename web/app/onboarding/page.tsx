"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { Building2, LogOut, Package2 } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useLogout, useMe, useTenants } from "@/hooks/use-auth";
import { useAcceptInvitation, useCreateTenant } from "@/hooks/use-tenants";
import { getErrorMessage } from "@/lib/utils";

export default function OnboardingPage() {
  const router = useRouter();
  const meQuery = useMe();
  const tenantsQuery = useTenants(true);
  const createTenant = useCreateTenant();
  const acceptInvitation = useAcceptInvitation();
  const logout = useLogout();
  const [name, setName] = useState("");
  const [inviteToken, setInviteToken] = useState("");
  const [showJoin, setShowJoin] = useState(false);

  useEffect(() => {
    const token = typeof window !== "undefined" ? new URLSearchParams(window.location.search).get("token") : null;
    if (token) {
      setInviteToken(token);
      setShowJoin(true);
    }
  }, []);

  const user = meQuery.data?.success ? meQuery.data.data : null;

  useEffect(() => {
    if (meQuery.isError) {
      router.replace("/login");
    }
  }, [meQuery.isError, router]);

  useEffect(() => {
    if (tenantsQuery.data?.success && tenantsQuery.data.data.length > 0) {
      router.replace("/dashboard");
    }
  }, [tenantsQuery.data, router]);

  const handleCreate = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const trimmed = name.trim();
    if (trimmed.length < 2) {
      toast.error("Workspace name must be at least 2 characters.");
      return;
    }
    try {
      const res = await createTenant.mutateAsync({ name: trimmed });
      if (res.success) {
        toast.success(res.message || "Workspace created.");
        router.push("/dashboard");
        router.refresh();
      }
    } catch (err) {
      toast.error(getErrorMessage(err, "Unable to create workspace."));
    }
  };

  const handleAcceptInvitation = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const token = inviteToken.trim();
    if (!token) {
      toast.error("Invitation token is required.");
      return;
    }
    try {
      const res = await acceptInvitation.mutateAsync({ token });
      if (res.success) {
        toast.success(res.message || "Invitation accepted.");
        router.push("/dashboard");
        router.refresh();
      }
    } catch (err) {
      toast.error(getErrorMessage(err, "Unable to accept invitation."));
    }
  };

  const handleLogout = async () => {
    try {
      await logout.mutateAsync();
      router.push("/login");
      router.refresh();
    } catch {
      router.push("/login");
    }
  };

  if (meQuery.isLoading || tenantsQuery.isLoading) {
    return (
      <div className="min-h-screen bg-[#f4f6f8] lg:h-screen lg:overflow-hidden">
        <div className="grid min-h-screen lg:h-full lg:grid-cols-2">
          <div className="hidden border-r border-border bg-[#f2f7f6] lg:block" />
          <div className="flex items-center justify-center bg-surface p-8">
            <div className="w-full max-w-md animate-pulse space-y-4">
              <div className="h-10 w-10 rounded-xl bg-[#eef1f3]" />
              <div className="h-7 w-48 rounded bg-[#eef1f3]" />
              <div className="h-4 w-full rounded bg-[#f3f5f7]" />
              <div className="h-11 w-full rounded-lg bg-[#f3f5f7]" />
            </div>
          </div>
        </div>
      </div>
    );
  }

  if (!user) return null;

  return (
    <div className="min-h-screen bg-background lg:h-screen lg:overflow-hidden">
      <div className="grid min-h-screen lg:h-full lg:grid-cols-2">
        {/* Left panel */}
        <div className="relative hidden border-r border-border bg-[#f2f7f6] px-12 py-10 lg:flex lg:flex-col lg:justify-between">
          <div>
            <div className="inline-flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-primary text-white">
                <Package2 className="h-5 w-5" />
              </div>
              <span className="text-lg font-semibold tracking-tight text-foreground">OrderFlow</span>
            </div>

            <div className="mt-16 max-w-md">
              <p className="text-xs font-medium uppercase tracking-[0.18em] text-primary">Workspace setup</p>
              <h1 className="mt-4 text-3xl font-semibold leading-tight tracking-tight text-foreground xl:text-4xl">
                Set up the workspace your team will run on.
              </h1>
              <p className="mt-5 text-sm leading-7 text-muted">
                Create a workspace to start managing products, inventory, orders, and team access. The account that creates it becomes the owner automatically.
              </p>
            </div>
          </div>

          <div className="grid gap-4 border-t border-[#d7e5e1] pt-8 sm:grid-cols-3">
            <div>
              <p className="text-xl font-semibold text-foreground">01</p>
              <p className="mt-1 text-xs leading-6 text-muted">Create your workspace</p>
            </div>
            <div>
              <p className="text-xl font-semibold text-foreground">02</p>
              <p className="mt-1 text-xs leading-6 text-muted">Invite your team</p>
            </div>
            <div>
              <p className="text-xl font-semibold text-foreground">03</p>
              <p className="mt-1 text-xs leading-6 text-muted">Start managing operations</p>
            </div>
          </div>

          <div className="pointer-events-none absolute right-10 top-10 h-28 w-28 rounded-full border border-[#cfe0da]" />
          <div className="pointer-events-none absolute bottom-24 right-16 h-14 w-14 rounded-full bg-[#dfecea]" />
        </div>

        {/* Right panel */}
        <div className="flex h-full items-center justify-center bg-surface px-4 py-8 sm:px-10 lg:px-16">
          <div className="w-full max-w-md">
            <div className="mb-6 flex items-center gap-3 lg:hidden">
              <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-primary text-white">
                <Package2 className="h-5 w-5" />
              </div>
              <span className="text-lg font-semibold tracking-tight text-foreground">OrderFlow</span>
            </div>

            <p className="text-xs font-medium text-primary">Get started</p>
            <h2 className="mt-6 text-2xl font-semibold tracking-tight text-foreground">Create your workspace</h2>
            <p className="mt-2 text-sm leading-6 text-muted">
              You&apos;ll be the owner. You can invite members and assign roles after this.
            </p>

            <div className="mt-5 rounded-xl border border-border bg-[#fafbfc] px-4 py-3">
              <p className="text-xs font-medium text-muted">Signed in as</p>
              <p className="mt-0.5 text-sm font-medium text-foreground">{user.name}</p>
              <p className="text-sm text-muted">{user.email}</p>
            </div>

            <form onSubmit={handleCreate} className="mt-5 space-y-4">
              <div className="space-y-1.5">
                <Label htmlFor="workspaceName">Workspace name</Label>
                <Input
                  id="workspaceName"
                  name="workspaceName"
                  placeholder="e.g. Acme Store"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  maxLength={100}
                  autoFocus
                />
              </div>

              <Button type="submit" className="w-full" disabled={createTenant.isPending}>
                {createTenant.isPending ? "Creating workspace..." : "Create workspace & continue"}
              </Button>
            </form>

            <div className="mt-5">
              {!showJoin ? (
                <button
                  type="button"
                  onClick={() => setShowJoin(true)}
                  className="text-sm font-medium text-primary hover:text-primary-hover"
                >
                  Have an invitation token? Join a workspace
                </button>
              ) : (
                <div className="rounded-xl border border-border bg-[#fafbfc] p-4">
                  <div className="flex items-center justify-between gap-3">
                    <div className="flex items-center gap-2">
                      <Building2 className="h-4 w-4 text-muted" />
                      <p className="text-sm font-medium text-foreground">Join with invitation token</p>
                    </div>
                    <button
                      type="button"
                      onClick={() => setShowJoin(false)}
                      className="text-xs font-medium text-muted hover:text-foreground"
                    >
                      Cancel
                    </button>
                  </div>
                  <form onSubmit={handleAcceptInvitation} className="mt-3 space-y-3">
                    <Input
                      id="inviteToken"
                      name="inviteToken"
                      placeholder="Paste invitation token"
                      value={inviteToken}
                      onChange={(e) => setInviteToken(e.target.value)}
                    />
                    <Button type="submit" variant="secondary" className="w-full" disabled={acceptInvitation.isPending}>
                      {acceptInvitation.isPending ? "Joining workspace..." : "Join workspace"}
                    </Button>
                  </form>
                </div>
              )}
            </div>

            <button
              type="button"
              onClick={handleLogout}
              className="mt-6 inline-flex items-center gap-2 text-sm font-medium text-muted hover:text-foreground"
            >
              <LogOut className="h-4 w-4" />
              Sign out
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
