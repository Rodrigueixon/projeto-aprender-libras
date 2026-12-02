"use client";

import React from "react";
import Link from "next/link";
import { Sidebar } from "@/components/common/Sidebar";
import { BrandMark } from "@/components/common/BrandMark";
import { useSession } from "@/features/auth/SessionProvider";
import { Avatar } from "@/components/ui/avatar";

interface AppShellProps {
  children: React.ReactNode;
}

export function AppShell({ children }: AppShellProps) {
  const { me } = useSession();

  return (
    <div className="min-h-screen bg-slate-50 flex flex-col md:flex-row">
      <Sidebar />
      <div className="flex-1 md:pl-64 flex flex-col min-w-0">
        <header className="sticky top-0 z-30 flex h-16 w-full items-center justify-between border-b border-slate-200 bg-white/95 px-4 md:px-8 backdrop-blur-sm">
          <Link href="/learn" className="flex items-center gap-2.5 md:hidden">
            <BrandMark className="w-8 h-8" />
            <span className="font-black text-slate-900 tracking-tight text-lg">
              Sinaliza
            </span>
          </Link>

          <div className="hidden md:block text-sm font-semibold text-slate-600">
            Plataforma de Aprendizagem de Libras
          </div>

          <Link
            href="/profile"
            className="flex items-center gap-2.5 rounded-xl px-2 py-1 hover:bg-slate-100 transition-colors"
            aria-label="Abrir perfil"
          >
            <span className="text-sm font-semibold text-slate-800 hidden sm:inline">
              {me?.profile.display_name || "Estudante"}
            </span>
            <Avatar
              fallbackText={me?.profile.display_name || "ES"}
              size="sm"
              className="border-indigo-300"
            />
          </Link>
        </header>

        <main
          id="main-content"
          className="flex-1 p-4 sm:p-6 md:p-8 pb-24 md:pb-12 max-w-5xl mx-auto w-full"
        >
          {children}
        </main>
      </div>
    </div>
  );
}
