"use client";

import React, { useCallback, useEffect, useMemo, useState } from "react";
import Link from "next/link";
import {
  ArrowRight,
  BookOpen,
  CheckCircle2,
  Compass,
  GraduationCap,
  Layers,
  Search,
  Sparkles,
} from "lucide-react";
import { Header } from "@/components/common/Header";
import { Button, buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { EmptyState, ErrorState, LoadingState } from "@/components/common/StateFeedback";
import { coursesApi } from "@/services/api";
import type { Course, PaginationMeta } from "@/types/api.types";

const LEVEL_FILTERS = [
  { value: "", label: "Todos os níveis" },
  { value: "Básico", label: "Básico" },
  { value: "Intermediário", label: "Intermediário" },
  { value: "Avançado", label: "Avançado" },
  { value: "Complementar", label: "Complementar" },
];

function getLevelTheme(level: string) {
  const normalized = level.toLowerCase();
  if (normalized.includes("básico") || normalized.includes("basico")) {
    return {
      bar: "from-emerald-500 to-teal-500",
      badge: "bg-emerald-50 text-emerald-800 border-emerald-200",
    };
  }
  if (normalized.includes("intermedi")) {
    return {
      bar: "from-indigo-600 to-blue-500",
      badge: "bg-indigo-50 text-indigo-800 border-indigo-200",
    };
  }
  if (normalized.includes("avanç") || normalized.includes("avanc")) {
    return {
      bar: "from-violet-600 to-purple-500",
      badge: "bg-violet-50 text-violet-800 border-violet-200",
    };
  }
  return {
    bar: "from-amber-500 to-orange-500",
    badge: "bg-amber-50 text-amber-800 border-amber-200",
  };
}

function formatModality(modality: string): string {
  if (modality === "visual_spatial") return "Viso-espacial";
  return modality;
}

export default function CoursesCatalogPage() {
  const [courses, setCourses] = useState<Course[]>([]);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);
  const [page, setPage] = useState(1);
  const [levelFilter, setLevelFilter] = useState("");
  const [searchTerm, setSearchTerm] = useState("");
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const loadCourses = useCallback(async () => {
    setIsLoading(true);
    setError(null);
    try {
      const res = await coursesApi.list({
        page,
        page_size: 12,
      });
      setCourses(res.items);
      setPagination(res.pagination);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Erro ao carregar cursos.");
    } finally {
      setIsLoading(false);
    }
  }, [page]);

  useEffect(() => {
    void loadCourses();
  }, [loadCourses]);

  const filteredCourses = useMemo(() => {
    const q = searchTerm.trim().toLowerCase();
    return courses.filter((course) => {
      const matchesLevel =
        !levelFilter || course.level.toLowerCase() === levelFilter.toLowerCase();
      const matchesQuery =
        !q ||
        course.title.toLowerCase().includes(q) ||
        course.description.toLowerCase().includes(q) ||
        course.objectives.toLowerCase().includes(q);
      return matchesLevel && matchesQuery;
    });
  }, [courses, levelFilter, searchTerm]);

  return (
    <div className="min-h-screen bg-slate-50 flex flex-col">
      <Header />

      <main id="main-content" className="flex-1 max-w-6xl mx-auto w-full px-6 py-10 space-y-8">
        <section className="relative overflow-hidden rounded-3xl bg-gradient-to-br from-slate-900 via-indigo-950 to-slate-900 text-white p-8 sm:p-10 shadow-lg">
          <div className="relative z-10 max-w-3xl space-y-4">
            <div className="inline-flex items-center gap-2 rounded-full bg-white/10 border border-white/15 px-3.5 py-1 text-xs font-bold tracking-wide text-indigo-100">
              <Sparkles className="w-3.5 h-3.5" aria-hidden="true" />
              <span>Formação estruturada • INES / Libras em Contexto</span>
            </div>

            <h1 className="text-3xl sm:text-4xl font-black tracking-tight leading-tight">
              Catálogo de Cursos de Libras
            </h1>

            <p className="text-sm sm:text-base text-slate-200 leading-relaxed max-w-2xl">
              Percursos progressivos organizados por unidades, os cinco parâmetros fonológicos,
              prática contextualizada e revisão espaçada para consolidar sua fluência visual.
            </p>

            <div className="flex flex-wrap items-center gap-4 pt-1 text-xs font-semibold text-indigo-100">
              <span className="inline-flex items-center gap-1.5">
                <Layers className="w-4 h-4" aria-hidden="true" />
                <span>4 níveis de progressão</span>
              </span>
              <span className="inline-flex items-center gap-1.5">
                <Compass className="w-4 h-4" aria-hidden="true" />
                <span>Sem bloqueios artificiais</span>
              </span>
              <span className="inline-flex items-center gap-1.5">
                <GraduationCap className="w-4 h-4" aria-hidden="true" />
                <span>Conteúdo validado pedagogicamente</span>
              </span>
            </div>
          </div>
        </section>

        <section
          aria-label="Filtros do catálogo"
          className="flex flex-col md:flex-row md:items-center justify-between gap-4 bg-white rounded-2xl border border-slate-200 p-4 shadow-sm"
        >
          <div
            className="flex flex-wrap items-center gap-2"
            role="group"
            aria-label="Filtrar cursos por nível"
          >
            {LEVEL_FILTERS.map((item) => {
              const active = levelFilter === item.value;
              return (
                <button
                  key={item.label}
                  type="button"
                  aria-pressed={active}
                  onClick={() => setLevelFilter(item.value)}
                  className={cn(
                    "rounded-xl px-3.5 py-2 text-xs font-bold transition-all focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-600",
                    active
                      ? "bg-indigo-700 text-white shadow-sm"
                      : "bg-slate-100 text-slate-700 hover:bg-slate-200"
                  )}
                >
                  {item.label}
                </button>
              );
            })}
          </div>

          <div className="relative w-full md:w-72">
            <Search
              className="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none"
              aria-hidden="true"
            />
            <input
              type="search"
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              placeholder="Buscar curso ou tema..."
              aria-label="Buscar curso ou tema"
              className="w-full rounded-xl border border-slate-200 bg-slate-50 pl-10 pr-3.5 py-2 text-sm text-slate-900 placeholder:text-slate-400 focus:bg-white focus:border-indigo-600 focus:outline-none focus:ring-2 focus:ring-indigo-600/20"
            />
          </div>
        </section>

        {isLoading ? (
          <LoadingState message="Carregando cursos publicados..." />
        ) : error ? (
          <ErrorState message={error} onRetry={() => void loadCourses()} />
        ) : filteredCourses.length === 0 ? (
          <EmptyState
            title="Nenhum curso encontrado para este filtro"
            description="Limpe os filtros aplicados para visualizar todo o catálogo de Libras."
            action={
              (levelFilter || searchTerm) ? (
                <Button
                  variant="outline"
                  onClick={() => {
                    setLevelFilter("");
                    setSearchTerm("");
                  }}
                >
                  Limpar filtros
                </Button>
              ) : undefined
            }
          />
        ) : (
          <>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
              {filteredCourses.map((course) => {
                const theme = getLevelTheme(course.level);
                return (
                  <article
                    key={course.id}
                    className="group relative overflow-hidden rounded-3xl border border-slate-200 bg-white flex flex-col justify-between shadow-sm hover:shadow-md hover:border-slate-300 transition-all duration-200"
                  >
                    <div className={cn("h-1.5 w-full bg-gradient-to-r", theme.bar)} />

                    <div className="p-6 sm:p-7 flex-1 flex flex-col justify-between gap-5">
                      <div className="space-y-4">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                          <div className="flex items-center gap-2">
                            <span
                              className={cn(
                                "inline-flex items-center rounded-full border px-3 py-0.5 text-xs font-bold",
                                theme.badge
                              )}
                            >
                              {course.level}
                            </span>
                            <span className="text-xs font-bold uppercase tracking-wider text-slate-400">
                              {course.language_code}
                            </span>
                          </div>

                          {course.is_enrolled && (
                            <span className="inline-flex items-center gap-1 rounded-full bg-emerald-50 border border-emerald-200 px-2.5 py-0.5 text-xs font-bold text-emerald-800">
                              <CheckCircle2 className="w-3.5 h-3.5" aria-hidden="true" />
                              <span>Matriculado • {course.progress_percent}%</span>
                            </span>
                          )}
                        </div>

                        <div className="space-y-2">
                          <h2 className="text-xl font-black text-slate-900 tracking-tight group-hover:text-indigo-700 transition-colors">
                            {course.title}
                          </h2>
                          <p className="text-sm text-slate-600 leading-relaxed">
                            {course.description}
                          </p>
                        </div>

                        {course.objectives && (
                          <div className="rounded-2xl bg-slate-50 border border-slate-100 p-3.5">
                            <p className="text-[11px] font-bold uppercase tracking-wider text-slate-500 mb-1">
                              O que você vai aprender
                            </p>
                            <p className="text-xs text-slate-700 leading-relaxed line-clamp-3">
                              {course.objectives}
                            </p>
                          </div>
                        )}
                      </div>

                      <div className="space-y-3 pt-4 border-t border-slate-100">
                        {course.is_enrolled && (
                          <div className="space-y-1">
                            <div className="flex justify-between text-[11px] font-bold text-slate-500">
                              <span>Progresso no curso</span>
                              <span className="text-indigo-700">{course.progress_percent}%</span>
                            </div>
                            <div className="h-2 w-full rounded-full bg-slate-100 overflow-hidden">
                              <div
                                className="h-full rounded-full bg-indigo-600 transition-all duration-300"
                                style={{ width: `${Math.max(4, course.progress_percent)}%` }}
                              />
                            </div>
                          </div>
                        )}

                        <div className="flex items-center justify-between gap-3">
                          <span className="text-xs font-semibold text-slate-500 inline-flex items-center gap-1.5">
                            <BookOpen className="w-4 h-4 text-slate-400" aria-hidden="true" />
                            <span>{formatModality(course.modality)}</span>
                          </span>

                          <Link
                            href={`/courses/${course.slug}`}
                            className={cn(
                              buttonVariants({
                                variant: course.is_enrolled ? "default" : "default",
                                size: "sm",
                              }),
                              "gap-1.5 rounded-xl px-4 font-bold"
                            )}
                          >
                            <span>{course.is_enrolled ? "Continuar curso" : "Explorar curso"}</span>
                            <ArrowRight className="w-4 h-4" aria-hidden="true" />
                          </Link>
                        </div>
                      </div>
                    </div>
                  </article>
                );
              })}
            </div>

            {pagination && pagination.total_pages > 1 && (
              <div className="flex items-center justify-between pt-4">
                <Button
                  variant="outline"
                  size="sm"
                  disabled={page <= 1}
                  onClick={() => setPage((p) => Math.max(1, p - 1))}
                >
                  Anterior
                </Button>
                <span className="text-xs font-semibold text-slate-600">
                  Página {pagination.page} de {pagination.total_pages}
                </span>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={page >= pagination.total_pages}
                  onClick={() => setPage((p) => p + 1)}
                >
                  Próxima
                </Button>
              </div>
            )}
          </>
        )}
      </main>
    </div>
  );
}
