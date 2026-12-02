import React from "react";
import Link from "next/link";
import { Award, Check, Lock, Play } from "lucide-react";
import type { LessonSummary } from "@/types/api.types";
import { cn } from "@/lib/utils";

interface LessonNodeProps {
  lesson: LessonSummary;
}

export function LessonNode({ lesson }: LessonNodeProps) {
  const isAvailable = lesson.status === "available" || lesson.status === "in_progress";
  const isCompleted = lesson.status === "completed";
  const isLocked = lesson.status === "locked";
  const isCheckpoint = lesson.lesson_type === "checkpoint";

  const statusLabel = isCompleted
    ? "Concluída"
    : isAvailable
    ? "Disponível"
    : "Bloqueada";

  const icon = isLocked ? (
    <Lock className="w-5 h-5" aria-hidden="true" />
  ) : isCompleted ? (
    <Check className="w-6 h-6 stroke-[2.5]" aria-hidden="true" />
  ) : isCheckpoint ? (
    <Award className="w-6 h-6" aria-hidden="true" />
  ) : (
    <Play className="w-5 h-5 fill-current ml-0.5" aria-hidden="true" />
  );

  const cardClasses = cn(
    "w-full flex items-center gap-4 p-4 rounded-xl border transition-colors text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500",
    isCompleted && "bg-white border-emerald-200 hover:border-emerald-400",
    isAvailable && "bg-indigo-50/70 border-indigo-300 hover:border-indigo-500",
    isLocked && "bg-slate-100 border-slate-200 text-slate-500 cursor-not-allowed"
  );

  const badgeClasses = cn(
    "w-12 h-12 rounded-xl flex items-center justify-center shrink-0",
    isCompleted && "bg-emerald-600 text-white",
    isAvailable && !isCheckpoint && "bg-indigo-600 text-white",
    isAvailable && isCheckpoint && "bg-amber-600 text-white",
    isLocked && "bg-slate-200 text-slate-500"
  );

  const content = (
    <>
      <div className={badgeClasses}>{icon}</div>
      <div className="flex-1 min-w-0">
        <div className="flex items-center justify-between gap-2">
          <h3 className="font-bold text-slate-900 text-sm sm:text-base truncate">
            {lesson.title}
          </h3>
          <span
            className={cn(
              "text-xs font-bold px-2.5 py-0.5 rounded-lg shrink-0",
              isCompleted && "bg-emerald-50 text-emerald-800 border border-emerald-200",
              isAvailable && "bg-indigo-100 text-indigo-800",
              isLocked && "bg-slate-200 text-slate-600"
            )}
          >
            {statusLabel}
          </span>
        </div>
        <p className="text-xs text-slate-600 mt-0.5 line-clamp-2">
          {lesson.description}
        </p>
        <p className="text-[11px] font-semibold text-slate-500 mt-1">
          {lesson.estimated_minutes} min
          {isCompleted ? ` • Melhor aproveitamento: ${lesson.best_score_percent}%` : ""}
        </p>
      </div>
    </>
  );

  if (isLocked) {
    return (
      <div
        className={cardClasses}
        aria-disabled="true"
        aria-label={`${lesson.title} - ${statusLabel}`}
      >
        {content}
      </div>
    );
  }

  return (
    <Link
      href={`/lesson/${lesson.id}`}
      className={cardClasses}
      aria-label={`${lesson.title} - ${statusLabel}`}
    >
      {content}
    </Link>
  );
}
