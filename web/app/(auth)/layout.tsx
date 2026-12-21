import Link from "next/link";
import { Package2 } from "lucide-react";

export default function AuthLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <div className="min-h-screen bg-background lg:h-screen lg:overflow-hidden">
      <div className="grid min-h-screen lg:h-full lg:grid-cols-2">
        <div className="relative hidden border-r border-border bg-[#f2f7f6] px-12 py-10 lg:flex lg:flex-col lg:justify-between">
          <div>
            <Link href="/login" className="inline-flex items-center gap-3">
              <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-primary text-white">
                <Package2 className="h-5 w-5" />
              </div>
              <span className="text-lg font-semibold tracking-tight text-foreground">
                OrderFlow
              </span>
            </Link>

            <div className="mt-20 max-w-md">
              <p className="text-xs font-medium uppercase tracking-[0.18em] text-primary">
                Operations, made clear
              </p>
              <h1 className="mt-4 text-3xl font-semibold leading-tight tracking-tight text-foreground xl:text-4xl">
                Manage orders, teams, and inventory from one calm workspace.
              </h1>
              <p className="mt-5 text-sm leading-7 text-muted">
                OrderFlow gives every team member a clear view of what matters —
                from daily orders to stock and performance — with access that
                fits their role.
              </p>
            </div>
          </div>

          <div className="grid gap-4 border-t border-[#d7e5e1] pt-8 sm:grid-cols-3">
            <div>
              <p className="text-xl font-semibold text-foreground">01</p>
              <p className="mt-1 text-xs leading-6 text-muted">
                Secure role-based access
              </p>
            </div>
            <div>
              <p className="text-xl font-semibold text-foreground">02</p>
              <p className="mt-1 text-xs leading-6 text-muted">
                Tenant-aware workspace
              </p>
            </div>
            <div>
              <p className="text-xl font-semibold text-foreground">03</p>
              <p className="mt-1 text-xs leading-6 text-muted">
                Clear operational insights
              </p>
            </div>
          </div>

          <div className="pointer-events-none absolute right-10 top-10 h-28 w-28 rounded-full border border-[#cfe0da]" />
          <div className="pointer-events-none absolute bottom-24 right-16 h-14 w-14 rounded-full bg-[#dfecea]" />
        </div>

        <div className="flex h-full items-center justify-center bg-surface px-4 py-8 sm:px-10 lg:px-16">
          <div className="w-full max-w-md">
            <div className="mb-8 flex items-center gap-3 lg:hidden">
              <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-primary text-white">
                <Package2 className="h-5 w-5" />
              </div>
              <span className="text-lg font-semibold tracking-tight text-foreground">
                OrderFlow
              </span>
            </div>
            {children}
          </div>
        </div>
      </div>
    </div>
  );
}
