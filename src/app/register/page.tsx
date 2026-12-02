"use client";

import React, { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { AlertCircle, ArrowLeft, CheckCircle2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { BrandMark } from "@/components/common/BrandMark";
import { registerSchema, type RegisterFormValues } from "@/schemas/auth.schema";
import { authApi } from "@/services/api";
import { ApiError } from "@/services/api/client";
import { setSessionToken } from "@/services/auth/session";
import { useSession } from "@/features/auth/SessionProvider";

export default function RegisterPage() {
  const router = useRouter();
  const { refreshMe } = useSession();
  const [serverError, setServerError] = useState<string | null>(null);
  const [confirmationMessage, setConfirmationMessage] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<RegisterFormValues>({
    resolver: zodResolver(registerSchema),
    defaultValues: { acceptedTerms: false },
  });

  const onSubmit = async (values: RegisterFormValues) => {
    setServerError(null);
    setConfirmationMessage(null);

    try {
      const res = await authApi.register({
        email: values.email,
        password: values.password,
        display_name: values.displayName,
        accept_terms: values.acceptedTerms,
      });

      setSessionToken(res.access_token);
      await refreshMe();
      router.push("/learn");
      router.refresh();
    } catch (err) {
      if (err instanceof ApiError) {
        const fieldDetail = err.fieldErrors?.[0]?.message;
        setServerError(fieldDetail || err.detail || "Não foi possível criar sua conta.");
      } else {
        setServerError("Erro inesperado ao criar conta. Tente novamente.");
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
            Criar conta
          </h1>
        </div>
        <p className="text-center text-sm font-medium text-slate-600">
          Inicie sua jornada estruturada de aprendizagem em Libras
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

          {confirmationMessage && (
            <div
              role="status"
              className="mb-5 rounded-xl border border-emerald-200 bg-emerald-50 p-3.5 text-sm text-emerald-900 flex items-start gap-2.5"
            >
              <CheckCircle2 className="w-4 h-4 text-emerald-600 shrink-0 mt-0.5" aria-hidden="true" />
              <span>{confirmationMessage}</span>
            </div>
          )}

          <form className="space-y-5" onSubmit={handleSubmit(onSubmit)} noValidate>
            <div>
              <label
                htmlFor="displayName"
                className="block text-sm font-bold text-slate-800"
              >
                Nome de exibição
              </label>
              <input
                id="displayName"
                type="text"
                autoComplete="name"
                {...register("displayName")}
                placeholder="Como deseja ser chamado"
                className="mt-1 block w-full rounded-xl border border-slate-300 px-4 py-3 text-slate-900 placeholder-slate-400 focus:border-indigo-600 focus:outline-none focus:ring-2 focus:ring-indigo-200 text-sm"
              />
              {errors.displayName && (
                <p className="mt-1 text-xs font-semibold text-rose-600">
                  {errors.displayName.message}
                </p>
              )}
            </div>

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
                autoComplete="new-password"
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

            <div>
              <label className="flex items-start gap-2.5 text-xs text-slate-600 cursor-pointer">
                <input
                  type="checkbox"
                  {...register("acceptedTerms")}
                  className="mt-0.5 h-4 w-4 rounded border-slate-300 text-indigo-600 focus:ring-indigo-500"
                />
                <span>
                  Concordo com os termos de uso e com o tratamento de dados pessoais em conformidade com a LGPD.
                </span>
              </label>
              {errors.acceptedTerms && (
                <p className="mt-1 text-xs font-semibold text-rose-600">
                  {errors.acceptedTerms.message}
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
              {isSubmitting ? "Criando conta..." : "Criar conta gratuita"}
            </Button>
          </form>

          <div className="mt-6 text-center text-sm text-slate-600">
            Já tem uma conta?{" "}
            <Link
              href="/login"
              className="font-bold text-indigo-700 hover:underline"
            >
              Fazer login
            </Link>
          </div>
        </div>
      </div>
    </div>
  );
}
