import React from "react";
import { BookOpen } from "lucide-react";
import { Progress } from "@/components/ui/progress";
import type { UnitWithLessons } from "@/types/api.types";

interface UnitCardProps {
  unit: UnitWithLessons;
  children?: React.ReactNode;
}

export function UnitCard({ unit, children }: UnitCardProps) {
  const completedLessons = unit.lessons.filter((l) => l.status === "completed").length;
  const totalLessons = unit.lessons.length;
  const progressPercent =
    totalLessons > 0 ? Math.round((completedLessons / totalLessons) * 100) : 0;

  return (
    <section className="w-full max-w-2xl mx-auto overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm">
      <div className="bg-indigo-700 p-6 text-white">
        <div className="space-y-1">
          <span className="inline-flex items-center gap-1.5 text-xs font-bold uppercase tracking-wider text-indigo-200">
            <BookOpen className="w-4 h-4" aria-hidden="true" />
            <span>Unidade {unit.display_order}</span>
          </span>
          <h2 className="text-xl font-black tracking-tight">{unit.title}</h2>
          <p className="text-sm text-indigo-100">{unit.description}</p>
        </div>

        <div className="mt-4 space-y-1.5">
          <div className="flex justify-between text-xs font-semibold text-indigo-100">
            <span>Progresso da unidade</span>
            <span>
              {completedLessons} de {totalLessons} lições ({progressPercent}%)
            </span>
          </div>
          <Progress
            value={progressPercent}
            className="h-2.5 bg-indigo-950/40"
            indicatorClassName="bg-emerald-400"
          />
        </div>
      </div>

      {children && <div className="p-6 bg-slate-50/70">{children}</div>}
    </section>
  );
}
