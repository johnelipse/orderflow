import { cn } from "@/lib/utils";

export type StatusTone = "green" | "amber" | "blue" | "red" | "slate";

const tones: Record<StatusTone, string> = {
  green: "border-[#cfe8d9] bg-[#eaf7f0] text-[#16834a]",
  amber: "border-[#f0dfbd] bg-[#fff6e8] text-[#9a6819]",
  blue: "border-[#d7e6f2] bg-[#edf4fb] text-[#3d7bb0]",
  red: "border-[#f0d6d5] bg-[#fdf0f0] text-[#ba4c49]",
  slate: "border-border bg-surface-alt text-muted",
};

export function StatusPill({
  value,
  tone = "slate",
  className,
}: {
  value: string;
  tone?: StatusTone;
  className?: string;
}) {
  return (
    <span
      className={cn(
        "inline-flex rounded-md border px-2 py-1 text-[10px] font-bold uppercase tracking-[0.08em]",
        tones[tone],
        className
      )}
    >
      {value.replace(/_/g, " ")}
    </span>
  );
}

export function statusTone(value: string): StatusTone {
  switch (value) {
    case "active":
    case "completed":
    case "paid":
    case "accepted":
    case "healthy":
      return "green";
    case "pending":
    case "draft":
    case "partial":
    case "processing":
    case "confirmed":
    case "low stock":
      return "amber";
    case "unpaid":
    case "cancelled":
    case "expired":
    case "removed":
    case "archived":
    case "revoked":
    case "refunded":
      return "red";
    default:
      return "slate";
  }
}
