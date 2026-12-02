"use client";

import React from "react";
import { RotateCcw } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import type { ExerciseType, PublicExercise } from "@/types/api.types";
import { cn } from "@/lib/utils";

const EXERCISE_TYPE_LABELS: Record<ExerciseType, string> = {
  sign_recognition: "Reconhecimento em vídeo",
  sign_meaning_match: "Associação sinal e significado",
  parameter_identification: "Identificação de parâmetros da Libras",
  communicative_situation: "Compreensão contextual",
  non_manual_expression: "Expressões não manuais (ENM)",
  sign_in_context: "Sinal em contexto",
  structure_ordering: "Ordenação de estrutura em Libras",
};

interface ExerciseRendererProps {
  exercise: PublicExercise;
  disabled: boolean;
  selectedOptionId: string | null;
  onSelectOption: (optionId: string) => void;
  orderedTokens: string[];
  onChangeTokens: (tokens: string[]) => void;
}

export function ExerciseRenderer({
  exercise,
  disabled,
  selectedOptionId,
  onSelectOption,
  orderedTokens,
  onChangeTokens,
}: ExerciseRendererProps) {
  const typeLabel = EXERCISE_TYPE_LABELS[exercise.exercise_type] || "Atividade";

  if (exercise.exercise_type === "structure_ordering") {
    const rawTokens = Array.isArray(exercise.config?.tokens)
      ? (exercise.config.tokens as string[])
      : [];

    const availableTokens = rawTokens.filter((token) => !orderedTokens.includes(token));

    const addToken = (token: string) => {
      if (disabled) return;
      onChangeTokens([...orderedTokens, token]);
    };

    const removeToken = (idx: number) => {
      if (disabled) return;
      onChangeTokens(orderedTokens.filter((_, i) => i !== idx));
    };

    return (
      <div className="space-y-4">
        <Badge variant="secondary">{typeLabel}</Badge>

        <div className="rounded-xl border-2 border-dashed border-slate-300 bg-white p-4 min-h-[76px] flex flex-wrap items-center gap-2">
          {orderedTokens.length === 0 ? (
            <span className="text-sm text-slate-500">
              Selecione os blocos abaixo na ordem adequada à estrutura da Libras.
            </span>
          ) : (
            orderedTokens.map((token, idx) => (
              <button
                key={`${token}-${idx}`}
                type="button"
                disabled={disabled}
                onClick={() => removeToken(idx)}
                className="px-3.5 py-2 rounded-lg bg-indigo-600 text-white text-sm font-bold hover:bg-indigo-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500"
                aria-label={`Remover ${token} da sequência`}
              >
                {token}
              </button>
            ))
          )}
        </div>

        <div className="flex flex-wrap items-center gap-2">
          {availableTokens.map((token) => (
            <button
              key={token}
              type="button"
              disabled={disabled}
              onClick={() => addToken(token)}
              className="px-3.5 py-2 rounded-lg border border-slate-300 bg-white text-slate-800 text-sm font-semibold hover:border-indigo-500 hover:bg-indigo-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500"
            >
              {token}
            </button>
          ))}

          {orderedTokens.length > 0 && !disabled && (
            <Button
              type="button"
              variant="ghost"
              size="sm"
              onClick={() => onChangeTokens([])}
              className="gap-1.5 text-slate-600 ml-auto"
            >
              <RotateCcw className="w-3.5 h-3.5" aria-hidden="true" />
              <span>Limpar</span>
            </Button>
          )}
        </div>
      </div>
    );
  }

  return (
    <div className="space-y-3">
      <Badge variant="secondary">{typeLabel}</Badge>

      <div
        className="grid grid-cols-1 sm:grid-cols-2 gap-3"
        role="radiogroup"
        aria-label="Alternativas de resposta"
      >
        {exercise.options.map((option, idx) => {
          const isSelected = selectedOptionId === option.id;
          return (
            <button
              key={option.id}
              type="button"
              onClick={() => {
                if (!disabled) onSelectOption(option.id);
              }}
              disabled={disabled}
              role="radio"
              aria-checked={isSelected}
              className={cn(
                "p-4 rounded-xl border-2 text-left font-semibold transition-colors flex flex-col gap-3 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500",
                isSelected
                  ? "bg-indigo-50 border-indigo-600 text-indigo-950"
                  : "bg-white border-slate-200 text-slate-800 hover:bg-slate-50 hover:border-slate-300"
              )}
            >
              {option.media_url && option.media_type === "image" && (
                // eslint-disable-next-line @next/next/no-img-element
                <img
                  src={option.media_url}
                  alt={option.option_text || `Alternativa ${idx + 1}`}
                  className="w-full h-36 object-cover rounded-lg bg-slate-100"
                />
              )}

              {option.media_url && option.media_type === "video" && (
                <video
                  src={option.media_url}
                  muted
                  loop
                  autoPlay
                  playsInline
                  className="w-full aspect-video rounded-lg bg-slate-950 object-contain"
                />
              )}

              <div className="flex items-center gap-3">
                <span
                  className={cn(
                    "w-7 h-7 rounded-lg flex items-center justify-center text-xs font-bold shrink-0 border",
                    isSelected
                      ? "bg-indigo-600 text-white border-indigo-600"
                      : "bg-slate-100 text-slate-600 border-slate-200"
                  )}
                >
                  {idx + 1}
                </span>
                <span className="text-sm sm:text-base">
                  {option.option_text || `Opção ${idx + 1}`}
                </span>
              </div>
            </button>
          );
        })}
      </div>
    </div>
  );
}
