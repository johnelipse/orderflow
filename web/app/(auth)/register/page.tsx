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
import { useRegister } from "@/hooks/use-auth";
import { getTenants } from "@/services/auth.service";
import { getErrorMessage } from "@/lib/utils";

const schema = z
  .object({
    name: z.string().min(2, "Name must be at least 2 characters.").max(100),
    email: z.string().email("Enter a valid email address."),
    password: z
      .string()
      .min(6, "Password must be at least 6 characters.")
      .max(72),
    confirmPassword: z.string().min(1, "Please confirm your password."),
  })
  .refine((v) => v.password === v.confirmPassword, {
    message: "Passwords do not match.",
    path: ["confirmPassword"],
  });

type FormValues = z.infer<typeof schema>;

export default function RegisterPage() {
  const router = useRouter();
  const registerMutation = useRegister();
  const [error, setError] = useState<string | null>(null);
  const [loginHref, setLoginHref] = useState("/login");

  const {
    register,
    handleSubmit,
    setValue,
    formState: { errors },
  } = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: { name: "", email: "", password: "", confirmPassword: "" },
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
    setLoginHref(`/login${suffix}`);
  }, [setValue]);

  const onSubmit = handleSubmit(async (values) => {
    setError(null);
    try {
      const res = await registerMutation.mutateAsync({
        name: values.name,
        email: values.email,
        password: values.password,
      });
      if (!res?.success) {
        setError(res?.message || "Unable to create your account.");
        return;
      }
      const next = typeof window !== "undefined" ? new URLSearchParams(window.location.search).get("next") : null;
      if (next && next.startsWith("/")) {
        toast.success("Account created.");
        router.push(next);
        router.refresh();
        return;
      }
      try {
        const tenants = await getTenants();
        const hasTenant = tenants?.success && tenants.data.length > 0;
        toast.success(hasTenant ? "Account created. Welcome to your workspace." : "Account created. Set up your workspace to continue.");
        router.push(hasTenant ? "/dashboard" : "/onboarding");
      } catch {
        toast.success("Account created.");
        router.push("/dashboard");
      }
      router.refresh();
    } catch (err) {
      setError(
        getErrorMessage(
          err,
          "Unable to create your account. Please try again.",
        ),
      );
    }
  });

  return (
    <div>
      <div className="mb-6">
        <p className="text-xs font-medium text-primary">Get started</p>
        <h2 className="mt-8 text-2xl font-semibold tracking-tight text-foreground">
          Create your account
        </h2>
        <p className="mt-2 text-xs leading-6 text-muted">
          Set up your OrderFlow account to start managing your workspace.
        </p>
      </div>

      {error && <Alert className="mb-4">{error}</Alert>}

      <form onSubmit={onSubmit} className="space-y-6">
        <div className="grid grid-cols-2 gap-2">
          <div>
            <Label htmlFor="name">Full name</Label>
            <Input
              id="name"
              type="text"
              autoComplete="name"
              placeholder="Your full name"
              {...register("name")}
            />
            {errors.name && (
              <p className="mt-1.5 text-xs text-danger">
                {errors.name.message}
              </p>
            )}
          </div>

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
              <p className="mt-1.5 text-xs text-danger">
                {errors.email.message}
              </p>
            )}
          </div>
        </div>

        <div>
          <Label htmlFor="password">Password</Label>
          <PasswordInput
            id="password"
            autoComplete="new-password"
            placeholder="Create a password"
            {...register("password")}
          />
          {errors.password && (
            <p className="mt-1.5 text-xs text-danger">
              {errors.password.message}
            </p>
          )}
        </div>

        <div>
          <Label htmlFor="confirmPassword">Confirm password</Label>
          <PasswordInput
            id="confirmPassword"
            autoComplete="new-password"
            placeholder="Confirm your password"
            {...register("confirmPassword")}
          />
          {errors.confirmPassword && (
            <p className="mt-1.5 text-xs text-danger">
              {errors.confirmPassword.message}
            </p>
          )}
        </div>

        <Button
          type="submit"
          className="w-full"
          loading={registerMutation.isPending}
        >
          Create account
        </Button>
      </form>

      <p className="mt-6 text-sm text-muted">
        Already have an account?{" "}
        <Link
          href={loginHref}
          className="font-medium text-primary hover:text-primary-hover"
        >
          Sign in
        </Link>
      </p>
    </div>
  );
}
