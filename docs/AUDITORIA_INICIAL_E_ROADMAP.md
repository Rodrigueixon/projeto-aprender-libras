# Auditoria Técnica Inicial, Política de Enxugamento e Roadmap — Sinaliza

**Data da Auditoria:** 2026-12-01
**Repositório:** `https://github.com/Rodrigueixon/projeto-aprender-libras` (branch `main`, commit `b0a2a41`)
**Coordenação:** `sinaliza-director` (consolidando análises dos 10 agentes especialistas)
**Escopo desta Etapa:** Auditoria integral sem modificação de código de produto.

---

## 1. Resumo Executivo

O repositório `projeto-aprender-libras` contém hoje um **protótipo visual estático** construído em Next.js 15 (App Router), React 19, TypeScript e Tailwind CSS 3.4, configurado para exportação estática no GitHub Pages (`output: "export"`).

Embora exista uma documentação extensa em `docs/` (`PLANEJAMENTO_SISTEMA_LIBRAS.md`, `ARQUITETURA_TECNICA_LIBRAS.md` e `DESIGN_SYSTEM_E_UI_UX.md`), **há uma lacuna profunda entre o que está documentado e o que está implementado**:

- **Autenticação, persistência de progresso, vídeos de Libras, configurações de acessibilidade e métricas do aluno são 100% simulados/mockados.**
- **Não existe banco de dados provisionado, nem migrations SQL, nem políticas RLS, nem middleware de proteção de rotas, nem dicionário visual, nem revisão espaçada (SRS), nem testes automatizados.**
- **Existe uma contradição arquitetural crítica:** `next.config.ts` força `output: "export"` (site estático no GitHub Pages), o que inviabiliza `@supabase/ssr`, Middleware, Server Actions e Route Handlers documentados em `docs/ARQUITETURA_TECNICA_LIBRAS.md`.
- **Violação generalizada dos princípios atuais do produto:** presença extensiva de emojis em toda a UI e documentação, mascote decorativo ("Tico"), vidas/corações, moedas, XP/níveis gamificados e `GEMINI_API_KEY` no `.env.example`.

---

## 2. Ambiente de Desenvolvimento Identificado

- **SO:** Linux
- **Runtime local:** Node.js `v24.20.0`, npm `11.19.0` (CI em `.github/workflows/deploy.yml` usa Node `20`)
- **Dependências locais:** `node_modules/` não instalado no workspace atual.
- **Stack declarada em `package.json`:**
  - `next`: `^15.1.0`
  - `react` / `react-dom`: `^19.0.0`
  - `typescript`: `^5.7.2` (`strict: true` em `tsconfig.json`)
  - `tailwindcss`: `^3.4.16`, `postcss`: `^8.4.49`, `autoprefixer`: `^10.4.20`
  - `lucide-react`: `^0.468.0`, `class-variance-authority`: `^0.7.1`, `clsx`: `^2.1.1`, `tailwind-merge`: `^2.5.5`
  - `@supabase/ssr`: `^0.5.2`, `@supabase/supabase-js`: `^2.47.10`
  - `react-hook-form`: `^7.54.0`, `@hookform/resolvers`: `^3.9.1`, `zod`: `^3.24.1`
- **Scripts existentes:** `dev`, `build`, `start`, `lint` (faltam `typecheck`, `test`, `test:e2e`).

---

## 3. Auditoria Técnica Detalhada por Dimensão

### 3.1 Estrutura de Diretórios e Arquitetura Atual
- Estrutura em `src/`: `app/`, `components/` (`ui/`, `common/`, `layout/`), `features/` (`curriculum/`, `lesson-player/`), `lib/`, `services/` (`mock/`, `supabase/`), `types/`.
- **Conflito crítico em `next.config.ts`:** `output: "export"`, `basePath: isProd ? "/projeto-aprender-libras" : ""`, `images: { unoptimized: true }`, `trailingSlash: true`.
  - Incompatível com `src/services/supabase/server.ts` (usa `cookies()` de `next/headers`), com `middleware.ts`, com Server Actions e com rotas dinâmicas alimentadas por banco de dados (hoje `src/app/lesson/[id]/page.tsx` depende de `generateStaticParams()` lendo `mockCourse`).
