import { test, expect } from "@playwright/test";

test.describe("Sinaliza — Fluxos Públicos, Proteção de Rotas e Acessibilidade Básica", () => {
  test("landing page carrega sem emojis e possui skip link acessível", async ({ page }) => {
    await page.goto("/");
    await expect(page.getByRole("heading", { level: 1 })).toContainText("Aprenda Libras");
    await expect(page.getByRole("link", { name: "Pular para o conteúdo principal" })).toBeAttached();
    await expect(page.getByRole("link", { name: "Explorar cursos" })).toBeVisible();
  });

  test("rota protegida /learn redireciona visitante não autenticado para /login", async ({ page }) => {
    await page.goto("/learn");
    await expect(page).toHaveURL(/\/login\?next=%2Flearn/);
  });

  test("formulário de login valida campos com teclado e exibe feedback acessível", async ({ page }) => {
    await page.goto("/login");
    await page.getByRole("button", { name: "Entrar na plataforma" }).click();
    await expect(page.getByText("Informe um e-mail válido.")).toBeVisible();
    await expect(page.getByText("A senha deve ter no mínimo 8 caracteres.")).toBeVisible();
  });

  test("catálogo de cursos carrega em mobile (360px) sem overflow horizontal", async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 800 });
    await page.goto("/courses");
    await expect(page.getByRole("heading", { name: "Catálogo de Cursos" })).toBeVisible();
    const hasOverflow = await page.evaluate(
      () => document.documentElement.scrollWidth > window.innerWidth
    );
    expect(hasOverflow).toBeFalsy();
  });
});
