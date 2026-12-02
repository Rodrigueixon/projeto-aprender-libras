"use client";

import React, { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { ArrowLeft, CheckCircle2, Layers } from "lucide-react";
import { Header } from "@/components/common/Header";
import { Button, buttonVariants } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { ErrorState, LoadingState } from "@/components/common/StateFeedback";
import { coursesApi } from "@/services/api";
import { useSession } from "@/features/auth/SessionProvider";
import type { Course, UnitWithLessons } from "@/types/api.types";

export default function CourseDetailPage() {
  const params = useParams();
  const router = useRouter();
  const { isAuthenticated } = useSession();
  const slug = String(params?.slug || "");

  const [course, setCourse] = useState<Course | null>(null);
  const [units, setUnits] = useState<UnitWithLessons[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [isEnrolling, setIsEnrolling] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const loadDetail = useCallback(async () => {
    setIsLoading(true);
    setError(null);
    try {
      const c = await coursesApi.getBySlugOrId(slug);
      setCourse(c);
      const u = await coursesApi.listUnits(c.id);
      setUnits(u.items);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Erro ao carregar curso.");
    } finally {
      setIsLoading(false);
    }
  }, [slug]);

  useEffect(() => {
    if (slug) void loadDetail();
  }, [slug, loadDetail]);

  const handleEnroll = async () => {
    if (!course) return;
    if (!isAuthenticated) {
      router.push(`/login?next=/courses/${course.slug}`);
      return;
    }

    setIsEnrolling(true);
    setError(null);
    try {
      await coursesApi.enroll(course.id);
      router.push("/learn");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Não foi possível realizar matrícula.");
    } finally {
      setIsEnrolling(false);
    }
  };

  return (
    <div className="min-h-screen bg-slate-50 flex flex-col">
      <Header />

      <main id="main-content" className="flex-1 max-w-4xl mx-auto w-full px-6 py-10 space-y-8">
        <Link
          href="/courses"
          className="inline-flex items-center gap-1.5 text-sm font-semibold text-slate-600 hover:text-indigo-700"
        >
          <ArrowLeft className="w-4 h-4" aria-hidden="true" />
          <span>Voltar ao catálogo</span>
        </Link>

        {isLoading ? (
          <LoadingState message="Carregando detalhes do curso..." />
        ) : error || !course ? (
          <ErrorState
            message={error || "Curso não encontrado."}
            onRetry={() => void loadDetail()}
          />
        ) : (
          <>
            <section className="rounded-2xl border border-slate-200 bg-white p-6 sm:p-8 space-y-5">
              <div className="flex flex-wrap items-center gap-2">
                <Badge variant="secondary" className="uppercase">
                  {course.language_code} • {course.level}
                </Badge>
                {course.is_enrolled && (
                  <Badge variant="success" className="gap-1">
                    <CheckCircle2 className="w-3.5 h-3.5" aria-hidden="true" />
                    <span>Matriculado</span>
                  </Badge>
                )}
              </div>

              <h1 className="text-3xl font-black text-slate-900 tracking-tight">
                {course.title}
              </h1>
              <p className="text-base text-slate-600 leading-relaxed">
                {course.description}
              </p>

              {course.objectives && (
                <div className="pt-2">
                  <h2 className="text-sm font-bold text-slate-900 uppercase tracking-wider">
                    Objetivos de Aprendizagem
                  </h2>
                  <p className="text-sm text-slate-600 mt-1">{course.objectives}</p>
                </div>
              )}

              <div className="pt-4">
                {course.is_enrolled ? (
                  <Link href="/learn" className={buttonVariants({ variant: "default", size: "lg" })}>
                    Ir para a trilha de aprendizagem
                  </Link>
                ) : (
                  <Button
                    variant="default"
                    size="lg"
                    disabled={isEnrolling}
                    onClick={() => void handleEnroll()}
                  >
                    {isEnrolling ? "Realizando matrícula..." : "Matricular-se neste curso"}
                  </Button>
                )}
              </div>
            </section>

            <section className="space-y-4">
              <h2 className="text-xl font-bold text-slate-900 flex items-center gap-2">
                <Layers className="w-5 h-5 text-indigo-600" aria-hidden="true" />
                <span>Unidades do Curso ({units.length})</span>
              </h2>

              <div className="space-y-3">
                {units.map((unit) => (
                  <div
                    key={unit.id}
                    className="rounded-2xl border border-slate-200 bg-white p-5 space-y-2"
                  >
                    <span className="text-xs font-bold uppercase text-indigo-700">
                      Unidade {unit.display_order}
                    </span>
                    <h3 className="text-lg font-bold text-slate-900">{unit.title}</h3>
                    <p className="text-sm text-slate-600">{unit.description}</p>
                    <p className="text-xs font-semibold text-slate-500 pt-1">
                      {unit.lessons.length} lições • Domínio mínimo: {unit.min_mastery_percent}%
                    </p>
                  </div>
                ))}
              </div>
            </section>
          </>
        )}
      </main>
    </div>
  );
}