- **Código morto / não utilizado:**
  - `src/features/curriculum/components/LessonCard.tsx` não é importado em nenhum lugar.
  - `src/services/supabase/client.ts` e `src/services/supabase/server.ts` nunca são importados em nenhuma página ou ação.
  - Dependências instaladas e não usadas em nenhum arquivo: `zod`, `react-hook-form`, `@hookform/resolvers`.

### 3.2 Next.js, App Router, TypeScript e Componentes React
- `tsconfig.json` mantém `strict: true` e alias `@/*`.
- **Inconsistências de código encontradas:**
  - `src/components/ui/button.tsx` (linha 49): declara `asChild?: boolean` em `ButtonProps`, mas não usa `@radix-ui/react-slot` e repassa `...props` direto para `<button>` (se `asChild` for passado, vaza atributo inválido ao DOM).
  - `src/features/curriculum/components/LessonNode.tsx` (linhas 33 e 81): envolve um `<button>` dentro de `<Link>` (`<a><button>...</button></a>`), gerando HTML inválido e quebra de navegação por teclado/leitor de tela. Além disso, se um nó for `checkpoint` e `available` simultaneamente, renderiza dois ícones (`Play` e `Trophy`).
  - `src/features/lesson-player/components/LessonPlayerClient.tsx`:
    - `useEffect` de atalhos de teclado (linhas 39–60) referencia `handleCheck` e `handleNext` sem incluí-los nas dependências (risco de closure obsoleta).
    - `currentLives` chega a 0 sem nenhum efeito ou bloqueio.
    - Questões erradas não são reenfileiradas (diferente do documentado).
    - `progressPercent` é calculado sobre `currentExerciseIndex / exercises.length`, nunca atingindo 100% antes da tela final.
  - Múltiplos imports não utilizados em `page.tsx`, `dashboard/page.tsx`, `login/page.tsx`, `profile/page.tsx`, `progress/page.tsx`, `achievements/page.tsx`, `Sidebar.tsx`, `LessonNode.tsx`, `LessonPlayerClient.tsx`, `UnitCard.tsx`.

### 3.3 Tailwind CSS, shadcn/ui e Design System
- `tailwind.config.ts` usa Tailwind CSS `3.4.16` com tokens customizados (`primary`, `accent`, `destructive`, `success`, `boxShadow` 3D).
- **Classes inválidas para Tailwind 3.4 (sintaxe de Tailwind v4):** `shadow-xs` e `backdrop-blur-xs` aparecem em `dashboard/page.tsx`, `learn/page.tsx`, `profile/page.tsx`, `progress/page.tsx`, `achievements/page.tsx`, `Sidebar.tsx`, `UnitCard.tsx`, `LivesIndicator.tsx`, `StreakIndicator.tsx` e `XpIndicator.tsx`. Em Tailwind 3.4, essas classes não geram CSS.
- **Classe inexistente:** `border-b-6` em `LessonNode.tsx` (linhas 40, 43, 46, 49) — Tailwind 3 só fornece `border-b-0`, `2`, `4`, `8`.
- **Violação do Princípio 6 (Zero Emojis):** emojis presentes em 15 arquivos (`layout.tsx` inclusive no favicon SVG, `page.tsx`, `learn/page.tsx`, `dashboard/page.tsx`, `progress/page.tsx`, `achievements/page.tsx`, `profile/page.tsx`, `login/page.tsx`, `register/page.tsx`, `Header.tsx`, `Sidebar.tsx`, `TopStats.tsx`, `LessonNode.tsx`, `LessonPlayerClient.tsx`, `userData.ts`, além de `README.md`).
- **Identidade visual:** ainda inspirada no Duolingo (mascote Tico, corações, chama de ofensiva, botões 3D gamificados, trilha em zigue-zague com balão de mascote).

