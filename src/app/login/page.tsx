"use client";

import React, { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { AlertCircle, ArrowLeft } from "lucide-react";
import { Button } from "@/components/ui/button";
import { BrandMark } from "@/components/common/BrandMark";
import { loginSchema, type LoginFormValues } from "@/schemas/auth.schema";
import { authApi } from "@/services/api";
import { ApiError } from "@/services/api/client";
import { setSessionToken } from "@/services/auth/session";
import { useSession } from "@/features/auth/SessionProvider";

export default function LoginPage() {
  const router = useRouter();
  const { refreshMe } = useSession();
  const [serverError, setServerError] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<LoginFormValues>({
    resolver: zodResolver(loginSchema),
  });

  const onSubmit = async (values: LoginFormValues) => {
    setServerError(null);

    try {
      const res = await authApi.login({
        email: values.email,
        password: values.password,
      });

      setSessionToken(res.access_token);
      await refreshMe();
      const params = new URLSearchParams(window.location.search);
      const next = params.get("next");
      router.push(next && next.startsWith("/") ? next : "/learn");
      router.refresh();
    } catch (err) {
      if (err instanceof ApiError) {
        setServerError(err.detail || "E-mail ou senha inválidos.");
      } else {
        setServerError("Não foi possível concluir o acesso. Tente novamente.");
      }
    }
  };

  return (
    <div className="min-h-screen bg-slate-50 flex flex-col justify-center py-12 px-4 sm:px-6 lg:px-8">
      <div className="sm:mx-auto sm:w-full sm:max-w-md">
        <Link
          href="/"
          className="inline-flex items-center gap-1.5 text-sm font-semibold text-slate-600 hover:text-indigo-700 mb-6"
        >
          <ArrowLeft className="w-4 h-4" aria-hidden="true" />
          <span>Voltar ao início</span>
        </Link>

        <div className="flex items-center gap-3 justify-center mb-2">
          <BrandMark className="w-11 h-11" />
          <h1 className="text-3xl font-black text-slate-900 tracking-tight">
            Sinaliza
          </h1>
        </div>
        <p className="text-center text-sm font-medium text-slate-600">
          Entre na sua conta para continuar seus estudos em Libras
        </p>
      </div>

      <div className="mt-8 sm:mx-auto sm:w-full sm:max-w-md">
        <div className="bg-white py-8 px-6 shadow-sm sm:rounded-2xl border border-slate-200 sm:px-10">
          {serverError && (
            <div
              role="alert"
              className="mb-5 rounded-xl border border-rose-200 bg-rose-50 p-3.5 text-sm text-rose-900 flex items-start gap-2.5"
            >
              <AlertCircle className="w-4 h-4 text-rose-600 shrink-0 mt-0.5" aria-hidden="true" />
              <span>{serverError}</span>
            </div>
          )}

          <form className="space-y-5" onSubmit={handleSubmit(onSubmit)} noValidate>
            <div>
              <label
                htmlFor="email"
                className="block text-sm font-bold text-slate-800"
              >
                E-mail
              </label>
              <input
                id="email"
                type="email"
                autoComplete="email"
                {...register("email")}
                placeholder="seuemail@exemplo.com"
                className="mt-1 block w-full rounded-xl border border-slate-300 px-4 py-3 text-slate-900 placeholder-slate-400 focus:border-indigo-600 focus:outline-none focus:ring-2 focus:ring-indigo-200 text-sm"
              />
              {errors.email && (
                <p className="mt-1 text-xs font-semibold text-rose-600">
                  {errors.email.message}
                </p>
              )}
            </div>

            <div>
              <label
                htmlFor="password"
                className="block text-sm font-bold text-slate-800"
              >
                Senha
              </label>
              <input
                id="password"
                type="password"
                autoComplete="current-password"
                {...register("password")}
                placeholder="Mínimo de 8 caracteres"
                className="mt-1 block w-full rounded-xl border border-slate-300 px-4 py-3 text-slate-900 placeholder-slate-400 focus:border-indigo-600 focus:outline-none focus:ring-2 focus:ring-indigo-200 text-sm"
              />
              {errors.password && (
                <p className="mt-1 text-xs font-semibold text-rose-600">
                  {errors.password.message}
                </p>
              )}
            </div>

            <Button
              type="submit"
              variant="default"
              size="lg"
              disabled={isSubmitting}
              className="w-full text-base"
            >
              {isSubmitting ? "Entrando..." : "Entrar na plataforma"}
            </Button>
          </form>

          <div className="mt-6 text-center text-sm text-slate-600">
            Ainda não tem uma conta?{" "}
            <Link
              href="/register"
              className="font-bold text-indigo-700 hover:underline"
            >
              Criar conta
            </Link>
          </div>
        </div>
      </div>
    </div>
  );
}
