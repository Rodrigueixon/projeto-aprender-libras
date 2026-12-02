"use client";

import React, { useCallback, useEffect, useState } from "react";
import { BookCheck, Calendar, CheckCircle2, RotateCcw, Target } from "lucide-react";
import { AppShell } from "@/components/layout/AppShell";
import { Progress } from "@/components/ui/progress";
import { Badge } from "@/components/ui/badge";
import { EmptyState, ErrorState, LoadingState } from "@/components/common/StateFeedback";
import { progressApi } from "@/services/api";
import type { AttemptHistoryItem, ProgressSummary } from "@/types/api.types";

export default function ProgressPage() {
  const [summary, setSummary] = useState<ProgressSummary | null>(null);
  const [history, setHistory] = useState<AttemptHistoryItem[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const loadProgress = useCallback(async () => {
    setIsLoading(true);
    setError(null);
    try {
      const [s, h] = await Promise.all([
        progressApi.getSummary(),
        progressApi.getHistory({ page: 1, page_size: 10 }),
      ]);
      setSummary(s);
      setHistory(h.items);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Erro ao carregar progresso.");
    } finally {
      setIsLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadProgress();
  }, [loadProgress]);

  return (
    <AppShell>
      <div className="space-y-8">
        <div>
          <h1 className="text-2xl sm:text-3xl font-black text-slate-900 tracking-tight">
            Progresso e Domínio
          </h1>
          <p className="text-sm text-slate-600 mt-1">
            Acompanhe sua evolução real em lições, competências e sinais dominados.
          </p>
        </div>

        {isLoading ? (
          <LoadingState message="Carregando métricas de domínio..." />
        ) : error || !summary ? (
          <ErrorState
            message={error || "Não foi possível obter seu progresso."}
            onRetry={() => void loadProgress()}
          />
        ) : (
          <>
            <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
              <div className="p-5 rounded-2xl bg-white border border-slate-200 space-y-2">
                <CheckCircle2 className="w-5 h-5 text-emerald-600" aria-hidden="true" />
                <span className="text-xs font-bold uppercase text-slate-500 block">
                  Lições concluídas
                </span>
                <p className="text-2xl font-black text-slate-900">{summary.completed_lessons}</p>
              </div>

              <div className="p-5 rounded-2xl bg-white border border-slate-200 space-y-2">
                <BookCheck className="w-5 h-5 text-indigo-600" aria-hidden="true" />
                <span className="text-xs font-bold uppercase text-slate-500 block">
                  Sinais dominados
                </span>
                <p className="text-2xl font-black text-slate-900">
                  {summary.mastered_items}
                  <span className="text-xs font-semibold text-slate-500 ml-1">
                    ({summary.learning_items} em revisão)
                  </span>
                </p>
              </div>

              <div className="p-5 rounded-2xl bg-white border border-slate-200 space-y-2">
                <Target className="w-5 h-5 text-slate-700" aria-hidden="true" />
                <span className="text-xs font-bold uppercase text-slate-500 block">
                  Precisão recente
                </span>
                <p className="text-2xl font-black text-slate-900">
                  {summary.recent_accuracy_percent}%
                </p>
              </div>

              <div className="p-5 rounded-2xl bg-white border border-slate-200 space-y-2">
                <RotateCcw className="w-5 h-5 text-amber-600" aria-hidden="true" />
                <span className="text-xs font-bold uppercase text-slate-500 block">
                  Revisões pendentes
                </span>
                <p className="text-2xl font-black text-slate-900">{summary.due_reviews_count}</p>
              </div>
            </div>

            <section className="rounded-2xl bg-white border border-slate-200 p-6 space-y-4">
              <h2 className="text-lg font-bold text-slate-900">
                Domínio por Unidade
              </h2>
              {summary.competencies.length === 0 ? (
                <EmptyState
                  title="Nenhuma unidade iniciada"
                  description="Conclua lições na trilha para acompanhar o domínio de cada unidade."
                />
              ) : (
                <div className="space-y-4">
                  {summary.competencies.map((comp) => (
                    <div key={comp.unit_id} className="space-y-1.5">
                      <div className="flex items-center justify-between text-sm">
                        <span className="font-bold text-slate-900">{comp.unit_title}</span>
                        <span className="text-xs font-semibold text-slate-600">
                          {comp.mastered_items_count}/{comp.total_items_count} lições ({comp.mastery_percent}%)
                        </span>
                      </div>
                      <Progress value={comp.mastery_percent} className="h-2.5" />
                    </div>
                  ))}
                </div>
              )}
            </section>

            <section className="rounded-2xl bg-white border border-slate-200 p-6 space-y-4">
              <h2 className="text-lg font-bold text-slate-900 flex items-center gap-2">
                <Calendar className="w-5 h-5 text-indigo-600" aria-hidden="true" />
                <span>Dias Ativos Recentes</span>
              </h2>
              {summary.recent_study_days.length === 0 ? (
                <p className="text-sm text-slate-600">
                  Nenhuma sessão concluída nos últimos 14 dias.
                </p>
              ) : (
                <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
                  {summary.recent_study_days.map((day) => (
                    <div key={day.date} className="p-3 rounded-xl bg-slate-50 border border-slate-200 text-xs">
                      <span className="font-bold text-slate-900 block">{day.date}</span>
                      <span className="text-slate-600">
                        {day.lessons_completed} lição(ões) • {day.reviews_completed} revisão(ões)
                      </span>
                    </div>
                  ))}
                </div>
              )}
            </section>

            {history.length > 0 && (
              <section className="rounded-2xl bg-white border border-slate-200 p-6 space-y-3">
                <h2 className="text-lg font-bold text-slate-900">
                  Últimas Tentativas Registradas
                </h2>
                <div className="divide-y divide-slate-100">
                  {history.map((item) => (
                    <div key={item.id} className="py-2.5 flex items-center justify-between text-sm">
                      <span className="text-slate-700 font-medium">
                        {new Date(item.created_at).toLocaleString("pt-BR")}
                      </span>
                      <Badge variant={item.is_correct ? "success" : "destructive"}>
                        {item.is_correct ? "Correta" : "Incorreta"}
                      </Badge>
                    </div>
                  ))}
                </div>
              </section>
            )}
          </>
        )}
      </div>
    </AppShell>
  );
}