### 3.4 Supabase, Autenticação, Autorização, Banco de Dados e RLS
- **Autenticação (`/login`, `/register`):** 100% simulada com `setTimeout(..., 600)` redirecionando para `/learn`. Link "Esqueceu a senha?" aponta para `href="#"`. Botões "Editar Perfil" e "Sair da Conta" em `/profile` não possuem manipuladores.
- **Autorização e Middleware:** `src/middleware.ts` não existe; todas as rotas internas (`/learn`, `/dashboard`, `/progress`, `/profile`, `/lesson/[id]`) são públicas sem checagem de sessão.
- **Banco de Dados e Migrations:** Nenhum diretório `supabase/` nem arquivos SQL versionados existem no repositório.
- **`src/types/database.types.ts`:** escrito manualmente e incompleto. Contém apenas 5 tabelas (`profiles`, `user_stats`, `courses`, `units`, `lessons`), sem `Insert`/`Update` em 4 delas, e omite `signs`, `sign_videos`, `exercises`, `exercise_options`, `user_lesson_progress`, `user_exercise_attempts` e tabelas de SRS.
- **Fallbacks silenciosos perigosos:** `src/services/supabase/client.ts` e `server.ts` usam `"https://exemplo-sinaliza.supabase.co"` e `"exemplo-anon-key"` caso as variáveis de ambiente não existam, mascarando erros de configuração.
- **Falha conceitual de RLS na documentação:** `docs/ARQUITETURA_TECNICA_LIBRAS.md` (linhas 335–338) propõe `CREATE POLICY ... ON public.profiles FOR SELECT TO authenticated USING (true)` justificando "rankings/comunidade". Como o Sinaliza não é rede social nem terá rankings, isso exporia desnecessariamente perfis de todos os estudantes (risco de privacidade/LGPD).

### 3.5 Sistema de Lições, Exercícios, Dicionário e Conteúdos Pedagógicos
- **Ausência total de vídeos reais:** `LessonPlayerClient.tsx` (linhas 178–212) renderiza uma caixa escura com emoji saltitante; os botões de velocidade (`0.5x`, `0.75x`, `1.0x`) apenas mudam estado React sem efeito em mídia.
- **Falhas pedagógicas concretas nos dados mock (`src/services/mock/curriculumData.ts`):**
  1. `LessonPlayerClient.tsx` exibe `currentExercise.signGloss` (ex.: `"LETRA-A"`, `"LETRA-L"`, `"LETRA-K"`) na tela da pergunta, **entregando a resposta ao aluno** antes de responder.
  2. `ex-1-2` tem o enunciado *"Identifique a letra correta com os dedos estendidos em formato de 'L'"*, revelando a resposta no próprio texto.
  3. `ex-2-1` cobra a **Letra K** dentro da `lesson-2` intitulada **"Letras N até Z"**.
  4. Apenas 2 lições (`lesson-1` e `lesson-2`) têm 2 exercícios cada (4 exercícios ao todo). As lições `lesson-3` a `lesson-7` não têm exercícios.
  5. Nenhum exercício implementa `sign_to_image`, `text_to_sign`, `word_order`, `parameter_id` ou contextualização real de Libras.
  6. Nenhuma origem, referência bibliográfica ou status de validação por pessoas surdas fluentes está registrada.
- **Dicionário visual de Libras:** ausente do código e da navegação (`Sidebar.tsx`).
- **Revisão espaçada (SRS):** ausente do código, dos tipos e do DER documentado.
- **Persistência de progresso:** inexistente; concluir uma lição não altera o estado de nenhuma unidade ou estatística.

### 3.6 Responsividade, Acessibilidade (WCAG 2.2 AA), Performance e SEO
- **Acessibilidade:**
  - Falta respeito a `prefers-reduced-motion` (há `animate-bounce` e `animate-pulse` contínuos).
  - `<button>` dentro de `<Link>` em `LessonNode.tsx`.
  - Checkboxes em `/profile` sem `<label htmlFor>` associado e sem estado controlado.
  - `FeedbackBanner.tsx` combina `role="alert"` com `aria-live="polite"` (conflito de semântica ARIA).
  - `LessonPlayerClient.tsx` aplica `select-none` na página toda, prejudicando leitores e ferramentas de assistência.
  - Ausência de link "Pular para o conteúdo principal" (*skip link*).
  - Atalhos `Espaço` e `Esc` documentados em `DESIGN_SYSTEM_E_UI_UX.md` não estão implementados no player.
- **Performance e Mídia:** `next.config.ts` desabilita otimização de imagens (`unoptimized: true`); `mockUserProfile.avatarUrl` aponta para URL externa do Unsplash sem garantia de disponibilidade nem controle de privacidade.
- **SEO:** apenas `metadata` básica em `src/app/layout.tsx` (com texto focado em "gamificada" e favicon com emoji). Falta `metadata` específica nas páginas públicas, `robots.txt` e `sitemap.xml` quando aplicável.

