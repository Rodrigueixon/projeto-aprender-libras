"use client";

import React, { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import {
  ArrowRight,
  BookOpen,
  CheckCircle2,
  Compass,
  Lock,
  Play,
  RotateCcw,
  Sparkles,
} from "lucide-react";
import { AppShell } from "@/components/layout/AppShell";
import { buttonVariants } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { EmptyState, ErrorState, LoadingState } from "@/components/common/StateFeedback";
import { cn } from "@/lib/utils";
import { coursesApi, reviewsApi } from "@/services/api";
import type { Course, UnitWithLessons } from "@/types/api.types";

function getLevelBadgeClass(level: string): string {
  const normalized = level.toLowerCase();
  if (normalized.includes("básico") || normalized.includes("basico")) {
    return "bg-emerald-50 text-emerald-800 border-emerald-200";
  }
  if (normalized.includes("intermedi")) {
    return "bg-indigo-50 text-indigo-800 border-indigo-200";
  }
  if (normalized.includes("avanç") || normalized.includes("avanc")) {
    return "bg-violet-50 text-violet-800 border-violet-200";
  }
  return "bg-amber-50 text-amber-800 border-amber-200";
}

export default function LearnPage() {
  const [courses, setCourses] = useState<Course[]>([]);
  const [selectedCourseId, setSelectedCourseId] = useState<string>("");
  const [units, setUnits] = useState<UnitWithLessons[]>([]);
  const [dueReviews, setDueReviews] = useState<number>(0);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const loadData = useCallback(async (preferredCourseId?: string) => {
    setIsLoading(true);
    setError(null);
    try {
      const [coursesRes, dueRes] = await Promise.all([
        coursesApi.list({ page_size: 20 }),
        reviewsApi.listDue({ page: 1, page_size: 1 }).catch(() => null),
      ]);

      setCourses(coursesRes.items);
      setDueReviews(dueRes?.pagination.total ?? 0);

      const chosen =
        coursesRes.items.find((c) => c.id === preferredCourseId) ||
        coursesRes.items.find((c) => c.is_enrolled) ||
        coursesRes.items[0];

      if (chosen) {
        setSelectedCourseId(chosen.id);
        const unitsRes = await coursesApi.listUnits(chosen.id);
        setUnits(unitsRes.items);
      } else {
        setSelectedCourseId("");
        setUnits([]);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Erro ao carregar trilha de aprendizagem.");
    } finally {
      setIsLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadData();
  }, [loadData]);

  const activeCourse = courses.find((c) => c.id === selectedCourseId);
  const allLessons = units.flatMap((u) => u.lessons);
  const nextRecommendedLesson =
    allLessons.find((l) => l.status === "in_progress") ||
    allLessons.find((l) => l.status === "available");
  const completedLessonsCount = allLessons.filter((l) => l.status === "completed").length;
  const availableLessonsCount = allLessons.filter(
    (l) => l.status === "available" || l.status === "in_progress"
  ).length;
  const lockedLessonsCount = allLessons.filter((l) => l.status === "locked").length;

  return (
    <AppShell>
      <div className="max-w-4xl mx-auto space-y-8">
        <section className="rounded-3xl bg-white border border-slate-200/90 p-6 sm:p-7 shadow-sm space-y-5">
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div>
              <div className="inline-flex items-center gap-1.5 text-xs font-bold uppercase tracking-wider text-indigo-700 mb-1">
                <Compass className="w-3.5 h-3.5" aria-hidden="true" />
                <span>Sua jornada em Libras</span>
              </div>
              <h1 className="text-2xl sm:text-3xl font-black text-slate-900 tracking-tight">
                Trilha de Aprendizagem
              </h1>
            </div>

            <Link
              href="/courses"
              className={cn(
                buttonVariants({ variant: "outline", size: "sm" }),
                "gap-1.5 self-start sm:self-auto rounded-xl"
              )}
            >
              <BookOpen className="w-4 h-4" aria-hidden="true" />
              <span>Catálogo completo</span>
            </Link>
          </div>

          {courses.length > 0 && (
            <div className="space-y-2.5">
              <p className="text-xs font-bold uppercase tracking-wider text-slate-500">
                Selecione o curso da trilha ({courses.length} disponíveis)
              </p>
              <div
                className="grid grid-cols-1 sm:grid-cols-2 gap-3"
                role="group"
                aria-label="Cursos disponíveis para a trilha"
              >
                {courses.map((course) => {
                  const isSelected = course.id === selectedCourseId;
                  return (
                    <button
                      key={course.id}
                      type="button"
                      aria-pressed={isSelected}
                      onClick={() => void loadData(course.id)}
                      className={cn(
                        "text-left rounded-2xl border p-4 transition-all duration-150 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-600 focus-visible:ring-offset-2",
                        isSelected
                          ? "border-indigo-600 bg-indigo-50/60 shadow-sm ring-1 ring-indigo-600/20"
                          : "border-slate-200 bg-slate-50/50 hover:bg-white hover:border-slate-300 hover:-translate-y-0.5"
                      )}
                    >
                      <div className="flex items-center justify-between gap-2 mb-2">
                        <span
                          className={cn(
                            "inline-flex items-center rounded-full border px-2.5 py-0.5 text-[11px] font-bold",
                            getLevelBadgeClass(course.level)
                          )}
                        >
                          {course.level}
                        </span>
                        {course.is_enrolled ? (
                          <span className="inline-flex items-center gap-1 text-[11px] font-bold text-emerald-700">
                            <CheckCircle2 className="w-3.5 h-3.5" aria-hidden="true" />
                            <span>{course.progress_percent}% concluído</span>
                          </span>
                        ) : (
                          <span className="text-[11px] font-semibold text-slate-500">
                            Não matriculado
                          </span>
                        )}
                      </div>

                      <h2 className="text-sm font-bold text-slate-900 leading-snug line-clamp-2">
                        {course.title}
                      </h2>

                      {course.is_enrolled && (
                        <div className="mt-3 h-1.5 w-full rounded-full bg-slate-200 overflow-hidden">
                          <div
                            className="h-full rounded-full bg-indigo-600 transition-all duration-300"
                            style={{ width: `${Math.max(4, course.progress_percent)}%` }}
                          />
                        </div>
                      )}
                    </button>
                  );
                })}
              </div>
            </div>
          )}
        </section>

        {dueReviews > 0 && (
          <div className="p-4 rounded-2xl bg-indigo-50 border border-indigo-200 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <div className="flex items-center gap-3">
              <RotateCcw className="w-5 h-5 text-indigo-700 shrink-0" aria-hidden="true" />
              <p className="text-sm font-semibold text-indigo-950">
                Você tem {dueReviews}{" "}
                {dueReviews === 1 ? "sinal pendente" : "sinais pendentes"} para revisão espaçada.
              </p>
            </div>
            <Link href="/review" className={buttonVariants({ variant: "default", size: "sm" })}>
              Revisar agora
            </Link>
          </div>
        )}

        {isLoading ? (
          <LoadingState message="Carregando sua trilha..." />
        ) : error ? (
          <ErrorState message={error} onRetry={() => void loadData(selectedCourseId)} />
        ) : !activeCourse ? (
          <EmptyState
            title="Nenhum curso disponível"
            description="Explore o catálogo para escolher um curso publicado e iniciar seus estudos."
            action={
              <Link href="/courses" className={buttonVariants({ variant: "default" })}>
                Explorar catálogo de cursos
              </Link>
            }
          />
        ) : !activeCourse.is_enrolled ? (
          <div className="rounded-3xl border border-indigo-200 bg-gradient-to-br from-white to-indigo-50/70 p-8 text-center space-y-4 shadow-sm">
            <div className="w-12 h-12 rounded-2xl bg-indigo-100 text-indigo-700 flex items-center justify-center mx-auto">
              <Sparkles className="w-6 h-6" aria-hidden="true" />
            </div>
            <div className="space-y-1.5 max-w-lg mx-auto">
              <h2 className="text-xl font-black text-slate-900">{activeCourse.title}</h2>
              <p className="text-sm text-slate-600 leading-relaxed">
                {activeCourse.description}
              </p>
            </div>
            <div className="pt-2">
              <Link
                href={`/courses/${activeCourse.slug}`}
                className={cn(buttonVariants({ variant: "default" }), "gap-2 rounded-xl px-6")}
              >
                <span>Ver ementa e matricular-se</span>
                <ArrowRight className="w-4 h-4" aria-hidden="true" />
              </Link>
            </div>
          </div>
        ) : units.length === 0 ? (
          <EmptyState
            title="Nenhuma unidade publicada neste curso"
            description="As unidades deste curso ainda estão em preparação ou validação linguística."
          />
        ) : (
          <div className="space-y-6">
            <div className="grid grid-cols-3 gap-3">
              <div className="rounded-2xl border border-slate-200 bg-white p-4 text-center shadow-sm">
                <p className="text-xs font-bold text-slate-500">Disponíveis</p>
                <p className="text-xl font-black text-indigo-700 mt-0.5">
                  {availableLessonsCount}
                </p>
              </div>
              <div className="rounded-2xl border border-slate-200 bg-white p-4 text-center shadow-sm">
                <p className="text-xs font-bold text-slate-500">Concluídas</p>
                <p className="text-xl font-black text-emerald-700 mt-0.5">
                  {completedLessonsCount}
                </p>
              </div>
              <div className="rounded-2xl border border-slate-200 bg-white p-4 text-center shadow-sm">
                <p className="text-xs font-bold text-slate-500">Pendentes</p>
                <p className="text-xl font-black text-slate-600 mt-0.5">
                  {lockedLessonsCount}
                </p>
              </div>
            </div>

            {nextRecommendedLesson && (
              <section
                aria-label="Próxima atividade recomendada"
                className="rounded-3xl bg-gradient-to-r from-indigo-700 to-indigo-600 text-white p-6 flex flex-col sm:flex-row sm:items-center justify-between gap-4 shadow-md"
              >
                <div>
                  <p className="text-xs font-bold uppercase tracking-wider text-indigo-100">
                    Continuar de onde parou
                  </p>
                  <h2 className="text-lg font-extrabold mt-1">
                    {nextRecommendedLesson.title}
                  </h2>
                  <p className="text-xs text-indigo-100 mt-1">
                    Duração estimada: {nextRecommendedLesson.estimated_minutes} min
                  </p>
                </div>
                <Link
                  href={`/lesson/${nextRecommendedLesson.id}`}
                  className={cn(
                    buttonVariants({ variant: "secondary", size: "default" }),
                    "bg-white text-indigo-700 hover:bg-indigo-50 gap-2 shrink-0 rounded-xl font-bold"
                  )}
                >
                  <Play className="w-4 h-4" aria-hidden="true" />
                  <span>
                    {nextRecommendedLesson.status === "in_progress" ? "Retomar lição" : "Iniciar lição"}
                  </span>
                </Link>
              </section>
            )}

            {units.map((unit) => (
              <section
                key={unit.id}
                className="rounded-3xl border border-slate-200 bg-white p-6 space-y-5 shadow-sm"
              >
                <div className="border-b border-slate-100 pb-4">
                  <Badge variant="secondary" className="mb-2">
                    Unidade {unit.display_order}
                  </Badge>
                  <h2 className="text-lg font-extrabold text-slate-900">{unit.title}</h2>
                  <p className="text-sm text-slate-600 mt-1">{unit.description}</p>
                </div>

                <div className="space-y-3">
                  {unit.lessons.map((lesson) => {
                    const isLocked = lesson.status === "locked";
                    const isCompleted = lesson.status === "completed";
                    const isInProgress = lesson.status === "in_progress";

                    return (
                      <div
                        key={lesson.id}
                        className={cn(
                          "rounded-2xl border p-4 flex items-center justify-between gap-4 transition-colors",
                          isLocked
                            ? "bg-slate-50 border-slate-200 opacity-70"
                            : isCompleted
                            ? "bg-emerald-50/40 border-emerald-200"
                            : "bg-indigo-50/30 border-indigo-200"
                        )}
                      >
                        <div className="min-w-0">
                          <div className="flex items-center gap-2">
                            <span className="text-xs font-bold text-slate-500">
                              Lição {lesson.display_order}
                            </span>
                            {isCompleted && (
                              <Badge variant="success" className="gap-1">
                                <CheckCircle2 className="w-3 h-3" aria-hidden="true" />
                                <span>Concluída ({lesson.best_score_percent}%)</span>
                              </Badge>
                            )}
                            {isInProgress && (
                              <Badge variant="default">Em andamento</Badge>
                            )}
                          </div>
                          <h3 className="text-base font-bold text-slate-900 mt-0.5">
                            {lesson.title}
                          </h3>
                          <p className="text-xs text-slate-600 mt-0.5">
                            {lesson.estimated_minutes} min • {lesson.description}
                          </p>
                        </div>

                        {isLocked ? (
                          <span
                            className="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-500 px-3 py-2"
                            aria-label="Lição bloqueada"
                          >
                            <Lock className="w-4 h-4" aria-hidden="true" />
                            <span>Bloqueada</span>
                          </span>
                        ) : (
                          <Link
                            href={`/lesson/${lesson.id}`}
                            className={cn(
                              buttonVariants({
                                variant: isCompleted ? "outline" : "default",
                                size: "sm",
                              }),
                              "gap-1.5 shrink-0 rounded-xl"
                            )}
                          >
                            <Play className="w-4 h-4" aria-hidden="true" />
                            <span>
                              {isCompleted ? "Revisar" : isInProgress ? "Continuar" : "Iniciar"}
                            </span>
                          </Link>
                        )}
                      </div>
                    );
                  })}
                </div>
              </section>
            ))}
          </div>
        )}
      </div>
    </AppShell>
  );
}
