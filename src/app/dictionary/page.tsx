"use client";

import React, { useCallback, useEffect, useState } from "react";
import { Search, ShieldCheck } from "lucide-react";
import { AppShell } from "@/components/layout/AppShell";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { SignVideoPlayer } from "@/components/common/SignVideoPlayer";
import { EmptyState, ErrorState, LoadingState } from "@/components/common/StateFeedback";
import { dictionaryApi } from "@/services/api";
import type { DictionaryEntry, PaginationMeta } from "@/types/api.types";

export default function DictionaryPage() {
  const [query, setQuery] = useState("");
  const [category, setCategory] = useState("");
  const [handConfig, setHandConfig] = useState("");
  const [pointOfArticulation, setPointOfArticulation] = useState("");
  const [selectedAngleIdx, setSelectedAngleIdx] = useState(0);
  const [page, setPage] = useState(1);
  const [entries, setEntries] = useState<DictionaryEntry[]>([]);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);
  const [selected, setSelected] = useState<DictionaryEntry | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const loadEntries = useCallback(async () => {
    setIsLoading(true);
    setError(null);
    try {
      const res = await dictionaryApi.search({
        q: query || undefined,
        category: category || undefined,
        hand_configuration: handConfig || undefined,
        point_of_articulation: pointOfArticulation || undefined,
        page,
        page_size: 20,
      });
      setEntries(res.items);
      setPagination(res.pagination);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Erro ao consultar o dicionário.");
    } finally {
      setIsLoading(false);
    }
  }, [query, category, handConfig, pointOfArticulation, page]);

  useEffect(() => {
    void loadEntries();
  }, [loadEntries]);

  const openDetail = async (entryId: string) => {
    try {
      const detail = await dictionaryApi.getDetail(entryId);
      setSelected(detail);
      setSelectedAngleIdx(0);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Não foi possível carregar os detalhes do sinal.");
    }
  };

  return (
    <AppShell>
      <div className="space-y-6">
        <div>
          <h1 className="text-2xl sm:text-3xl font-black text-slate-900 tracking-tight">
            Dicionário Visual de Libras
          </h1>
          <p className="text-sm text-slate-600 mt-1">
            Consulte sinais validados, seus cinco parâmetros fonológicos e contextos de uso.
          </p>
        </div>

        <form
          onSubmit={(e) => {
            e.preventDefault();
            setPage(1);
            void loadEntries();
          }}
          className="flex flex-col sm:flex-row gap-3"
        >
          <div className="relative flex-1">
            <Search className="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" aria-hidden="true" />
            <input
              type="search"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Buscar por termo em português ou glosa..."
              aria-label="Buscar sinal no dicionário"
              className="w-full rounded-xl border border-slate-300 bg-white pl-10 pr-4 py-2.5 text-sm text-slate-900 focus:border-indigo-600 focus:outline-none focus:ring-2 focus:ring-indigo-200"
            />
          </div>
          <input
            type="text"
            value={category}
            onChange={(e) => setCategory(e.target.value)}
            placeholder="Categoria (ex.: saudacoes)"
            aria-label="Filtrar por categoria"
            className="sm:w-44 rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 focus:border-indigo-600 focus:outline-none focus:ring-2 focus:ring-indigo-200"
          />
          <input
            type="text"
            value={handConfig}
            onChange={(e) => setHandConfig(e.target.value)}
            placeholder="Config. de mão (CM)"
            aria-label="Filtrar por configuração de mão"
            className="sm:w-40 rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 focus:border-indigo-600 focus:outline-none focus:ring-2 focus:ring-indigo-200"
          />
          <input
            type="text"
            value={pointOfArticulation}
            onChange={(e) => setPointOfArticulation(e.target.value)}
            placeholder="Ponto de artic. (PA)"
            aria-label="Filtrar por ponto de articulação"
            className="sm:w-44 rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 focus:border-indigo-600 focus:outline-none focus:ring-2 focus:ring-indigo-200"
          />
          <Button type="submit" variant="default" size="sm">
            Pesquisar
          </Button>
        </form>

        {isLoading ? (
          <LoadingState message="Carregando dicionário..." />
        ) : error ? (
          <ErrorState message={error} onRetry={() => void loadEntries()} />
        ) : entries.length === 0 ? (
          <EmptyState
            title="Nenhum sinal encontrado"
            description="Ajuste sua busca ou aguarde a publicação de novos sinais validados."
          />
        ) : (
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
            <div className="lg:col-span-5 space-y-2">
              {entries.map((entry) => (
                <button
                  key={entry.id}
                  type="button"
                  onClick={() => void openDetail(entry.id)}
                  className="w-full text-left p-4 rounded-xl border border-slate-200 bg-white hover:border-indigo-400 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500"
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-bold text-slate-900 text-base">
                      {entry.term_pt}
                    </span>
                    <Badge variant="secondary">{entry.category}</Badge>
                  </div>
                  {entry.libras?.gloss && (
                    <p className="text-xs font-bold uppercase text-indigo-700 mt-1">
                      Glosa: {entry.libras.gloss}
                    </p>
                  )}
                </button>
              ))}

              {pagination && pagination.total_pages > 1 && (
                <div className="flex items-center justify-between pt-3">
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={page <= 1}
                    onClick={() => setPage((p) => Math.max(1, p - 1))}
                  >
                    Anterior
                  </Button>
                  <span className="text-xs font-semibold text-slate-600">
                    {pagination.page} / {pagination.total_pages}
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
            </div>

            <div className="lg:col-span-7">
              {selected ? (
                <section className="rounded-2xl border border-slate-200 bg-white p-6 space-y-5">
                  <div>
                    <Badge variant="secondary">{selected.category}</Badge>
                    <h2 className="text-2xl font-black text-slate-900 mt-2">
                      {selected.term_pt}
                    </h2>
                    {selected.libras?.gloss && (
                      <p className="text-sm font-bold text-indigo-700 uppercase">
                        Glosa: {selected.libras.gloss}
                      </p>
                    )}
                  </div>

                  <SignVideoPlayer
                    src={selected.media?.[selectedAngleIdx]?.public_url}
                    caption={selected.libras?.gloss ? `Sinal: ${selected.libras.gloss}` : undefined}
                  />

                  {selected.media && selected.media.length > 1 && (
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="text-xs font-bold text-slate-500">Ângulo:</span>
                      {selected.media.map((m, idx) => (
                        <Button
                          key={m.id}
                          type="button"
                          size="sm"
                          variant={selectedAngleIdx === idx ? "default" : "outline"}
                          onClick={() => setSelectedAngleIdx(idx)}
                        >
                          {m.angle}
                        </Button>
                      ))}
                    </div>
                  )}

                  {selected.usage_context && (
                    <div>
                      <h3 className="text-xs font-bold uppercase text-slate-500">
                        Contexto de uso
                      </h3>
                      <p className="text-sm text-slate-700 mt-1">{selected.usage_context}</p>
                    </div>
                  )}

                  {selected.libras && (
                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-2 border-t border-slate-100 text-xs">
                      <div>
                        <span className="font-bold text-slate-500 block">Configuração de Mão (CM)</span>
                        <span className="text-slate-900 font-medium">{selected.libras.hand_configuration || "—"}</span>
                      </div>
                      <div>
                        <span className="font-bold text-slate-500 block">Ponto de Articulação (PA)</span>
                        <span className="text-slate-900 font-medium">{selected.libras.point_of_articulation || "—"}</span>
                      </div>
                      <div>
                        <span className="font-bold text-slate-500 block">Movimento (M)</span>
                        <span className="text-slate-900 font-medium">{selected.libras.movement_type || "—"}</span>
                      </div>
                      <div>
                        <span className="font-bold text-slate-500 block">Orientação da Palma (O)</span>
                        <span className="text-slate-900 font-medium">{selected.libras.palm_orientation || "—"}</span>
                      </div>
                      <div className="sm:col-span-2">
                        <span className="font-bold text-slate-500 block">Expressões Não Manuais (ENM)</span>
                        <span className="text-slate-900 font-medium">{selected.libras.non_manual_expressions || "—"}</span>
                      </div>
                    </div>
                  )}

                  {selected.regional_variations && (
                    <div className="text-xs text-slate-600 pt-2 border-t border-slate-100">
                      <span className="font-bold text-slate-700">Variações regionais: </span>
                      {selected.regional_variations}
                    </div>
                  )}

                  <div className="pt-3 border-t border-slate-100 space-y-1 text-xs text-slate-600">
                    {selected.validated_by && selected.media && selected.media.length > 0 ? (
                      <p className="inline-flex items-center gap-1.5 font-semibold text-emerald-800">
                        <ShieldCheck className="w-4 h-4 text-emerald-600" aria-hidden="true" />
                        <span>Validado por: {selected.validated_by}</span>
                      </p>
                    ) : (
                      <p className="font-semibold text-amber-800">
                        Validação linguística ou vídeo demonstrativo pendente.
                      </p>
                    )}
                    {selected.source_reference && (
                      <p>
                        <span className="font-bold text-slate-700">Fonte/Referência: </span>
                        {selected.source_reference}
                      </p>
                    )}
                    {selected.media?.[selectedAngleIdx] && (
                      <p>
                        <span className="font-bold text-slate-700">Sinalizador e Licença: </span>
                        {selected.media[selectedAngleIdx].signaler_credit || "Não informado"} •{" "}
                        {selected.media[selectedAngleIdx].license_type}
                      </p>
                    )}
                  </div>
                </section>
              ) : (
                <EmptyState
                  title="Selecione um sinal"
                  description="Clique em um item da lista para assistir ao vídeo demonstrativo e consultar seus parâmetros fonológicos."
                />
              )}
            </div>
          </div>
        )}
      </div>
    </AppShell>
  );
}
