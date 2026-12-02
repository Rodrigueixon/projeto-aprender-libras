"use client";

import React, { useEffect, useState } from "react";
import { CheckCircle2, LogOut, Save } from "lucide-react";
import { AppShell } from "@/components/layout/AppShell";
import { Avatar } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { ErrorState, LoadingState } from "@/components/common/StateFeedback";
import { useSession } from "@/features/auth/SessionProvider";
import { usersApi } from "@/services/api";

export default function ProfilePage() {
  const { me, isLoading, error, refreshMe, signOut } = useSession();

  const [displayName, setDisplayName] = useState("");
  const [dailyGoal, setDailyGoal] = useState(1);
  const [highContrast, setHighContrast] = useState(false);
  const [reducedMotion, setReducedMotion] = useState(false);
  const [showGlossCaptions, setShowGlossCaptions] = useState(true);
  const [defaultVideoSpeed, setDefaultVideoSpeed] = useState<0.5 | 0.75 | 1>(1);
  const [hapticFeedback, setHapticFeedback] = useState(true);

  const [isSaving, setIsSaving] = useState(false);
  const [saveMessage, setSaveMessage] = useState<string | null>(null);
  const [saveError, setSaveError] = useState<string | null>(null);

  useEffect(() => {
    if (!me) return;
    setDisplayName(me.profile.display_name);
    setDailyGoal(me.profile.daily_goal_lessons);
    setHighContrast(me.preferences.high_contrast);
    setReducedMotion(me.preferences.reduced_motion);
    setShowGlossCaptions(me.preferences.show_gloss_captions);
    setDefaultVideoSpeed(me.preferences.default_video_speed);
    setHapticFeedback(me.preferences.haptic_feedback);
  }, [me]);

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    setIsSaving(true);
    setSaveMessage(null);
    setSaveError(null);
    try {
      await Promise.all([
        usersApi.updateProfile({
          display_name: displayName,
          daily_goal_lessons: dailyGoal,
        }),
        usersApi.updatePreferences({
          high_contrast: highContrast,
          reduced_motion: reducedMotion,
          show_gloss_captions: showGlossCaptions,
          default_video_speed: defaultVideoSpeed,
          haptic_feedback: hapticFeedback,
        }),
      ]);
      await refreshMe();
      setSaveMessage("Perfil e preferências de acessibilidade salvos.");
    } catch (err) {
      setSaveError(err instanceof Error ? err.message : "Erro ao salvar alterações.");
    } finally {
      setIsSaving(false);
    }
  };

  return (
    <AppShell>
      <div className="max-w-3xl mx-auto space-y-8">
        {isLoading ? (
          <LoadingState message="Carregando perfil..." />
        ) : error || !me ? (
          <ErrorState
            message={error || "Sessão não encontrada."}
            onRetry={() => void refreshMe()}
          />
        ) : (
          <>
            <section className="p-6 rounded-2xl bg-white border border-slate-200 flex flex-col sm:flex-row items-center sm:items-start justify-between gap-4">
              <div className="flex items-center gap-4">
                <Avatar fallbackText={me.profile.display_name} size="lg" />
                <div>
                  <h1 className="text-2xl font-black text-slate-900 tracking-tight">
                    {me.profile.display_name}
                  </h1>
                  <p className="text-sm text-slate-600">{me.email}</p>
                  <Badge variant="secondary" className="mt-2 uppercase">
                    {me.role}
                  </Badge>
                </div>
              </div>

              <Button
                variant="outline"
                size="sm"
                onClick={() => void signOut()}
                className="gap-2 text-rose-700 border-rose-200 hover:bg-rose-50"
              >
                <LogOut className="w-4 h-4" aria-hidden="true" />
                <span>Sair da conta</span>
              </Button>
            </section>

            <form
              onSubmit={handleSave}
              className="p-6 rounded-2xl bg-white border border-slate-200 space-y-6"
            >
              <div>
                <h2 className="text-lg font-bold text-slate-900">
                  Dados Pessoais e Meta de Estudo
                </h2>
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-4 mt-4">
                  <div>
                    <label
                      htmlFor="profile-display-name"
                      className="block text-xs font-bold uppercase text-slate-600"
                    >
                      Nome de exibição
                    </label>
                    <input
                      id="profile-display-name"
                      type="text"
                      required
                      minLength={2}
                      maxLength={80}
                      value={displayName}
                      onChange={(e) => setDisplayName(e.target.value)}
                      className="mt-1 w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm text-slate-900"
                    />
                  </div>
                  <div>
                    <label
                      htmlFor="profile-daily-goal"
                      className="block text-xs font-bold uppercase text-slate-600"
                    >
                      Meta diária pessoal (lições)
                    </label>
                    <input
                      id="profile-daily-goal"
                      type="number"
                      min={1}
                      max={20}
                      value={dailyGoal}
                      onChange={(e) => setDailyGoal(Number(e.target.value))}
                      className="mt-1 w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm text-slate-900"
                    />
                  </div>
                </div>
              </div>

              <div className="pt-4 border-t border-slate-100 space-y-4">
                <h2 className="text-lg font-bold text-slate-900">
                  Preferências de Acessibilidade
                </h2>

                <div className="space-y-3">
                  <label
                    htmlFor="pref-high-contrast"
                    className="flex items-center justify-between p-3.5 rounded-xl bg-slate-50 border border-slate-200 cursor-pointer"
                  >
                    <div>
                      <span className="font-bold text-sm text-slate-900 block">
                        Modo Alto Contraste
                      </span>
                      <span className="text-xs text-slate-600">
                        Reforça bordas e contrastes de leitura na interface.
                      </span>
                    </div>
                    <input
                      id="pref-high-contrast"
                      type="checkbox"
                      checked={highContrast}
                      onChange={(e) => setHighContrast(e.target.checked)}
                      className="w-5 h-5 rounded border-slate-300 text-indigo-600"
                    />
                  </label>

                  <label
                    htmlFor="pref-reduced-motion"
                    className="flex items-center justify-between p-3.5 rounded-xl bg-slate-50 border border-slate-200 cursor-pointer"
                  >
                    <div>
                      <span className="font-bold text-sm text-slate-900 block">
                        Reduzir Movimento
                      </span>
                      <span className="text-xs text-slate-600">
                        Desativa transições e animações não essenciais.
                      </span>
                    </div>
                    <input
                      id="pref-reduced-motion"
                      type="checkbox"
                      checked={reducedMotion}
                      onChange={(e) => setReducedMotion(e.target.checked)}
                      className="w-5 h-5 rounded border-slate-300 text-indigo-600"
                    />
                  </label>

                  <label
                    htmlFor="pref-gloss-captions"
                    className="flex items-center justify-between p-3.5 rounded-xl bg-slate-50 border border-slate-200 cursor-pointer"
                  >
                    <div>
                      <span className="font-bold text-sm text-slate-900 block">
                        Exibir Glosa quando permitida
                      </span>
                      <span className="text-xs text-slate-600">
                        Mostra a transcrição em glosa no dicionário e em demonstrações permitidas.
                      </span>
                    </div>
                    <input
                      id="pref-gloss-captions"
                      type="checkbox"
                      checked={showGlossCaptions}
                      onChange={(e) => setShowGlossCaptions(e.target.checked)}
                      className="w-5 h-5 rounded border-slate-300 text-indigo-600"
                    />
                  </label>

                  <label
                    htmlFor="pref-haptic"
                    className="flex items-center justify-between p-3.5 rounded-xl bg-slate-50 border border-slate-200 cursor-pointer"
                  >
                    <div>
                      <span className="font-bold text-sm text-slate-900 block">
                        Vibração Háptica (Mobile)
                      </span>
                      <span className="text-xs text-slate-600">
                        Feedback tátil complementar ao feedback visual em dispositivos móveis.
                      </span>
                    </div>
                    <input
                      id="pref-haptic"
                      type="checkbox"
                      checked={hapticFeedback}
                      onChange={(e) => setHapticFeedback(e.target.checked)}
                      className="w-5 h-5 rounded border-slate-300 text-indigo-600"
                    />
                  </label>

                  <div className="p-3.5 rounded-xl bg-slate-50 border border-slate-200 flex items-center justify-between gap-4">
                    <label
                      htmlFor="pref-video-speed"
                      className="font-bold text-sm text-slate-900"
                    >
                      Velocidade padrão de vídeo
                    </label>
                    <select
                      id="pref-video-speed"
                      value={defaultVideoSpeed}
                      onChange={(e) =>
                        setDefaultVideoSpeed(Number(e.target.value) as 0.5 | 0.75 | 1)
                      }
                      className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm font-semibold text-slate-800"
                    >
                      <option value={0.5}>0.5x</option>
                      <option value={0.75}>0.75x</option>
                      <option value={1}>1.0x</option>
                    </select>
                  </div>
                </div>
              </div>

              {saveError && <ErrorState message={saveError} />}

              {saveMessage && (
                <div
                  role="status"
                  className="rounded-xl border border-emerald-200 bg-emerald-50 p-3 text-sm font-semibold text-emerald-900 flex items-center gap-2"
                >
                  <CheckCircle2 className="w-4 h-4 text-emerald-600" aria-hidden="true" />
                  <span>{saveMessage}</span>
                </div>
              )}

              <Button type="submit" variant="default" size="lg" disabled={isSaving} className="gap-2">
                <Save className="w-4 h-4" aria-hidden="true" />
                <span>{isSaving ? "Salvando..." : "Salvar alterações"}</span>
              </Button>
            </form>
          </>
        )}
      </div>
    </AppShell>
  );
}
