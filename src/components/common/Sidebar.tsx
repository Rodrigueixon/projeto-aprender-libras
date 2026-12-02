"use client";

import React from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  BookOpen,
  Compass,
  FolderKanban,
  Library,
  LineChart,
  RotateCcw,
  User,
} from "lucide-react";
import { BrandMark } from "@/components/common/BrandMark";
import { useSession } from "@/features/auth/SessionProvider";
import { cn } from "@/lib/utils";

const NAV_ITEMS = [
  { href: "/learn", label: "Aprender", icon: Compass },
  { href: "/dictionary", label: "Dicionário", icon: BookOpen },
  { href: "/review", label: "Revisão", icon: RotateCcw },
  { href: "/progress", label: "Progresso", icon: LineChart },
  { href: "/profile", label: "Perfil", icon: User },
];

export function Sidebar() {
  const pathname = usePathname();
  const { me } = useSession();
  const canManageContent = me?.role === "instructor" || me?.role === "admin";

  return (
    <>
      <aside className="hidden md:flex h-screen w-64 flex-col border-r border-slate-200 bg-white p-4 fixed left-0 top-0 z-40">
        <Link
          href="/learn"
          className="flex items-center gap-3 px-3 py-3 mb-4 rounded-xl hover:bg-slate-50 transition-colors"
        >
          <BrandMark />
          <div>
            <span className="text-xl font-black text-slate-900 tracking-tight block leading-none">
              Sinaliza
            </span>
            <span className="text-[11px] font-bold text-indigo-700 uppercase tracking-wider">
              Libras
            </span>
          </div>
        </Link>

        <nav className="flex-1 space-y-1" aria-label="Navegação Principal">
          {NAV_ITEMS.map((item) => {
            const Icon = item.icon;
            const isActive =
              pathname === item.href ||
              (item.href === "/learn" && pathname.startsWith("/lesson"));

            return (
              <Link
                key={item.href}
                href={item.href}
                aria-current={isActive ? "page" : undefined}
                className={cn(
                  "flex items-center gap-3 px-4 py-3 rounded-xl font-semibold text-sm transition-colors",
                  isActive
                    ? "bg-indigo-50 text-indigo-800 border border-indigo-200"
                    : "text-slate-700 hover:bg-slate-100 hover:text-slate-900 border border-transparent"
                )}
              >
                <Icon
                  className={cn(
                    "w-5 h-5",
                    isActive ? "text-indigo-700" : "text-slate-500"
                  )}
                  aria-hidden="true"
                />
                <span>{item.label}</span>
              </Link>
            );
          })}
        </nav>

        <div className="pt-4 border-t border-slate-200 space-y-1">
          {canManageContent && (
            <Link
              href="/studio"
              className="flex items-center gap-3 px-4 py-2.5 rounded-xl text-sm font-semibold text-indigo-700 hover:bg-indigo-50"
            >
              <FolderKanban className="w-4 h-4" aria-hidden="true" />
              <span>Gestão de Conteúdo</span>
            </Link>
          )}
          <Link
            href="/courses"
            className="flex items-center gap-3 px-4 py-2.5 rounded-xl text-sm font-semibold text-slate-700 hover:bg-slate-100"
          >
            <Library className="w-4 h-4 text-slate-500" aria-hidden="true" />
            <span>Catálogo de Cursos</span>
          </Link>
        </div>
      </aside>

      <nav
        className="md:hidden fixed bottom-0 left-0 right-0 z-40 flex h-16 items-center justify-around border-t border-slate-200 bg-white/95 px-2 backdrop-blur-sm"
        aria-label="Navegação Mobile"
      >
        {NAV_ITEMS.map((item) => {
          const Icon = item.icon;
          const isActive =
            pathname === item.href ||
            (item.href === "/learn" && pathname.startsWith("/lesson"));

          return (
            <Link
              key={item.href}
              href={item.href}
              aria-current={isActive ? "page" : undefined}
              className={cn(
                "flex flex-col items-center justify-center w-full py-1.5 rounded-lg transition-colors",
                isActive ? "text-indigo-700 font-bold" : "text-slate-600"
              )}
            >
              <Icon className="w-5 h-5" aria-hidden="true" />
              <span className="text-[11px] mt-0.5">{item.label}</span>
            </Link>
          );
        })}
      </nav>
    </>
  );
}