### 3.7 Segurança, Privacidade e Testes
- **Segurança:**
  - `.env.example` lista `GEMINI_API_KEY` sem necessidade aprovada.
  - Nenhum cabeçalho de segurança HTTP (`CSP`, `X-Frame-Options`, `Referrer-Policy`, `X-Content-Type-Options`) configurado em `next.config.ts`.
  - Termos de Uso e Política de Privacidade citados em `/register` não existem como páginas nem documentos reais.
  - Ausência de definição formal sobre admissão de menores de idade (LGPD Art. 14) e consentimento.
  - Câmera/MediaPipe citada em `lesson-3` sem avaliação de privacidade nem implementação.
- **Testes automatizados:** 0% — nenhum framework de teste (`vitest`, `jest`, `playwright`, `@testing-library/react`, `axe-core`) está configurado.

---

## 4. Comparativo: Documentação (`docs/`) vs. Implementação Real

| Item Documentado em `docs/` e `README.md` | Status Real no Código |
|---|---|
| Autenticação real com `@supabase/ssr` e cookies `HttpOnly` | **Simulado** (`setTimeout` em `/login` e `/register`) |
| `src/middleware.ts` com refresh de sessão e RBAC | **Inexistente** |
| Banco PostgreSQL com 12+ tabelas e RLS | **Inexistente** (nenhuma migration SQL) |
| Server Actions com validação Zod | **Inexistente** (`zod` não importado) |
| Player de vídeo HD com loop, velocidade e múltiplos ângulos | **Simulado** (`<div>` com emoji; botões sem efeito) |
| 6 tipos de exercício (incluindo imagem, ordem sintática, parâmetros) | **Incompleto** (apenas múltipla escolha textual básica em 2 lições) |
| Persistência de progresso e desbloqueio sequencial | **Inexistente** (dados estáticos em `mockCourse`) |
| Dicionário interativo de sinais (`/dictionary`) | **Inexistente** |
| Sistema de Repetição Espaçada (SRS) | **Inexistente** |
| Configurações de acessibilidade (alto contraste, vibração, glosa) | **Simulado** (checkboxes não controlados em `/profile`) |
| Vidas, regeneração de 4h, moedas, loja, conquistas, mascote Tico | **Parcialmente mockado na UI** (e **candidato à remoção**) |
| Reconhecimento via câmera (MediaPipe) | **Inexistente** (apenas título de `lesson-3`) |
| Tutor IA com Gemini (`/api/ai/chat`) | **Inexistente** (apenas `GEMINI_API_KEY` no `.env.example`) |
| Testes automatizados e auditoria WCAG | **Inexistente** |

---

## 5. Política de Enxugamento: Inventário e Classificação (A / B / C / D)

Classificação de todas as funcionalidades existentes (no código e na documentação):

### Categoria A — Essencial para Aprendizagem (MANTER E CONSTRUIR DE VERDADE)
1. **Autenticação e perfil do estudante** (`/login`, `/register`, `/profile` com preferências funcionais de acessibilidade e privacidade).
2. **Estrutura curricular e Trilha de aprendizagem** (`/learn`, `UnitCard`, `LessonNode` corrigido sem aninhamento inválido).
3. **Player de lições com reprodução real de vídeo em Libras** (`/lesson/[id]`, controles reais de velocidade `0.5x/0.75x/1.0x`, loop, alternância de ângulo, exibição opcional de glosa apenas quando pedagogicamente apropriada).
4. **Exercícios interativos de Libras** (reconhecimento visual, associação sinal-contexto/imagem, identificação de parâmetros fonológicos, organização sintática).
5. **Feedback imediato pedagógico** (`FeedbackBanner` corrigido, com explicação linguística clara e sem dependência de áudio).
6. **Progresso e domínio de conteúdo** (`/progress` com métricas reais de domínio de unidades e sinais, sem dados fictícios).
7. **Dicionário visual de Libras** (`/dictionary` — a implementar com busca, categorias, vídeos e os 5 parâmetros).
8. **Sistema de revisão espaçada (SRS)** (`/review` — a implementar com persistência real).
9. **Acessibilidade nativa (WCAG 2.2 AA)** (teclado, foco, contraste, `prefers-reduced-motion`, zero dependência de áudio).
10. **Gerenciamento essencial de conteúdo** (estrutura de autoria, revisão linguística, licenciamento de mídias e publicação controlada).

