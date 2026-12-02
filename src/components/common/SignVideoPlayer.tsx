"use client";

import React, { useEffect, useRef, useState } from "react";
import { Maximize2, Minimize2, Pause, Play, RefreshCw, Repeat, VideoOff } from "lucide-react";
import { cn } from "@/lib/utils";

interface SignVideoPlayerProps {
  src?: string | null;
  caption?: string;
  explanation?: string;
  defaultSpeed?: 0.5 | 0.75 | 1;
  enableSpaceToggle?: boolean;
  className?: string;
}

const SPEEDS: Array<0.5 | 0.75 | 1> = [0.5, 0.75, 1];

export function SignVideoPlayer({
  src,
  caption,
  explanation,
  defaultSpeed = 1,
  enableSpaceToggle = false,
  className,
}: SignVideoPlayerProps) {
  const containerRef = useRef<HTMLDivElement | null>(null);
  const videoRef = useRef<HTMLVideoElement | null>(null);
  const [speed, setSpeed] = useState<0.5 | 0.75 | 1>(defaultSpeed);
  const [isLooping, setIsLooping] = useState(true);
  const [isPaused, setIsPaused] = useState(false);
  const [isFullscreen, setIsFullscreen] = useState(false);
  const [hasError, setHasError] = useState(false);

  useEffect(() => {
    setHasError(false);
    setIsPaused(false);
  }, [src]);

  useEffect(() => {
    if (videoRef.current) {
      videoRef.current.playbackRate = speed;
    }
  }, [speed, src]);

  useEffect(() => {
    const onFsChange = () => {
      setIsFullscreen(Boolean(document.fullscreenElement));
    };
    document.addEventListener("fullscreenchange", onFsChange);
    return () => document.removeEventListener("fullscreenchange", onFsChange);
  }, []);

  const togglePlay = () => {
    const el = videoRef.current;
    if (!el) return;
    if (el.paused) {
      void el.play();
      setIsPaused(false);
    } else {
      el.pause();
      setIsPaused(true);
    }
  };

  const toggleFullscreen = async () => {
    const container = containerRef.current;
    if (!container) return;
    try {
      if (!document.fullscreenElement) {
        await container.requestFullscreen();
      } else {
        await document.exitFullscreen();
      }
    } catch {
      // Fullscreen indisponível no navegador atual; ignora sem quebrar fluxo.
    }
  };

  useEffect(() => {
    if (!enableSpaceToggle) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (
        e.code === "Space" &&
        document.activeElement?.tagName !== "INPUT" &&
        document.activeElement?.tagName !== "TEXTAREA" &&
        document.activeElement?.tagName !== "BUTTON"
      ) {
        e.preventDefault();
        togglePlay();
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [enableSpaceToggle]);

  if (!src || hasError) {
    return (
      <div
        className={cn(
          "w-full aspect-video rounded-2xl bg-slate-900 border border-slate-800 flex flex-col items-center justify-center text-slate-200 p-6 text-center",
          className
        )}
      >
        <VideoOff className="w-8 h-8 text-slate-400 mb-2" aria-hidden="true" />
        <p className="text-sm font-semibold">
          {hasError
            ? "Não foi possível carregar o vídeo demonstrativo."
            : "Vídeo demonstrativo ainda não cadastrado para esta atividade."}
        </p>
        {hasError && (
          <button
            type="button"
            onClick={() => setHasError(false)}
            className="mt-3 inline-flex items-center gap-1.5 px-3.5 py-2 rounded-lg bg-slate-800 hover:bg-slate-700 text-xs font-semibold text-white"
          >
            <RefreshCw className="w-3.5 h-3.5" aria-hidden="true" />
            <span>Recarregar vídeo</span>
          </button>
        )}
      </div>
    );
  }

  return (
    <div
      ref={containerRef}
      className={cn(
        "w-full rounded-2xl bg-slate-950 border border-slate-800 overflow-hidden relative",
        className
      )}
    >
      <video
        ref={videoRef}
        src={src}
        autoPlay
        muted
        playsInline
        loop={isLooping}
        onPlay={() => setIsPaused(false)}
        onPause={() => setIsPaused(true)}
        onError={() => setHasError(true)}
        className="w-full aspect-video object-contain bg-slate-950"
        aria-label={caption || "Vídeo demonstrativo em Libras"}
      />

      <div className="flex flex-wrap items-center justify-between gap-2 bg-slate-900/95 px-3 py-2 text-xs text-slate-200 border-t border-slate-800">
        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={togglePlay}
            className="min-h-[36px] inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-white font-semibold focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-400"
            aria-label={isPaused ? "Reproduzir vídeo" : "Pausar vídeo"}
          >
            {isPaused ? (
              <Play className="w-3.5 h-3.5" aria-hidden="true" />
            ) : (
              <Pause className="w-3.5 h-3.5" aria-hidden="true" />
            )}
            <span>{isPaused ? "Reproduzir" : "Pausar"}</span>
          </button>

          <button
            type="button"
            onClick={() => setIsLooping((prev) => !prev)}
            aria-pressed={isLooping}
            className={cn(
              "min-h-[36px] inline-flex items-center gap-1 px-3 py-1.5 rounded-lg font-semibold transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-400",
              isLooping
                ? "bg-indigo-600 text-white"
                : "bg-slate-800 text-slate-300 hover:text-white"
            )}
          >
            <Repeat className="w-3.5 h-3.5" aria-hidden="true" />
            <span>Repetir</span>
          </button>
        </div>

        <div className="flex items-center gap-2">
          <div className="flex items-center gap-1" role="group" aria-label="Velocidade de reprodução">
            <span className="text-slate-400 mr-1 hidden sm:inline">Velocidade:</span>
            {SPEEDS.map((s) => (
              <button
                key={s}
                type="button"
                onClick={() => setSpeed(s)}
                aria-pressed={speed === s}
                className={cn(
                  "min-h-[36px] px-2.5 py-1 rounded-lg font-semibold transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-400",
                  speed === s
                    ? "bg-white text-slate-900"
                    : "text-slate-300 hover:text-white hover:bg-slate-800"
                )}
              >
                {s}x
              </button>
            ))}
          </div>

          <button
            type="button"
            onClick={() => void toggleFullscreen()}
            aria-label={isFullscreen ? "Sair da tela cheia" : "Abrir vídeo em tela cheia"}
            className="min-h-[36px] px-2.5 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-400"
          >
            {isFullscreen ? (
              <Minimize2 className="w-4 h-4" aria-hidden="true" />
            ) : (
              <Maximize2 className="w-4 h-4" aria-hidden="true" />
            )}
          </button>
        </div>
      </div>

      {(caption || explanation) && (
        <div className="bg-slate-900 px-4 py-2 text-center border-t border-slate-800 space-y-0.5">
          {caption && (
            <p className="text-xs font-bold tracking-wide text-indigo-200">
              {caption}
            </p>
          )}
          {explanation && (
            <p className="text-xs text-slate-300">{explanation}</p>
          )}
        </div>
      )}
    </div>
  );
}
