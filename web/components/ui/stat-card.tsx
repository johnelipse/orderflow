import type { LucideIcon } from "lucide-react";
import { cn } from "@/lib/utils";

type Tone = "green" | "blue" | "amber" | "red" | "slate";

const tones: Record<Tone, { icon: string; accent: string; glow: string }> = {
  green: { icon: "bg-[#e7f5f5] text-[#0e8388]", accent: "bg-[#0e8388]", glow: "from-[#0e8388]/10" },
  blue: { icon: "bg-[#edf4fb] text-[#3d7bb0]", accent: "bg-[#4b8dc4]", glow: "from-[#4b8dc4]/10" },
  amber: { icon: "bg-[#fff6e8] text-[#b7791f]", accent: "bg-[#e2a13c]", glow: "from-[#e2a13c]/12" },
  red: { icon: "bg-[#fdf0f0] text-[#c0504d]", accent: "bg-[#d45b57]", glow: "from-[#d45b57]/10" },
  slate: { icon: "bg-[#f1f6f6] text-[#567173]", accent: "bg-[#6b8a8c]", glow: "from-[#0e8388]/8" },
};

type StatCardProps = {
  label: string;
  value: React.ReactNode;
  note?: string;
  icon: LucideIcon;
  tone?: Tone;
  className?: string;
};

export function StatCard({
  label,
  value,
  note,
  icon: Icon,
  tone = "green",
  className,
}: StatCardProps) {
  const style = tones[tone];
  return (
    <div
      className={cn(
        "relative overflow-hidden rounded-xl border border-border/90 bg-[linear-gradient(180deg,rgba(255,255,255,0.98)_0%,rgba(246,251,251,0.96)_100%)] px-5 py-4",
        className,
      )}
    >
      <div className={cn("pointer-events-none absolute inset-x-0 top-0 h-16 bg-gradient-to-br to-transparent", style.glow)} />
      <div className={cn("absolute inset-y-0 left-0 w-1", style.accent)} />
      <div className="relative flex items-start justify-between gap-3">
        <div className="min-w-0">
          <p className="text-[11px] font-medium text-muted">{label}</p>
          <p className="mt-2 truncate text-[22px] font-bold leading-none tracking-[-0.02em] text-foreground">
            {value}
          </p>
          {note && <p className="mt-2 text-xs text-muted">{note}</p>}
        </div>
        <div
          className={cn(
            "flex h-9 w-9 shrink-0 items-center justify-center rounded-xl ring-1 ring-black/5",
            style.icon,
          )}
        >
          <Icon className="h-4.5 w-4.5" />
        </div>
      </div>
    </div>
  );
}
