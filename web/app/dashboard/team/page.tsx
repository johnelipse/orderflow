"use client";

import { useEffect, useMemo, useState } from "react";
import { Mail, ShieldCheck, UserPlus, Users } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Field, Select } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { PageHeading } from "@/components/ui/page-heading";
import { Panel, PanelHeader } from "@/components/ui/panel";
import { Pagination } from "@/components/ui/pagination";
import { StatCard } from "@/components/ui/stat-card";
import { StatusPill, statusTone } from "@/components/ui/status-pill";
import { useWorkspace } from "@/components/workspace-provider";
import { useInviteTenantMember, useRevokeTenantInvitation, useTenantInvitations, useTenantMembers } from "@/hooks/use-tenants";
import { getErrorMessage, roleLabel } from "@/lib/utils";
import type { MemberRole } from "@/types/auth";

function canManageWorkspace(role?: MemberRole) {
  return role === "owner" || role === "admin";
}

function assignableRoles(role?: MemberRole): MemberRole[] {
  if (role === "owner") return ["owner", "admin", "manager", "staff"];
  if (role === "admin") return ["manager", "staff"];
  return [];
}

export default function TeamPage() {
  const { activeTenant, activeTenantId } = useWorkspace();
  const [tab, setTab] = useState<"members" | "invitations">("members");
  const [membersPage, setMembersPage] = useState(1);
  const [invitationsPage, setInvitationsPage] = useState(1);
  const [inviteEmail, setInviteEmail] = useState("");
  const [inviteRole, setInviteRole] = useState<MemberRole>("staff");
  const [lastInviteToken, setLastInviteToken] = useState<string | null>(null);
  const [revokingId, setRevokingId] = useState<number | null>(null);
  const [inviteOpen, setInviteOpen] = useState(false);
  const limit = 10;

  const role = activeTenant?.role as MemberRole | undefined;
  const canManage = canManageWorkspace(role);
  const roleOptions = useMemo(() => assignableRoles(role), [role]);

  useEffect(() => { setMembersPage(1); setInvitationsPage(1); }, [activeTenantId]);
  useEffect(() => {
    if (roleOptions.length > 0 && !roleOptions.includes(inviteRole)) {
      setInviteRole(roleOptions[roleOptions.length - 1]);
    }
  }, [roleOptions, inviteRole]);
  useEffect(() => { setLastInviteToken(null); setInviteEmail(""); }, [activeTenantId]);

  const membersQuery = useTenantMembers(activeTenant?.id, { page: membersPage, limit, status: "all" }, Boolean(activeTenant?.id));
  const invitationsQuery = useTenantInvitations(activeTenant?.id, { page: invitationsPage, limit, status: "all" }, Boolean(activeTenant?.id) && canManage);
  const inviteMember = useInviteTenantMember(activeTenant?.id ?? 0);
  const revokeInvitation = useRevokeTenantInvitation(activeTenant?.id ?? 0);

  const activeQuery = tab === "members" ? membersQuery : invitationsQuery;
  const page = tab === "members" ? membersPage : invitationsPage;
  const setPage = tab === "members" ? setMembersPage : setInvitationsPage;
  const total = activeQuery.data?.success ? activeQuery.data.meta.total : 0;
  const totalPages = Math.max(1, Math.ceil(total / limit));

  const handleRevoke = async (invitationId: number) => {
    try {
      setRevokingId(invitationId);
      const res = await revokeInvitation.mutateAsync(invitationId);
      if (res?.success) toast.success(res.message || "Invitation revoked.");
    } catch (err) {
      toast.error(getErrorMessage(err, "Unable to revoke invitation."));
    } finally {
      setRevokingId(null);
    }
  };

  const handleInvite = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (!activeTenant?.id) return;
    const email = inviteEmail.trim();
    if (!email) { toast.error("Email is required."); return; }
    try {
      const res = await inviteMember.mutateAsync({ email, role: inviteRole });
      if (res.success) {
        toast.success(res.message || "Invitation created.");
        setInviteEmail("");
        setLastInviteToken(res.data.token ?? null);
        setTab("invitations");
        setPage(1);
        setInviteOpen(false);
      }
    } catch (err) {
      toast.error(getErrorMessage(err, "Unable to invite member."));
    }
  };

  if (!activeTenant) return null;

  const members = membersQuery.data?.success ? membersQuery.data.data : [];
  const invitations = invitationsQuery.data?.success ? invitationsQuery.data.data : [];
  const memberTotal = membersQuery.data?.success ? membersQuery.data.meta.total : null;
  const invitationTotal = invitationsQuery.data?.success ? invitationsQuery.data.meta.total : null;

  return (
    <div className="space-y-6">
      <PageHeading
        eyebrow="Workspace team"
        title="Members & invitations"
        description={<>Manage who has access to <span className="font-medium text-foreground">{activeTenant.name}</span> and track invitation status.</>}
        action={canManage ? (
          <Button type="button" onClick={() => setInviteOpen(true)}>
            <UserPlus className="h-4 w-4" /> Invite member
          </Button>
        ) : undefined}
      />

      <div className="grid gap-4 md:grid-cols-3">
        <StatCard label="Members" value={memberTotal ?? "—"} note="People in this workspace" icon={Users} tone="green" />
        <StatCard label="Invitations" value={invitationTotal ?? "—"} note="Invites for this workspace" icon={Mail} tone="blue" />
        <StatCard label="Your role" value={roleLabel(activeTenant.role)} note={canManage ? "You can manage members" : "View access only"} icon={ShieldCheck} tone="slate" />
      </div>

      {canManage && (
        <>
          <Dialog open={inviteOpen} onOpenChange={setInviteOpen}>
            <DialogContent className="max-w-md">
              <DialogHeader>
                <DialogTitle>Invite a member</DialogTitle>
                <DialogDescription>Send an invitation email and assign a workspace role.</DialogDescription>
              </DialogHeader>
              <form onSubmit={handleInvite} className="space-y-4">
                <Field label="Email address" htmlFor="inviteEmail">
                  <Input id="inviteEmail" type="email" placeholder="person@example.com" value={inviteEmail} onChange={(e) => setInviteEmail(e.target.value)} />
                </Field>
                <Field label="Role" htmlFor="inviteRole">
                  <Select id="inviteRole" value={inviteRole} onChange={(e) => setInviteRole(e.target.value as MemberRole)}>
                    {roleOptions.map((r) => <option key={r} value={r}>{roleLabel(r)}</option>)}
                  </Select>
                </Field>
                <DialogFooter>
                  <Button type="button" variant="secondary" onClick={() => setInviteOpen(false)}>Cancel</Button>
                  <Button type="submit" disabled={!inviteEmail.trim() || inviteMember.isPending}>
                    <UserPlus className="h-4 w-4" />
                    {inviteMember.isPending ? "Inviting..." : "Send invite"}
                  </Button>
                </DialogFooter>
              </form>
            </DialogContent>
          </Dialog>

          {lastInviteToken && (
            <Panel className="border-[#cfe3e3]">
              <div className="px-5 py-4 sm:px-6">
                <p className="text-xs font-semibold text-primary">Invitation token (dev only)</p>
                <p className="mt-1 break-all font-mono text-[11px] text-muted">{lastInviteToken}</p>
              </div>
            </Panel>
          )}
        </>
      )}

      <Panel>
        <PanelHeader
          title={tab === "members" ? "Workspace members" : "Pending invitations"}
          description={`${total} ${tab === "members" ? (total === 1 ? "member" : "members") : (total === 1 ? "invitation" : "invitations")}`}
          action={
            <div className="flex items-center gap-1 rounded-lg border border-border bg-surface-alt p-1">
              <button
                type="button"
                onClick={() => setTab("members")}
                className={`rounded-md px-3 py-1.5 text-sm font-medium transition-colors ${tab === "members" ? "bg-white text-primary" : "text-muted hover:text-foreground"}`}
              >
                Members
              </button>
              <button
                type="button"
                onClick={() => { if (canManage) setTab("invitations"); }}
                disabled={!canManage}
                className={`rounded-md px-3 py-1.5 text-sm font-medium transition-colors disabled:cursor-not-allowed disabled:opacity-50 ${tab === "invitations" ? "bg-white text-primary" : "text-muted hover:text-foreground"}`}
              >
                Invitations
              </button>
            </div>
          }
        />

        <div className="overflow-x-auto">
          {tab === "members" ? (
            <table className="min-w-full text-left">
              <thead>
                <tr className="border-b border-border bg-surface-alt">
                  <th className="px-5 py-3 text-[11px] font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Member</th>
                  <th className="px-5 py-3 text-[11px] font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Role</th>
                  <th className="px-5 py-3 text-[11px] font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Status</th>
                  <th className="px-5 py-3 text-[11px] font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Joined</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border">
                {membersQuery.isLoading ? (
                  Array.from({ length: 5 }).map((_, i) => (
                    <tr key={i}><td colSpan={4} className="px-5 py-4 sm:px-6"><div className="h-5 animate-pulse rounded bg-surface-alt" /></td></tr>
                  ))
                ) : membersQuery.isError ? (
                  <tr><td colSpan={4} className="px-5 py-8 text-sm text-danger sm:px-6">{getErrorMessage(membersQuery.error, "Unable to load members.")}</td></tr>
                ) : members.length === 0 ? (
                  <tr><td colSpan={4} className="px-5 py-10 text-center text-sm text-muted sm:px-6">No members found.</td></tr>
                ) : (
                  members.map((m) => {
                    const initials = m.name.split(" ").filter(Boolean).slice(0, 2).map((p) => p[0]?.toUpperCase()).join("");
                    return (
                      <tr key={m.id} className="transition-colors hover:bg-surface-alt">
                        <td className="px-5 py-4 sm:px-6">
                          <div className="flex items-center gap-3">
                            <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-primary-soft text-xs font-semibold text-primary">{initials || "U"}</div>
                            <div className="min-w-0">
                              <p className="truncate text-sm font-semibold text-foreground">{m.name}</p>
                              <p className="truncate text-xs text-muted">{m.email}</p>
                            </div>
                          </div>
                        </td>
                        <td className="px-5 py-4 text-sm text-foreground sm:px-6">{roleLabel(m.role)}</td>
                        <td className="px-5 py-4 sm:px-6"><StatusPill value={m.status} tone={statusTone(m.status)} /></td>
                        <td className="px-5 py-4 text-sm text-muted sm:px-6">{m.joined_at ? new Date(m.joined_at).toLocaleDateString() : "—"}</td>
                      </tr>
                    );
                  })
                )}
              </tbody>
            </table>
          ) : (
            <table className="min-w-full text-left">
              <thead>
                <tr className="border-b border-border bg-surface-alt">
                  <th className="px-5 py-3 text-[11px] font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Email</th>
                  <th className="px-5 py-3 text-[11px] font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Role</th>
                  <th className="px-5 py-3 text-[11px] font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Status</th>
                  <th className="px-5 py-3 text-[11px] font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Invited by</th>
                  <th className="px-5 py-3 text-[11px] font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Expires</th>
                  <th className="px-5 py-3 text-right text-[11px] font-semibold uppercase tracking-[0.12em] text-muted sm:px-6">Action</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border">
                {invitationsQuery.isLoading ? (
                  Array.from({ length: 5 }).map((_, i) => (
                    <tr key={i}><td colSpan={6} className="px-5 py-4 sm:px-6"><div className="h-5 animate-pulse rounded bg-surface-alt" /></td></tr>
                  ))
                ) : invitationsQuery.isError ? (
                  <tr><td colSpan={6} className="px-5 py-8 text-sm text-danger sm:px-6">{getErrorMessage(invitationsQuery.error, "Unable to load invitations.")}</td></tr>
                ) : invitations.length === 0 ? (
                  <tr><td colSpan={6} className="px-5 py-10 text-center text-sm text-muted sm:px-6">No invitations found.</td></tr>
                ) : (
                  invitations.map((inv) => {
                    const isPending = inv.status === "pending";
                    const isRevoking = revokingId === inv.id && revokeInvitation.isPending;
                    return (
                      <tr key={inv.id} className="transition-colors hover:bg-surface-alt">
                        <td className="px-5 py-4 sm:px-6">
                          <div>
                            <p className="text-sm font-semibold text-foreground">{inv.email}</p>
                            <p className="text-xs text-muted">Sent {new Date(inv.created_at).toLocaleDateString()}</p>
                          </div>
                        </td>
                        <td className="px-5 py-4 text-sm text-foreground sm:px-6">{roleLabel(inv.role)}</td>
                        <td className="px-5 py-4 sm:px-6"><StatusPill value={inv.status} tone={statusTone(inv.status)} /></td>
                        <td className="px-5 py-4 text-sm text-muted sm:px-6">{inv.invited_by || "—"}</td>
                        <td className="px-5 py-4 text-sm text-muted sm:px-6">{new Date(inv.expires_at).toLocaleDateString()}</td>
                        <td className="px-5 py-4 text-right sm:px-6">
                          {isPending ? (
                            <button
                              type="button"
                              onClick={() => handleRevoke(inv.id)}
                              disabled={isRevoking}
                              className="inline-flex h-8 items-center rounded-lg border border-[#f0d6d5] bg-white px-3 text-xs font-semibold text-danger transition-colors hover:bg-danger-soft disabled:cursor-not-allowed disabled:opacity-60"
                            >
                              {isRevoking ? "Revoking..." : "Revoke"}
                            </button>
                          ) : (
                            <span className="text-xs text-muted">—</span>
                          )}
                        </td>
                      </tr>
                    );
                  })
                )}
              </tbody>
            </table>
          )}
        </div>

        <Pagination page={page} totalPages={totalPages} onChange={setPage} disabled={activeQuery.isLoading} />
      </Panel>
    </div>
  );
}
