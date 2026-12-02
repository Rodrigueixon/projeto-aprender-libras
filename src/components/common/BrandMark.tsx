import React from "react";
import { cn } from "@/lib/utils";

interface BrandMarkProps {
  className?: string;
}

/**
 * Marca gráfica própria do Sinaliza em SVG geométrico (sem emojis).
 */
export function BrandMark({ className }: BrandMarkProps) {
  return (
    <div
      className={cn(
        "w-10 h-10 rounded-xl bg-indigo-600 text-white flex items-center justify-center shrink-0",
        className
      )}
      aria-hidden="true"
    >
      <svg
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="2.2"
        strokeLinecap="round"
        strokeLinejoin="round"
        className="w-5 h-5"
      >
        <path d="M18 11V6a2 2 0 0 0-4 0" />
        <path d="M14 10V4a2 2 0 0 0-4 0v6" />
        <path d="M10 10.5V6a2 2 0 0 0-4 0v8" />
        <path d="M18 8a2 2 0 1 1 4 0v6a8 8 0 0 1-8 8h-2a8 8 0 0 1-6.5-3.4l-2.3-3.2a2 2 0 0 1 3.2-2.4L8 14" />
      </svg>
    </div>
  );
}
