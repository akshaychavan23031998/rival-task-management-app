"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { CheckCircle2, Eye, EyeOff, Loader2 } from "lucide-react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";

import { authApi } from "@/lib/auth.api";
import { loginSchema } from "@/validations/auth.validation";

export default function LoginPage() {
  const router = useRouter();
  const [showPassword, setShowPassword] = useState(false);
  const [serverError, setServerError] = useState("");

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm({
    resolver: zodResolver(loginSchema),
    defaultValues: {
      email: "",
      password: "",
    },
  });

  const onSubmit = async (data) => {
    try {
      setServerError("");
      await authApi.login(data);
      router.push("/dashboard");
    } catch (error) {
      setServerError(error.message || "Login failed. Please try again.");
    }
  };

  return (
    <main className="min-h-screen bg-slate-50 px-4 py-8 text-slate-950">
      <div className="mx-auto flex min-h-[calc(100vh-4rem)] max-w-6xl items-center justify-center">
        <div className="grid w-full overflow-hidden rounded-3xl border border-slate-200 bg-white shadow-xl md:grid-cols-2">
          <section className="hidden bg-slate-950 p-10 text-white md:block">
            <Link href="/" className="flex items-center gap-2 text-xl font-bold">
              <CheckCircle2 className="h-7 w-7 text-blue-400" />
              TaskFlow
            </Link>

            <div className="mt-24">
              <p className="text-sm font-semibold uppercase tracking-[0.3em] text-blue-300">
                Welcome back
              </p>
              <h1 className="mt-4 text-4xl font-bold leading-tight">
                Manage your work with secure task tracking.
              </h1>
              <p className="mt-5 max-w-md text-slate-300">
                Login to access your personal dashboard, manage tasks, track
                priorities, and stay organized.
              </p>
            </div>
          </section>

          <section className="p-6 sm:p-10">
            <div className="mb-8 md:hidden">
              <Link href="/" className="flex items-center gap-2 text-xl font-bold">
                <CheckCircle2 className="h-7 w-7 text-blue-600" />
                TaskFlow
              </Link>
            </div>

            <h2 className="text-3xl font-bold">Login</h2>
            <p className="mt-2 text-slate-600">
              Enter your credentials to continue.
            </p>

            {serverError && (
              <div className="mt-6 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">
                {serverError}
              </div>
            )}

            <form onSubmit={handleSubmit(onSubmit)} className="mt-8 space-y-5">
              <div>
                <label className="text-sm font-semibold text-slate-700">
                  Email
                </label>
                <input
                  type="email"
                  placeholder="you@example.com"
                  {...register("email")}
                  className="mt-2 w-full rounded-xl border border-slate-300 px-4 py-3 outline-none transition focus:border-blue-500 focus:ring-4 focus:ring-blue-100"
                />
                {errors.email && (
                  <p className="mt-1 text-sm text-red-600">
                    {errors.email.message}
                  </p>
                )}
              </div>

              <div>
                <label className="text-sm font-semibold text-slate-700">
                  Password
                </label>
                <div className="relative mt-2">
                  <input
                    type={showPassword ? "text" : "password"}
                    placeholder="Enter password"
                    {...register("password")}
                    className="w-full rounded-xl border border-slate-300 px-4 py-3 pr-12 outline-none transition focus:border-blue-500 focus:ring-4 focus:ring-blue-100"
                  />
                  <button
                    type="button"
                    onClick={() => setShowPassword((prev) => !prev)}
                    className="absolute right-3 top-1/2 -translate-y-1/2 text-slate-500"
                  >
                    {showPassword ? <EyeOff size={20} /> : <Eye size={20} />}
                  </button>
                </div>
                {errors.password && (
                  <p className="mt-1 text-sm text-red-600">
                    {errors.password.message}
                  </p>
                )}
              </div>

              <button
                type="submit"
                disabled={isSubmitting}
                className="flex w-full items-center justify-center gap-2 rounded-xl bg-blue-600 px-5 py-3 font-semibold text-white transition hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-70"
              >
                {isSubmitting && <Loader2 className="h-5 w-5 animate-spin" />}
                {isSubmitting ? "Logging in..." : "Login"}
              </button>
            </form>

            <p className="mt-6 text-center text-sm text-slate-600">
              Don&apos;t have an account?{" "}
              <Link href="/signup" className="font-semibold text-blue-600">
                Create account
              </Link>
            </p>
          </section>
        </div>
      </div>
    </main>
  );
}