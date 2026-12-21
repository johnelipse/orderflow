import { cn } from "@/lib/utils";

export function Alert({
  variant = "error",
  children,
  className,
}: {
  variant?: "error" | "success";
  children: React.ReactNode;
  className?: string;
}) {
  return (
    <div
      role="alert"
      className={cn(
        "rounded-lg border px-3.5 py-3 text-sm",
        variant === "error" && "border-[#efcaca] bg-danger-soft text-[#8f2f2d]",
        variant === "success" && "border-[#cde2d9] bg-primary-soft text-[#1a5a4d]",
        className
      )}
    >
      {children}
    </div>
  );
}
