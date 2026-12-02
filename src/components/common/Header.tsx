import React from "react";
import Link from "next/link";
import { buttonVariants } from "@/components/ui/button";
import { BrandMark } from "@/components/common/BrandMark";

export function Header() {
  return (
    <header className="sticky top-0 z-30 flex h-16 w-full items-center justify-between border-b border-slate-200 bg-white/95 px-6 md:px-12 backdrop-blur-sm">
      <Link href="/" className="flex items-center gap-3">
        <BrandMark />
        <div>
          <span className="text-xl font-black text-slate-900 tracking-tight block leading-none">
            Sinaliza
          </span>
          <span className="text-[11px] font-bold text-indigo-700 uppercase tracking-wider">
            Aprendizagem de Libras
          </span>
        </div>
      </Link>

      <nav className="flex items-center gap-3" aria-label="Navegação pública">
        <Link
          href="/courses"
          className="hidden sm:inline-flex text-sm font-semibold text-slate-700 hover:text-indigo-700 px-3 py-2 rounded-xl"
        >
          Cursos
        </Link>
        <Link href="/login" className={buttonVariants({ variant: "outline", size: "sm" })}>
          Entrar
        </Link>
        <Link href="/register" className={buttonVariants({ variant: "default", size: "sm" })}>
          Criar conta
        </Link>
      </nav>
    </header>
  );
}
