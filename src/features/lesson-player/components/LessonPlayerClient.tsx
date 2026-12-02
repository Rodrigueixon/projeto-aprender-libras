"use client";

import React, { useCallback, useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { BookOpen, CheckCircle2, RotateCcw, X } from "lucide-react";
import { Progress } from "@/components/ui/progress";
import { Button, buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { FeedbackBanner } from "@/components/common/FeedbackBanner";
import { SignVideoPlayer } from "@/components/common/SignVideoPlayer";
import { ExerciseRenderer } from "@/features/lesson-player/components/ExerciseRenderer";
import { EmptyState, ErrorState, LoadingState } from "@/components/common/StateFeedback";
import { lessonsApi } from "@/services/api";
import { useSession } from "@/features/auth/SessionProvider";
import type {
  AttemptResult,
  CompleteLessonResult,
  LessonDetail,
  PublicExercise,
} from "@/types/api.types";

interface LessonPlayerClientProps {
  lessonId: string;
}

export function LessonPlayerClient({ lessonId }: LessonPlayerClientProps) {
  const router = useRouter();
  const { me } = useSession();

  const [lesson, setLesson] = useState<LessonDetail | null>(null);
  const [queue, setQueue] = useState<PublicExercise[]>([]);
  const [initialCount, setInitialCount] = useState(0);
  const [completedCount, setCompletedCount] = useState(0);
  const [showIntro, setShowIntro] = useState(false);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [selectedOptionId, setSelectedOptionId] = useState<string | null>(null);
  const [orderedTokens, setOrderedTokens] = useState<string[]>([]);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [lastResult, setLastResult] = useState<AttemptResult | null>(null);
  const [completion, setCompletion] = useState<CompleteLessonResult | null>(null);
  const startedAtRef = useRef<number>(Date.now());

  const loadLesson = useCallback(async (forceFullReplay = false) => {
    setIsLoading(true);
    setError(null);
    setCompletion(null);
    setLastResult(null);
    setSelectedOptionId(null);
    setOrderedTokens([]);
    try {
      const [lessonData, exercisesRes] = await Promise.all([
        lessonsApi.get(lessonId),
        lessonsApi.listExercises(lessonId),
      ]);
      setLesson(lessonData);

      const all = exercisesRes.items;
      setInitialCount(all.length);

      // Retoma automaticamente do ponto exato onde o estudante parou se a lição estiver em andamento.
      if (!forceFullReplay && lessonData.status === "in_progress") {
        const pending = all.filter((e) => !e.already_answered_correctly);
        if (pending.length > 0 && pending.length < all.length) {
          setQueue(pending);
          setCompletedCount(all.length - pending.length);
          setShowIntro(false);
          startedAtRef.current = Date.now();
          return;
        }
      }

      setQueue(all);
      setCompletedCount(0);
      setShowIntro(Boolean(lessonData.introduction || lessonData.explanation));
      startedAtRef.current = Date.now();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Erro ao carregar a lição.");
    } finally {
      setIsLoading(false);
    }
  }, [lessonId]);

  useEffect(() => {
    void loadLesson();
  }, [loadLesson]);

  const currentExercise = queue[0];
  const feedbackStatus: "idle" | "correct" | "incorrect" = lastResult
    ? lastResult.is_correct
      ? "correct"
      : "incorrect"
    : "idle";

  const canCheck = currentExercise
    ? currentExercise.exercise_type === "structure_ordering"
      ? orderedTokens.length > 0
      : Boolean(selectedOptionId)
    : false;

  const handleCheck = useCallback(async () => {
    if (!currentExercise || !canCheck || isSubmitting || lastResult) return;

    setIsSubmitting(true);
    setError(null);
    try {
      const elapsedMs = Math.max(0, Date.now() - startedAtRef.current);
      const payload =
        currentExercise.exercise_type === "structure_ordering"
          ? { ordered_tokens: orderedTokens, response_time_ms: elapsedMs }
          : { selected_option_id: selectedOptionId || undefined, response_time_ms: elapsedMs };

      const res = await lessonsApi.submitAttempt(lessonId, currentExercise.id, payload);
      setLastResult(res);

      if (
        me?.preferences.haptic_feedback &&
        typeof navigator !== "undefined" &&
        "vibrate" in navigator
      ) {
        navigator.vibrate(res.is_correct ? 40 : [60, 40, 60]);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Não foi possível validar sua resposta.");
    } finally {
      setIsSubmitting(false);
    }
  }, [
    currentExercise,
    canCheck,
    isSubmitting,
    lastResult,
    orderedTokens,
    selectedOptionId,
    lessonId,
    me?.preferences.haptic_feedback,
  ]);

  const handleNext = useCallback(async () => {
    if (!lastResult || !currentExercise) return;

    const wasCorrect = lastResult.is_correct;
    const remaining = queue.slice(1);
    const nextQueue = wasCorrect ? remaining : [...remaining, currentExercise];

    setLastResult(null);
    setSelectedOptionId(null);
    setOrderedTokens([]);
    startedAtRef.current = Date.now();

    if (wasCorrect) {
      setCompletedCount((prev) => prev + 1);
    }

    if (nextQueue.length === 0) {
      setIsSubmitting(true);
      try {
        const summary = await lessonsApi.complete(lessonId);
        setCompletion(summary);
      } catch (err) {
        setError(err instanceof Error ? err.message : "Erro ao finalizar a lição.");
      } finally {
        setIsSubmitting(false);
      }
      setQueue([]);
      return;
    }

    setQueue(nextQueue);
  }, [lastResult, currentExercise, queue, lessonId]);

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        router.push("/learn");
        return;
      }

      if (showIntro) {
        if (e.key === "Enter") {
          e.preventDefault();
          setShowIntro(false);
        }
        return;
      }

      if (lastResult) {
        if (e.key === "Enter") {
          e.preventDefault();
          void handleNext();
        }
        return;
      }

      if (!currentExercise) return;

      if (currentExercise.exercise_type !== "structure_ordering") {
        const num = parseInt(e.key, 10);
        if (num >= 1 && num <= currentExercise.options.length) {
          setSelectedOptionId(currentExercise.options[num - 1].id);
          return;
        }
      }

      if (e.key === "Enter" && canCheck) {
        e.preventDefault();
        void handleCheck();
      }
    };

    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [showIntro, currentExercise, canCheck, lastResult, handleCheck, handleNext, router]);

  if (isLoading) {
    return (
      <div className="min-h-screen bg-slate-50 flex items-center justify-center p-6">
        <LoadingState message="Carregando lição..." />
      </div>
    );
  }

  if (error && !lesson) {
    return (
      <div className="min-h-screen bg-slate-50 flex flex-col items-center justify-center p-6 max-w-xl mx-auto space-y-6">
        <ErrorState message={error} onRetry={() => void loadLesson()} />
        <Link href="/learn" className={buttonVariants({ variant: "outline" })}>
          Voltar para a trilha
        </Link>
      </div>
    );
  }

  if (completion) {
    return (
      <div className="min-h-screen bg-slate-50 flex flex-col items-center justify-center p-6 text-center">
        <div className="max-w-md w-full rounded-2xl border border-slate-200 bg-white p-8 space-y-6 shadow-sm">
          <div className="w-16 h-16 rounded-2xl bg-emerald-600 text-white flex items-center justify-center mx-auto">
            <CheckCircle2 className="w-9 h-9" aria-hidden="true" />
          </div>
          <div className="space-y-1">
            <h1 className="text-2xl font-black text-slate-900">
              {completion.passed ? "Lição concluída" : "Sessão finalizada"}
            </h1>
            <p className="text-sm text-slate-600">
              {completion.passed
                ? "Seu progresso, competência e revisão espaçada foram atualizados."
                : `Você atingiu ${completion.score_percent}%. O domínio mínimo desta lição é ${completion.min_mastery_percent}%.`}
            </p>
          </div>

          <div className="grid grid-cols-2 gap-3 text-left">
            <div className="p-4 rounded-xl bg-slate-50 border border-slate-200">
              <span className="text-xs font-bold uppercase text-slate-500">Aproveitamento</span>
              <p className="text-2xl font-black text-slate-900 mt-0.5">
                {completion.score_percent}%
              </p>
            </div>
            <div className="p-4 rounded-xl bg-slate-50 border border-slate-200">
              <span className="text-xs font-bold uppercase text-slate-500">Agendados SRS</span>
              <p className="text-2xl font-black text-slate-900 mt-0.5">
                {completion.scheduled_reviews}
              </p>
            </div>
          </div>

          <div className="flex flex-col gap-2.5 pt-2">
            {completion.next_lesson_id ? (
              <Link
                href={`/lesson/${completion.next_lesson_id}`}
                className={cn(buttonVariants({ variant: "default", size: "lg" }), "w-full")}
              >
                Próxima lição
              </Link>
            ) : (
              <Link href="/learn" className={cn(buttonVariants({ variant: "default", size: "lg" }), "w-full")}>
                Voltar para a trilha
              </Link>
            )}
            <Button
              variant="outline"
              size="default"
              onClick={() => void loadLesson(true)}
              className="w-full gap-2"
            >
              <RotateCcw className="w-4 h-4" aria-hidden="true" />
              <span>Praticar novamente</span>
            </Button>
          </div>
        </div>
      </div>
    );
  }

  if (!lesson || !currentExercise) {
    return (
      <div className="min-h-screen bg-slate-50 flex items-center justify-center p-6 max-w-xl mx-auto">
        <EmptyState
          title="Nenhum exercício disponível nesta lição"
          description="Os exercícios desta lição ainda estão em preparação ou validação."
          action={
            <Link href="/learn" className={buttonVariants({ variant: "default" })}>
              Voltar para a trilha
            </Link>
          }
        />
      </div>
    );
  }

  if (showIntro) {
    return (
      <div className="min-h-screen bg-slate-50 flex flex-col items-center justify-center p-6">
        <div className="max-w-xl w-full rounded-2xl border border-slate-200 bg-white p-8 space-y-5 shadow-sm">
          <div className="flex items-center gap-2 text-indigo-700 text-xs font-bold uppercase tracking-wider">
            <BookOpen className="w-4 h-4" aria-hidden="true" />
            <span>Introdução da Lição</span>
          </div>
          <h1 className="text-2xl font-black text-slate-900">{lesson.title}</h1>
          {lesson.introduction && (
            <p className="text-sm text-slate-700 leading-relaxed">{lesson.introduction}</p>
          )}
          {lesson.explanation && (
            <div className="p-4 rounded-xl bg-slate-50 border border-slate-200 text-sm text-slate-700">
              {lesson.explanation}
            </div>
          )}
          <div className="flex items-center justify-between pt-2">
            <Link href="/learn" className={buttonVariants({ variant: "outline" })}>
              Voltar
            </Link>
            <Button variant="default" size="lg" onClick={() => setShowIntro(false)}>
              Iniciar atividades ({initialCount})
            </Button>
          </div>
        </div>
      </div>
    );
  }

  const progressPercent =
    initialCount > 0 ? Math.min(100, Math.round((completedCount / initialCount) * 100)) : 0;

  return (
    <div className="min-h-screen bg-slate-50 flex flex-col justify-between">
      <header className="h-16 border-b border-slate-200 bg-white px-4 sm:px-8 flex items-center justify-between gap-4 max-w-5xl mx-auto w-full">
        <Link
          href="/learn"
          className="text-slate-600 hover:text-slate-900 p-2 rounded-lg hover:bg-slate-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500"
          aria-label="Sair da lição"
        >
          <X className="w-5 h-5" aria-hidden="true" />
        </Link>

        <div className="flex-1 max-w-xl">
          <Progress
            value={progressPercent}
            className="h-3 bg-slate-200"
            aria-label={`Progresso da lição: ${progressPercent}%`}
          />
        </div>

        <span className="text-xs font-bold text-slate-600 tabular-nums">
          {completedCount}/{initialCount}
        </span>
      </header>

      <main id="main-content" className="flex-1 max-w-3xl mx-auto w-full px-4 py-6 sm:py-8 space-y-6">
        {error && <ErrorState message={error} />}

        <div>
          <span className="text-xs font-bold uppercase text-indigo-700 tracking-wider">
            {lesson.title}
          </span>
          <h1 className="text-xl sm:text-2xl font-black text-slate-900 tracking-tight mt-1">
            {currentExercise.prompt}
          </h1>
        </div>

        {currentExercise.media_url && (
          <SignVideoPlayer
            src={currentExercise.media_url}
            caption={
              me?.preferences.show_gloss_captions && currentExercise.sign_gloss
                ? `Glosa: ${currentExercise.sign_gloss}`
                : undefined
            }
            defaultSpeed={me?.preferences.default_video_speed || 1}
            enableSpaceToggle
          />
        )}

        <ExerciseRenderer
          exercise={currentExercise}
          disabled={Boolean(lastResult) || isSubmitting}
          selectedOptionId={selectedOptionId}
          onSelectOption={setSelectedOptionId}
          orderedTokens={orderedTokens}
          onChangeTokens={setOrderedTokens}
        />
      </main>

      <footer className="h-20 border-t border-slate-200 bg-white px-6 flex items-center justify-between max-w-5xl mx-auto w-full">
        <p className="text-xs font-medium text-slate-500 hidden sm:block">
          Atalhos: teclas 1 a 4 para alternativas, Espaço para pausar o vídeo, Enter para confirmar e Esc para sair.
        </p>

        <Button
          onClick={() => void handleCheck()}
          disabled={!canCheck || Boolean(lastResult) || isSubmitting}
          variant="default"
          size="lg"
          className="ml-auto w-full sm:w-auto min-w-[200px]"
        >
          {isSubmitting ? "Verificando..." : "Verificar resposta"}
        </Button>
      </footer>

      <FeedbackBanner
        status={feedbackStatus}
        explanation={lastResult?.feedback_explanation}
        signGloss={lastResult?.sign_gloss}
        onContinue={() => void handleNext()}
      />
    </div>
  );
}