### Categoria B — Complementar e Justificável (AVALIAR MANTER ENXUTO)
1. **Landing Page (`/`)**: manter simples, visual-first, apresentando o propósito educacional do Sinaliza sem demonstração falsa de vídeo, sem emojis e sem mascote.
2. **Constância de estudo (dias ativos / meta pessoal opcional)**: substituir "ofensiva punitiva com chama/freeze" por um indicador sereno de dias de prática e meta pessoal configurável pelo estudante.
3. **Painel inicial (`/dashboard`)**: avaliar consolidação com `/learn` para evitar navegação redundante; manter apenas se agregar valor claro (próxima lição + revisões pendentes do dia).

### Categoria C — Desnecessária (CANDIDATAS À REMOÇÃO COM ANÁLISE DE IMPACTO)

| Funcionalidade / Elemento | Arquivos Afetados | Impacto da Remoção |
|---|---|---|
| **Vidas / Corações limitantes** | `LivesIndicator.tsx`, `TopStats.tsx`, `LessonPlayerClient.tsx`, `dashboard/page.tsx`, `profile/page.tsx`, `page.tsx`, `userData.ts`, `gamification.types.ts`, `database.types.ts` | Baixo impacto estrutural; elimina mecânica punitiva que atrapalha o aprendizado. Requer atualizar `TopStats`, `LessonPlayerClient` e tipos. |
| **Mascote Tico (macaco-prego)** | `Sidebar.tsx`, `LessonNode.tsx`, `dashboard/page.tsx`, `page.tsx`, `README.md`, `DESIGN_SYSTEM_E_UI_UX.md` | Impacto puramente visual; reduz poluição e remove emojis. |
| **Moedas / Gemas e Loja Virtual (`/shop`)** | `userData.ts` (`coins`, `streakFreezeCount`), `gamification.types.ts`, `database.types.ts`, `docs/` | Sem dependência de UI ativa; remoção limpa em tipos e documentação. |
| **Rankings / Ligas / Duelos** | Apenas em `docs/PLANEJAMENTO_SISTEMA_LIBRAS.md` e política RLS de `profiles` em `docs/ARQUITETURA_TECNICA_LIBRAS.md` | Zero impacto no código; melhora privacidade ao fechar leitura pública de `profiles`. |
| **XP inflacionado / Níveis cosméticos** | `XpIndicator.tsx`, `TopStats.tsx`, `LessonPlayerClient.tsx`, `LessonNode.tsx`, `LessonCard.tsx`, `dashboard/page.tsx`, `progress/page.tsx`, `profile/page.tsx`, `curriculum.types.ts`, `gamification.types.ts` | Médio impacto de limpeza em UI/tipos; substituir por indicadores reais de lições concluídas e domínio de vocabulário. |
| **Galeria de Conquistas (`/achievements`)** | `src/app/achievements/page.tsx`, `Sidebar.tsx`, `dashboard/page.tsx`, `userData.ts`, `gamification.types.ts` | Remoção limpa de rota e item de menu; marcos reais de domínio ficam em `/progress`. |
| **Tutor IA / Gemini** | `.env.example` (`GEMINI_API_KEY`) e `docs/` | Zero impacto no código; evita complexidade e custo sem justificativa pedagógica validada. |
| **Emojis em UI, favicon e docs** | 15 arquivos em `src/` + `README.md` | Substituir por ícones `lucide-react` e marca SVG própria do Sinaliza. |
| **Componente órfão `LessonCard.tsx`** | `src/features/curriculum/components/LessonCard.tsx` | Zero dependentes; pode ser removido com segurança se a trilha usar apenas `LessonNode`. |

