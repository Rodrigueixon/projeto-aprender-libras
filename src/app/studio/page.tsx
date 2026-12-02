"use client";

import React, { useCallback, useEffect, useState } from "react";
import { Archive, CheckCircle2, History, Plus, Send, ShieldAlert, Upload } from "lucide-react";
import { AppShell } from "@/components/layout/AppShell";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { EmptyState, ErrorState, LoadingState } from "@/components/common/StateFeedback";
import { useSession } from "@/features/auth/SessionProvider";
import { contentApi } from "@/services/api";
import type { PublicationHistoryItem, StudioCourseItem } from "@/types/api.types";

export default function StudioPage() {
  const { me, isLoading: sessionLoading } = useSession();
  const [courses, setCourses] = useState<StudioCourseItem[]>([]);
  const [history, setHistory] = useState<PublicationHistoryItem[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<string | null>(null);

  // Formulário de novo curso
  const [slug, setSlug] = useState("");
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [languageCode, setLanguageCode] = useState("libras");
  const [level, setLevel] = useState("A1");

  const canManage = me?.role === "instructor" || me?.role === "admin";
  const isAdmin = me?.role === "admin";

  const loadStudio = useCallback(async () => {
    if (!canManage) {
      setIsLoading(false);
      return;
    }
    setIsLoading(true);
    setError(null);
    try {
      const [cRes, hRes] = await Promise.all([
        contentApi.listCourses({ page: 1, page_size: 50 }),
        contentApi.listHistory({ page: 1, page_size: 15 }),
      ]);
      setCourses(cRes.items);
      setHistory(hRes.items);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Erro ao carregar gestão de conteúdo.");
    } finally {
      setIsLoading(false);
    }
  }, [canManage]);

  useEffect(() => {
    if (!sessionLoading) {
      void loadStudio();
    }
  }, [sessionLoading, loadStudio]);

  const handleCreateCourse = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setFeedback(null);
    try {
      await contentApi.createCourse({
        slug,
        title,
        description,
        language_code: languageCode,
        level,
      });
      setSlug("");
      setTitle("");
      setDescription("");
      setFeedback("Curso criado em rascunho. Submeta à revisão após concluir as unidades e validação.");
      await loadStudio();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Não foi possível criar o curso.");
    }
  };

  const handleTransition = async (
    courseId: string,
    action: "submit" | "validate" | "publish" | "archive"
  ) => {
    setError(null);
    setFeedback(null);
    try {
      if (action === "submit") {
        await contentApi.submitReview("course", courseId, "Submetido via Estúdio");
        setFeedback("Curso enviado para revisão (em_revisao).");
      } else if (action === "validate") {
        await contentApi.validate("course", courseId, {
          approved: true,
          validated_by: me?.profile.display_name || "Administrador",
          notes: "Validado via painel editorial",
        });
        setFeedback("Curso validado (validado). Pronto para publicação.");
      } else if (action === "publish") {
        await contentApi.publish("course", courseId, "Publicado no catálogo oficial");
        setFeedback("Curso publicado com sucesso.");
      } else {
        await contentApi.archive("course", courseId, "Arquivado via Estúdio");
        setFeedback("Curso arquivado.");
      }
      await loadStudio();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Transição editorial não permitida.");
    }
  };

  return (
    <AppShell>
      <div className="space-y-8">
        <div>
          <h1 className="text-2xl sm:text-3xl font-black text-slate-900 tracking-tight">
            Gestão de Conteúdo
          </h1>
          <p className="text-sm text-slate-600 mt-1">
            Crie, revise, valide e publique cursos seguindo o fluxo editorial rascunho, em revisão, validado, publicado e arquivado.
          </p>
        </div>

        {sessionLoading || isLoading ? (
          <LoadingState message="Carregando estúdio editorial..." />
        ) : !canManage ? (
          <div className="rounded-2xl border border-amber-200 bg-amber-50 p-6 flex items-start gap-3 text-amber-950">
            <ShieldAlert className="w-5 h-5 text-amber-700 shrink-0 mt-0.5" aria-hidden="true" />
            <div>
              <h2 className="font-bold text-base">Acesso restrito a instrutores e administradores</h2>
              <p className="text-sm mt-1">
                Sua conta possui papel de estudante. Solicite autorização administrativa para gerenciar conteúdos educacionais.
              </p>
            </div>
          </div>
        ) : (
          <>
            {error && <ErrorState message={error} onRetry={() => void loadStudio()} />}

            {feedback && (
              <div
                role="status"
                className="rounded-xl border border-emerald-200 bg-emerald-50 p-3.5 text-sm font-semibold text-emerald-900 flex items-center gap-2"
              >
                <CheckCircle2 className="w-4 h-4 text-emerald-600" aria-hidden="true" />
                <span>{feedback}</span>
              </div>
            )}

            <section className="rounded-2xl border border-slate-200 bg-white p-6 space-y-4">
              <h2 className="text-lg font-bold text-slate-900 flex items-center gap-2">
                <Plus className="w-5 h-5 text-indigo-600" aria-hidden="true" />
                <span>Criar Novo Curso (Rascunho)</span>
              </h2>

              <form onSubmit={handleCreateCourse} className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div>
                  <label htmlFor="course-slug" className="block text-xs font-bold uppercase text-slate-600">
                    Slug único
                  </label>
                  <input
                    id="course-slug"
                    type="text"
                    required
                    value={slug}
                    onChange={(e) => setSlug(e.target.value)}
                    placeholder="libras-intermediario-a2"
                    className="mt-1 w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm"
                  />
                </div>
                <div>
                  <label htmlFor="course-title" className="block text-xs font-bold uppercase text-slate-600">
                    Título do curso
                  </label>
                  <input
                    id="course-title"
                    type="text"
                    required
                    value={title}
                    onChange={(e) => setTitle(e.target.value)}
                    placeholder="Libras Intermediário"
                    className="mt-1 w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm"
                  />
                </div>
                <div>
                  <label htmlFor="course-lang" className="block text-xs font-bold uppercase text-slate-600">
                    Código do idioma / área
                  </label>
                  <input
                    id="course-lang"
                    type="text"
                    required
                    value={languageCode}
                    onChange={(e) => setLanguageCode(e.target.value)}
                    className="mt-1 w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm"
                  />
                </div>
                <div>
                  <label htmlFor="course-level" className="block text-xs font-bold uppercase text-slate-600">
                    Nível
                  </label>
                  <input
                    id="course-level"
                    type="text"
                    required
                    value={level}
                    onChange={(e) => setLevel(e.target.value)}
                    className="mt-1 w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm"
                  />
                </div>
                <div className="sm:col-span-2">
                  <label htmlFor="course-desc" className="block text-xs font-bold uppercase text-slate-600">
                    Descrição e objetivos
                  </label>
                  <textarea
                    id="course-desc"
                    rows={2}
                    required
                    value={description}
                    onChange={(e) => setDescription(e.target.value)}
                    className="mt-1 w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm"
                  />
                </div>
                <div className="sm:col-span-2">
                  <Button type="submit" variant="default" size="sm">
                    Criar curso em rascunho
                  </Button>
                </div>
              </form>
            </section>

            <section className="rounded-2xl border border-slate-200 bg-white p-6 space-y-4">
              <h2 className="text-lg font-bold text-slate-900">
                Cursos Autorizados ({courses.length})
              </h2>

              {courses.length === 0 ? (
                <EmptyState
                  title="Nenhum curso autorizado"
                  description="Crie um novo curso acima ou solicite vínculo a um curso existente."
                />
              ) : (
                <div className="space-y-3">
                  {courses.map((course) => (
                    <div
                      key={course.id}
                      className="p-4 rounded-xl border border-slate-200 bg-slate-50 flex flex-col lg:flex-row lg:items-center justify-between gap-4"
                    >
                      <div className="space-y-1">
                        <div className="flex flex-wrap items-center gap-2">
                          <h3 className="font-bold text-slate-900">{course.title}</h3>
                          <Badge variant="secondary" className="uppercase">
                            {course.language_code} • {course.level}
                          </Badge>
                          <Badge
                            variant={
                              course.content_status === "publicado"
                                ? "success"
                                : course.content_status === "arquivado"
                                ? "destructive"
                                : "warning"
                            }
                          >
                            {course.content_status}
                          </Badge>
                        </div>
                        <p className="text-xs text-slate-600">{course.description}</p>
                      </div>

                      <div className="flex flex-wrap items-center gap-2 shrink-0">
                        {course.content_status === "rascunho" && (
                          <Button
                            size="sm"
                            variant="outline"
                            onClick={() => void handleTransition(course.id, "submit")}
                            className="gap-1.5"
                          >
                            <Send className="w-3.5 h-3.5" aria-hidden="true" />
                            <span>Submeter à revisão</span>
                          </Button>
                        )}
                        {course.content_status === "em_revisao" && isAdmin && (
                          <Button
                            size="sm"
                            variant="default"
                            onClick={() => void handleTransition(course.id, "validate")}
                            className="gap-1.5"
                          >
                            <CheckCircle2 className="w-3.5 h-3.5" aria-hidden="true" />
                            <span>Aprovar validação</span>
                          </Button>
                        )}
                        {course.content_status === "validado" && (
                          <Button
                            size="sm"
                            variant="3d-success"
                            onClick={() => void handleTransition(course.id, "publish")}
                            className="gap-1.5"
                          >
                            <Upload className="w-3.5 h-3.5" aria-hidden="true" />
                            <span>Publicar</span>
                          </Button>
                        )}
                        {course.content_status !== "arquivado" && (
                          <Button
                            size="sm"
                            variant="ghost"
                            onClick={() => void handleTransition(course.id, "archive")}
                            className="gap-1.5 text-slate-600"
                          >
                            <Archive className="w-3.5 h-3.5" aria-hidden="true" />
                            <span>Arquivar</span>
                          </Button>
                        )}
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </section>

            <section className="rounded-2xl border border-slate-200 bg-white p-6 space-y-3">
              <h2 className="text-lg font-bold text-slate-900 flex items-center gap-2">
                <History className="w-5 h-5 text-indigo-600" aria-hidden="true" />
                <span>Histórico Editorial e Rastreabilidade</span>
              </h2>
              {history.length === 0 ? (
                <p className="text-sm text-slate-600">Nenhuma transição editorial registrada.</p>
              ) : (
                <div className="divide-y divide-slate-100 text-sm">
                  {history.map((item) => (
                    <div key={item.id} className="py-2.5 flex flex-wrap items-center justify-between gap-2">
                      <div>
                        <span className="font-bold text-slate-900">{item.entity_type}</span>{" "}
                        <span className="text-slate-600">
                          {item.from_status} para {item.to_status}
                        </span>
                        {item.notes && (
                          <span className="text-xs text-slate-500 block">{item.notes}</span>
                        )}
                      </div>
                      <span className="text-xs text-slate-500">
                        {new Date(item.created_at).toLocaleString("pt-BR")}
                      </span>
                    </div>
                  ))}
                </div>
              )}
            </section>
          </>
        )}
      </div>
    </AppShell>
  );
}
