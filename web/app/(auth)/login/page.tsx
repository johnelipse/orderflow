"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { zodResolver } from "@hookform/resolvers/zod";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { PasswordInput } from "@/components/ui/password-input";
import { Label } from "@/components/ui/label";
import { Alert } from "@/components/ui/alert";
import { useLogin } from "@/hooks/use-auth";
import { getTenants } from "@/services/auth.service";
import { getErrorMessage } from "@/lib/utils";

const schema = z.object({
  email: z.string().email("Enter a valid email address."),
  password: z.string().min(1, "Password is required."),
});

type FormValues = z.infer<typeof schema>;

export default function LoginPage() {
  const router = useRouter();
  const login = useLogin();
  const [error, setError] = useState<string | null>(null);
  const [registerHref, setRegisterHref] = useState("/register");

  const {
    register,
    handleSubmit,
    setValue,
    formState: { errors },
  } = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: { email: "", password: "" },
  });

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    const email = params.get("email");
    const next = params.get("next");
    if (email) setValue("email", email);
    const q = new URLSearchParams();
    if (next) q.set("next", next);
    if (email) q.set("email", email);
    const suffix = q.toString() ? `?${q.toString()}` : "";
    setRegisterHref(`/register${suffix}`);
  }, [setValue]);

  const onSubmit = handleSubmit(async (values) => {
    setError(null);
    try {
      const res = await login.mutateAsync(values);
      if (!res?.success) {
        setError(res?.message || "Unable to sign in.");
        return;
      }
      toast.success("Welcome back.");
      const next = typeof window !== "undefined" ? new URLSearchParams(window.location.search).get("next") : null;
      if (next && next.startsWith("/")) {
        router.push(next);
        router.refresh();
        return;
      }
      try {
        const tenants = await getTenants();
        const hasTenant = tenants?.success && tenants.data.length > 0;
        router.push(hasTenant ? "/dashboard" : "/onboarding");
      } catch {
        router.push("/dashboard");
      }
      router.refresh();
    } catch (err) {
      setError(
        getErrorMessage(
          err,
          "Unable to sign in. Check your details and try again.",
        ),
      );
    }
  });

  return (
    <div>
      <div className="mb-6">
        <p className="text-xs font-medium text-primary">Welcome back</p>
        <h2 className="mt-8 text-2xl font-semibold tracking-tight text-foreground">
          Sign in to OrderFlow
        </h2>
        <p className="mt-2 text-sm leading-6 text-muted">
          Enter your details to access your workspace and dashboard.
        </p>
      </div>

      {error && <Alert className="mb-4">{error}</Alert>}

      <form onSubmit={onSubmit} className="space-y-4">
        <div>
          <Label htmlFor="email">Email address</Label>
          <Input
            id="email"
            type="email"
            autoComplete="email"
            placeholder="you@company.com"
            {...register("email")}
          />
          {errors.email && (
            <p className="mt-1.5 text-sm text-danger">{errors.email.message}</p>
          )}
        </div>

        <div>
          <Label htmlFor="password">Password</Label>
          <PasswordInput
            id="password"
            autoComplete="current-password"
            placeholder="Enter your password"
            {...register("password")}
          />
          {errors.password && (
            <p className="mt-1.5 text-sm text-danger">
              {errors.password.message}
            </p>
          )}
        </div>

        <Button type="submit" className="w-full" loading={login.isPending}>
          Sign in
        </Button>
      </form>

      <p className="mt-6 text-sm text-muted">
        Don&apos;t have an account?{" "}
        <Link
          href={registerHref}
          className="font-medium text-primary hover:text-primary-hover"
        >
          Create one
        </Link>
      </p>
    </div>
  );
}