### Categoria D — Precisa de Investigação (DECISÕES PENDENTES)
1. **Estratégia de Hospedagem e Renderização (`output: "export"` vs. SSR):** definir se o projeto sairá do GitHub Pages estático para hospedagem com suporte a Next.js Server Runtime (Vercel / Cloudflare / Node) para viabilizar `@supabase/ssr`, Middleware e Server Actions com segurança.
2. **Produção e Licenciamento dos Vídeos de Libras:** definir como serão gravados ou obtidos vídeos reais com sinalizadores surdos fluentes, termos de cessão de imagem, formato técnico (WebM/MP4) e fluxo de validação linguística.
3. **Reconhecimento por Câmera (MediaPipe / `lesson-3`):** investigar viabilidade pedagógica, acurácia real e requisitos de privacidade/LGPD antes de decidir se entra no escopo futuro ou é descartado definitivamente.
4. **Admissão de Menores de Idade (LGPD Art. 14):** definir se a plataforma atenderá menores de 18 anos e qual mecanismo de consentimento parental será exigido.
5. **Consolidação de Rotas (`/dashboard` vs. `/learn`):** confirmar se a navegação principal será simplificada para 4 áreas essenciais (`/learn`, `/dictionary`, `/review`, `/progress` + `/profile`).

---

## 6. Matriz de Riscos Identificados

| Severidade | Risco | Evidência | Mitigação |
|---|---|---|---|
| **Crítica** | Incompatibilidade entre `output: "export"` e arquitetura SSR/Supabase | `next.config.ts` vs. `src/services/supabase/server.ts` | Resolver na Fase 2/3 com ADR formal de hospedagem antes de codificar Auth/Backend. |
| **Crítica** | Ausência total de vídeos reais de Libras e conteúdo validado | `LessonPlayerClient.tsx` e `curriculumData.ts` | Definir protocolo de mídia e validação com pessoas surdas fluentes na Fase 4; impedir publicação de sinais não validados. |
| **Crítica** | Autenticação simulada e ausência de banco/RLS | `login/page.tsx`, `register/page.tsx`, ausência de `supabase/migrations/` | Implementar Supabase Auth, migrations, RLS restritiva e validação Zod antes de qualquer release. |
| **Alta** | Exposição indevida de `profiles` se seguida a RLS documentada | `docs/ARQUITETURA_TECNICA_LIBRAS.md` (linha 335) | Aplicar RLS estrita (`auth.uid() = id`) para `profiles` e dados de aprendizagem. |
| **Alta** | Barreiras de acessibilidade (HTML inválido, falta de `prefers-reduced-motion`, labels ausentes) | `LessonNode.tsx`, `profile/page.tsx`, `FeedbackBanner.tsx` | Revisão sistemática do Design System (Fase 5) + testes automatizados `axe-core` (Fase 8). |
| **Alta** | Ausência total de testes automatizados e pipeline de CI de qualidade | `package.json` e `.github/workflows/deploy.yml` | Configurar CI com `tsc --noEmit`, `lint`, Vitest e Playwright desde a Fase 6. |
| **Média** | Fallbacks silenciosos de credenciais Supabase | `src/services/supabase/client.ts` e `server.ts` | Falhar explicitamente quando `NEXT_PUBLIC_SUPABASE_URL` ou `ANON_KEY` não estiverem configuradas. |
| **Média** | Classes Tailwind v4 usadas em projeto v3 (`shadow-xs`, `backdrop-blur-xs`, `border-b-6`) | Múltiplos componentes em `src/` | Padronizar tokens e corrigir classes na Fase 5/6. |

---

## 7. Roadmap Priorizado de Desenvolvimento

O roadmap segue estritamente as 10 fases definidas na governança:

### Etapa I — Fundação, Enxugamento e Decisões (Fases 2, 3, 4 e 5)
1. **Decisões Bloqueantes (Fase 2):** aprovar hospedagem com SSR (ou definir modelo alternativo), aprovar remoção da Categoria C, definir política de menores/LGPD e estratégia de gravação/validação de vídeos.
2. **Arquitetura Definitiva (Fase 3):** publicar ADRs, remover conflito de `output: "export"` (se aprovado SSR), desenhar schema PostgreSQL enxuto (sem tabelas de loja/moedas/vidas e com tabelas de sinais, vídeos, progresso, tentativas e SRS) e políticas RLS restritivas.
3. **Currículo e Protocolo Pedagógico (Fase 4):** estruturar Unidades 1 a 3 com objetivos claros, corrigir erros conceituais, criar templates de exercícios variados, definir algoritmo SRS e inventário de mídias/licenças com status de validação linguística.
4. **Design System Próprio e Acessível (Fase 5):** criar marca visual SVG do Sinaliza, remover emojis/mascote, corrigir tokens Tailwind 3, definir navegação simplificada e checklist WCAG 2.2 AA.

