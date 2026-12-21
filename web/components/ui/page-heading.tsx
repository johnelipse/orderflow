import { cn } from "@/lib/utils";

type PageHeadingProps = {
  eyebrow: string;
  title: string;
  description?: React.ReactNode;
  action?: React.ReactNode;
  className?: string;
};

export function PageHeading({
  eyebrow,
  title,
  description,
  action,
  className,
}: PageHeadingProps) {
  return (
    <div
      className={cn(
        "relative overflow-hidden rounded-2xl border border-border/80 bg-[linear-gradient(135deg,rgba(14,131,136,0.14)_0%,rgba(255,255,255,0.96)_42%,rgba(234,247,247,0.95)_100%)] px-5 py-5 sm:px-6",
        className,
      )}
    >
      <div className="pointer-events-none absolute -right-10 -top-10 h-32 w-32 rounded-full bg-primary/10 blur-2xl" />
      <div className="pointer-events-none absolute bottom-0 right-24 h-20 w-20 rounded-full bg-[#7fd0cc]/20 blur-xl" />
      <div className="relative flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div className="min-w-0">
          <p className="text-[10px] font-semibold uppercase tracking-[0.18em] text-primary">
            {eyebrow}
          </p>
          <h2 className="mt-2 text-[22px] font-bold leading-tight tracking-[-0.02em] text-foreground">
            {title}
          </h2>
          {description && (
            <div className="mt-1.5 text-xs leading-6 text-muted">
              {description}
            </div>
          )}
        </div>
        {action && (
          <div className="flex shrink-0 items-center gap-2">{action}</div>
        )}
      </div>
    </div>
  );
}
