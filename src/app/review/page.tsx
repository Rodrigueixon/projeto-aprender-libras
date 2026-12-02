"use client";

import React, { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { CheckCircle2, Eye } from "lucide-react";
import { AppShell } from "@/components/layout/AppShell";
import { Button, buttonVariants } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { cn } from "@/lib/utils";
import { SignVideoPlayer } from "@/components/common/SignVideoPlayer";
import { EmptyState, ErrorState, LoadingState } from "@/components/common/StateFeedback";
import { dictionaryApi, reviewsApi } from "@/services/api";
import type { DictionaryEntry, DueReviewItem } from "@/types/api.types";

export default function ReviewPage() {
  const [queue, setQueue] = useState<DueReviewItem[]>([]);
  const [detail, setDetail] = useState<DictionaryEntry | null>(null);
  const [revealed, setRevealed] = useState(false);
  const [isLoading, setIsLoading] = useState(true);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const loadDue = useCallback(async () => {
    setIsLoading(true);
    setError(null);
    setRevealed(false);
    try {
      const res = await reviewsApi.listDue({ page: 1, page_size: 20 });
      setQueue(res.items);
      if (res.items.length > 0) {
        const entry = await dictionaryApi.getDetail(res.items[0].dictionary_entry_id);
        setDetail(entry);
      } else {
        setDetail(null);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Erro ao carregar fila de revisão.");
    } finally {
      setIsLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadDue();
  }, [loadDue]);

  const current = queue[0];

  const handleAnswer = async (isCorrect: boolean) => {
    if (!current || isSubmitting) return;
    setIsSubmitting(true);
    setError(null);
    try {
      await reviewsApi.submit(current.dictionary_entry_id, { is_correct: isCorrect });
      const nextQueue = queue.slice(1);
      setQueue(nextQueue);
      setRevealed(false);
      if (nextQueue.length > 0) {
        const nextDetail = await dictionaryApi.getDetail(nextQueue[0].dictionary_entry_id);
        setDetail(nextDetail);
      } else {
        setDetail(null);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Erro ao registrar revisão.");
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <AppShell>
      <div className="max-w-2xl mx-auto space-y-6">
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-2xl sm:text-3xl font-black text-slate-900 tracking-tight">
              Revisão Espaçada
            </h1>
            <p className="text-sm text-slate-600 mt-1">
              Revise sinais no momento ideal para consolidar memória de longo prazo.
            </p>
          </div>
          {queue.length > 0 && (
            <Badge variant="default">{queue.length} pendente(s)</Badge>
          )}
        </div>

        {isLoading ? (
          <LoadingState message="Verificando revisões pendentes..." />
        ) : error ? (
          <ErrorState message={error} onRetry={() => void loadDue()} />
        ) : !current ? (
          <EmptyState
            title="Todas as revisões estão em dia"
            description="Conclua novas lições na trilha para adicionar mais sinais ao seu ciclo de revisão espaçada."
            action={
              <Link href="/learn" className={cn(buttonVariants({ variant: "default" }), "gap-2")}>
                <CheckCircle2 className="w-4 h-4" aria-hidden="true" />
                <span>Voltar para a trilha</span>
              </Link>
            }
          />
        ) : (
          <section className="rounded-2xl border border-slate-200 bg-white p-6 space-y-5">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <Badge variant="secondary">{current.category}</Badge>
              <span className="text-xs font-semibold text-slate-600">
                Domínio: {current.mastery_level} • Intervalo: {current.interval_days} dia(s) • Facilidade SM-2: {current.ease_factor.toFixed(2)}
              </span>
            </div>

            <p className="text-xs text-slate-600 bg-slate-50 border border-slate-200 rounded-xl px-3.5 py-2">
              {current.ease_factor < 2.4
                ? "Priorizado nesta sessão porque você demonstrou dificuldade recente neste sinal."
                : "Agendado automaticamente pelo algoritmo SM-2 para reforço no intervalo ideal de retenção."}
            </p>

            <SignVideoPlayer src={detail?.media?.[0]?.public_url} enableSpaceToggle />

            {!revealed ? (
              <div className="pt-2">
                <Button
                  variant="default"
                  size="lg"
                  className="w-full gap-2"
                  onClick={() => setRevealed(true)}
                >
                  <Eye className="w-5 h-5" aria-hidden="true" />
                  <span>Revelar significado e parâmetros</span>
                </Button>
              </div>
            ) : (
              <div className="space-y-4 pt-2 border-t border-slate-100">
                <div>
                  <h2 className="text-2xl font-black text-slate-900">{current.term_pt}</h2>
                  {current.gloss && (
                    <p className="text-xs font-bold uppercase text-indigo-700 mt-0.5">
                      Glosa: {current.gloss}
                    </p>
                  )}
                  {detail?.usage_context && (
                    <p className="text-sm text-slate-600 mt-2">{detail.usage_context}</p>
                  )}
                </div>

                <div className="grid grid-cols-2 gap-3 pt-2">
                  <Button
                    variant="outline"
                    size="lg"
                    disabled={isSubmitting}
                    onClick={() => void handleAnswer(false)}
                    className="border-rose-300 text-rose-800 hover:bg-rose-50"
                  >
                    Preciso revisar mais
                  </Button>
                  <Button
                    variant="3d-success"
                    size="lg"
                    disabled={isSubmitting}
                    onClick={() => void handleAnswer(true)}
                  >
                    Lembrei com clareza
                  </Button>
                </div>
              </div>
            )}
          </section>
        )}
      </div>
    </AppShell>
  );
}
