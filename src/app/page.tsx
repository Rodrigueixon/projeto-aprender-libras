import React from "react";
import Link from "next/link";
import { Header } from "@/components/common/Header";
import { buttonVariants } from "@/components/ui/button";
import { BrandMark } from "@/components/common/BrandMark";
import { cn } from "@/lib/utils";
import { ArrowRight, BookOpen, Eye, Layers, RotateCcw, ShieldCheck } from "lucide-react";

export default function HomePage() {
  return (
    <div className="min-h-screen bg-slate-50 flex flex-col">
      <Header />

      <main id="main-content" className="flex-1">
        <section className="max-w-5xl mx-auto px-6 py-16 md:py-24">
          <div className="max-w-3xl space-y-6">
            <div className="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-xl bg-indigo-50 border border-indigo-200 text-indigo-800 font-bold text-xs uppercase tracking-wider">
              <ShieldCheck className="w-4 h-4 text-indigo-700" aria-hidden="true" />
              <span>Lei Federal nº 10.436/2002 • Ensino Estruturado</span>
            </div>

            <h1 className="text-4xl sm:text-5xl font-black text-slate-900 tracking-tight leading-tight">
              Aprenda Libras com clareza visual, rigor linguístico e acessibilidade real.
            </h1>

            <p className="text-lg text-slate-600 leading-relaxed max-w-2xl">
              O Sinaliza — Conectando Mundos pelas Mãos — é uma plataforma educacional dedicada ao ensino da Língua Brasileira de Sinais. Estude em lições curtas, consulte o dicionário visual e consolide seu vocabulário com revisão espaçada.
            </p>

            <div className="flex flex-col sm:flex-row items-stretch sm:items-center gap-3 pt-2">
              <Link
                href="/courses"
                className={cn(buttonVariants({ variant: "default", size: "lg" }), "w-full sm:w-auto gap-2")}
              >
                <span>Explorar cursos</span>
                <ArrowRight className="w-5 h-5" aria-hidden="true" />
              </Link>
              <Link
                href="/login"
                className={cn(buttonVariants({ variant: "outline", size: "lg" }), "w-full sm:w-auto")}
              >
                Entrar na minha conta
              </Link>
            </div>
          </div>
        </section>

        <section className="bg-white border-t border-b border-slate-200 py-16 px-6">
          <div className="max-w-5xl mx-auto">
            <h2 className="text-2xl font-black text-slate-900 tracking-tight mb-8">
              Como o Sinaliza organiza sua aprendizagem
            </h2>

            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
              <div className="p-6 rounded-2xl bg-slate-50 border border-slate-200 space-y-3">
                <div className="w-10 h-10 rounded-xl bg-indigo-600 text-white flex items-center justify-center">
                  <Layers className="w-5 h-5" aria-hidden="true" />
                </div>
                <h3 className="text-lg font-bold text-slate-900">
                  Cinco Parâmetros da Libras
                </h3>
                <p className="text-sm text-slate-600 leading-relaxed">
                  Conteúdo estruturado respeitando Configuração de Mão, Ponto de Articulação, Movimento, Orientação da Palma e Expressões Não Manuais.
                </p>
              </div>

              <div className="p-6 rounded-2xl bg-slate-50 border border-slate-200 space-y-3">
                <div className="w-10 h-10 rounded-xl bg-emerald-600 text-white flex items-center justify-center">
                  <RotateCcw className="w-5 h-5" aria-hidden="true" />
                </div>
                <h3 className="text-lg font-bold text-slate-900">
                  Revisão Espaçada e Dicionário
                </h3>
                <p className="text-sm text-slate-600 leading-relaxed">
                  Retome sinais no momento ideal de fixação e consulte o dicionário visual com vídeos em velocidade ajustável e contexto de uso.
                </p>
              </div>

              <div className="p-6 rounded-2xl bg-slate-50 border border-slate-200 space-y-3">
                <div className="w-10 h-10 rounded-xl bg-slate-800 text-white flex items-center justify-center">
                  <Eye className="w-5 h-5" aria-hidden="true" />
                </div>
                <h3 className="text-lg font-bold text-slate-900">
                  Visual-First e Acessível
                </h3>
                <p className="text-sm text-slate-600 leading-relaxed">
                  100% operável sem dependência de áudio, com navegação completa por teclado, alto contraste configurável e foco no vídeo demonstrativo.
                </p>
              </div>
            </div>
          </div>
        </section>
      </main>

      <footer className="bg-slate-900 text-slate-300 py-8 px-6 text-sm">
        <div className="max-w-5xl mx-auto flex flex-col sm:flex-row items-center justify-between gap-4">
          <div className="flex items-center gap-2.5 text-white font-bold">
            <BrandMark className="w-8 h-8" />
            <span>Sinaliza — Conectando Mundos pelas Mãos</span>
          </div>
          <div className="flex items-center gap-4 text-xs text-slate-400">
            <Link href="/courses" className="hover:text-white inline-flex items-center gap-1">
              <BookOpen className="w-3.5 h-3.5" aria-hidden="true" />
              <span>Catálogo de Cursos</span>
            </Link>
          </div>
        </div>
      </footer>
    </div>
  );
}