### Etapa II — Implementação Incremental dos Módulos Essenciais (Fases 6 e 7)
5. **Sprint 1 — Base Real, Enxugamento e Autenticação:**
   - Remover elementos da Categoria C e código morto com verificação de impacto.
   - Criar `supabase/migrations/` (profiles, acessibilidade, currículo, sinais, vídeos, progresso, SRS) + RLS + geração automática de `database.types.ts`.
   - Implementar Auth real (cadastro, login, logout, recuperação de senha, `middleware.ts`) com React Hook Form + Zod.
   - Configurar pipeline de qualidade (`typecheck`, `lint`, Vitest).
6. **Sprint 2 — Trilha Curricular e Player de Vídeo Real:**
   - Implementar componente `SignVideoPlayer` real (`<video>` com WebM/MP4, velocidade `0.5x/0.75x/1.0x`, loop, alternância de ângulo, fallback de erro, controle por teclado `Espaço` e glosa controlada).
   - Conectar `/learn` e `/lesson/[id]` ao banco real com desbloqueio progressivo real e persistência transacional.
   - Implementar tipos de exercício pedagógicos (`sign_to_text`, `sign_to_image`, `text_to_sign`, `parameter_id`, `word_order`) com reenfileiramento de erros.
7. **Sprint 3 — Dicionário Visual, Revisão Espaçada e Progresso Real:**
   - Implementar `/dictionary` com busca, filtro por tema/parâmetro, vídeo real e anotações dos 5 parâmetros fonológicos.
   - Implementar `/review` com motor de repetição espaçada (SRS) persistido no PostgreSQL.
   - Refatorar `/progress` e `/profile` para exibir domínio real de vocabulário/unidades e persistir preferências de acessibilidade (alto contraste, movimento reduzido, legenda de glosa).
8. **Sprint 4 — Gestão Essencial de Conteúdo:**
   - Implementar fluxo protegido por RBAC (`instructor` / `admin`) para cadastro de sinais, upload controlado de vídeos no Supabase Storage, registro de licença/crédito e fluxo de validação linguística (`rascunho` -> `em_revisao` -> `validado`).

### Etapa III — Qualidade, Auditorias e Homologação (Fases 8, 9 e 10)
9. **Testes e Auditorias (Fase 8):** suíte E2E (Playwright) nos fluxos críticos, auditoria automatizada e manual WCAG 2.2 AA, auditoria de segurança/RLS/LGPD e revisão linguística do conteúdo inicial.
10. **Correções e Homologação (Fases 9 e 10):** zerar defeitos críticos/altos, validar os 12 critérios da Definição de Pronto, publicar Termos de Uso e Política de Privacidade reais e atualizar integralmente `README.md` e `docs/`.

---

## 8. Critérios Objetivos de Conclusão do Projeto

O projeto Sinaliza será considerado pronto para entrega/produção quando atender simultaneamente a todos os critérios abaixo:

1. **Propósito e Enxugamento:** zero funcionalidades supérfluas (sem vidas, moedas, loja, rankings, ligas, mascote, cosméticos ou IA não justificada) e zero emojis na interface e documentação.
2. **Rigor Linguístico:** 100% do conteúdo publicado em produção revisado sob os 5 parâmetros da Libras e validado com participação de pessoas surdas fluentes / educadores de Libras, com origem e direitos de uso das mídias documentados.
3. **Execução Ponta a Ponta:** autenticação, trilha, player com vídeos reais, exercícios, dicionário visual, revisão espaçada, progresso e preferências de acessibilidade funcionando integralmente com persistência real no Supabase (zero mocks em produção).
4. **Qualidade Técnica:** `tsc --noEmit`, `npm run lint`, testes unitários, de integração e E2E passando em CI sem regressões.
5. **Acessibilidade:** conformidade validada com WCAG 2.2 Nível AA (mobile e desktop, navegação 100% por teclado, `prefers-reduced-motion`, contraste adequado e zero dependência de áudio).
6. **Segurança e Privacidade:** RLS ativa e verificada em 100% das tabelas, validação Zod server-side, headers de segurança configurados, zero segredos expostos, dependências auditadas e conformidade LGPD (incluindo política de privacidade real e tratamento adequado de menores, se aplicável).
7. **Documentação Fiel:** `README.md` e `docs/` refletindo exatamente o sistema implementado e validado.
