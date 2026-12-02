import type { Metadata } from "next";
import { SessionProvider } from "@/features/auth/SessionProvider";
import "./globals.css";

export const metadata: Metadata = {
  title: "Sinaliza — Plataforma de Aprendizagem de Libras",
  description:
    "Aprenda a Língua Brasileira de Sinais de forma visual, acessível, estruturada e pedagogicamente consistente.",
  icons: {
    icon: "data:image/svg+xml,<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'><rect width='32' height='32' rx='8' fill='%234F46E5'/><path d='M10 17v-5a2 2 0 0 1 4 0v4m0-6a2 2 0 0 1 4 0v6m0-4a2 2 0 0 1 4 0v7a6 6 0 0 1-6 6h-2a6 6 0 0 1-5-2.7L7.5 19a1.5 1.5 0 0 1 2.5-1.7' fill='none' stroke='white' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'/></svg>",
  },
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="pt-BR">
      <body className="min-h-screen bg-slate-50 font-sans antialiased text-slate-900">
        <a
          href="#main-content"
          className="sr-only focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-50 focus:px-4 focus:py-2 focus:rounded-lg focus:bg-indigo-700 focus:text-white focus:font-semibold"
        >
          Pular para o conteúdo principal
        </a>
        <SessionProvider>{children}</SessionProvider>
      </body>
    </html>
  );
}
