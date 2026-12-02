# Homologação do Produto — Sinaliza

- **Data:** 2026-12-01
- **Coordenação:** `sinaliza-director`
- **Responsáveis:** `sinaliza-qa-engineer`, `sinaliza-libras-pedagogy`, `sinaliza-product-manager`
- **Ambiente de Homologação Executado:**
  - Backend Go (`backend/cmd/api`) conectado ao **PostgreSQL 16 real** (`sinaliza-postgres` via Docker).
  - Frontend Next.js 15 (`output: "standalone"`) compilado e testado ao vivo em runtime local (`node .next/standalone/server.js`).

---

## 1. Resumo Executivo da Homologação

- **Homologação Técnica do Núcleo de Produto (Backend Go + PostgreSQL + Fluxos Web):** **APROVADA** para ambiente de **homologação/staging**.
- **Liberação para Produção Pública:** **CONDICIONADA** à resolução das 3 pendências externas já mapeadas em [FINAL_QUALITY_AUDIT.md](../quality/FINAL_QUALITY_AUDIT.md) (`AUD-03` atualização `next`/`zod`, `AUD-04` páginas legais `/terms` e `/privacy` + definição de menores LGPD Art. 14, `AUD-05` gravação e validação linguística dos vídeos reais de Libras por pessoas surdas fluentes e educadores).

---

## 2. Resultado das 5 Jornadas Testadas

### Jornada 1 — Novo Estudante (`TestProductHomologation_Journeys1To4_RealPostgres/Jornada_1_Novo_Estudante`)
- **Status:** **APROVADA** (0.11s em `go test -race` contra PostgreSQL 16 real).
- **Fluxo verificado:**
  1. Acesso ao catálogo público `GET /api/v1/courses?language_code=libras` retornando o curso publicado.
  2. Matrícula via `POST /api/v1/courses/{courseId}/enroll` desbloqueando a primeira lição.
  3. Carregamento dos exercícios da Lição 1 sem `is_correct` nem `sign_gloss` vazado.
  4. Resposta incorreta seguida de feedback explicativo real (`"Incorreto: boa noite usa outra configuração e movimento."`) e agendamento imediato do sinal com dificuldade em `user_review_items`.
  5. Saída no meio da lição e retorno posterior: `GET /api/v1/lessons/{lessonId}/exercises` retornou `already_answered_correctly = true` no exercício 1 e `false` no exercício 2, permitindo retomar do ponto exato.
  6. Resolução de exercício de ordenação sintática em Libras (`structure_ordering`), conclusão da lição (`passed = true`), marcação da Unidade 1 como `mastered` em `/api/v1/progress` e execução de revisão pendente em `/api/v1/reviews/due` + `/submit`.

### Jornada 2 — Estudante Recorrente (`TestProductHomologation_Journeys1To4_RealPostgres/Jornada_2_Estudante_Recorrente`)
- **Status:** **APROVADA** (0.03s em `go test -race` contra PostgreSQL 16 real).
- **Fluxo verificado:**
  1. Retorno à trilha (`GET /api/v1/courses/{courseId}/units`) exibindo Lição 1 como `completed` e Lição 2 como `available`.
  2. Repetição de lição já concluída (`GET /api/v1/lessons/{l1ID}`) autorizada com sucesso para reforço de dificuldades.
  3. Avanço para a Lição 2 da Unidade 2, conclusão e atualização real de `completed_lessons: 2` em `GET /api/v1/progress`.

### Jornada 3 — Instrutor (`TestProductHomologation_Journeys1To4_RealPostgres/Jornada_3_Instrutor_Fluxo_Editorial_Completo`)
- **Status:** **APROVADA na API Go e parcialmente coberta na UI `/studio`** (0.16s em `go test -race`).
- **Fluxo verificado na API real:** criação de curso multi-curso (`rascunho`), criação de 2 unidades, 2 lições, entrada de dicionário com os 5 parâmetros fonológicos da Libras, registro de mídia com crédito e termo de cessão, criação de 2 exercícios (múltipla escolha + ordenação sintática), submissão para revisão (`em_revisao`), aprovação pelo administrador (`validado`) e publicação (`publicado`).
- **Observação transparente de produto (`sinaliza-product-manager`):** a interface web `/studio` já permite criar cursos, visualizar cursos autorizados, executar transições editoriais e consultar o histórico imutável; os formulários web dedicados para criar unidades, lições, entradas de dicionário, mídias e exercícios diretamente pela interface `/studio` ficam planejados como incremento de usabilidade pós-homologação (já disponíveis na API `/api/v1/content/*` e em `contentApi`).

### Jornada 4 — Segurança (`TestProductHomologation_Journeys1To4_RealPostgres/Jornada_4_Seguranca_E_Integridade`)
- **Status:** **APROVADA** (0.01s em `go test -race` contra PostgreSQL 16 real).
- **Cenários negativos verificados:**
  - Isolamento entre estudantes: Estudante 2 consulta `/api/v1/progress` e vê apenas seus dados (`completed_lessons: 0`), sem acesso ao Estudante 1.
  - Edição cruzada entre instrutores: Instrutor B tentando editar, submeter ou arquivar curso do Instrutor A recebe `403 Forbidden`.
  - Escalação de privilégio: estudante tentando publicar (`403`) e instrutor tentando auto-validar (`403`).
  - Tentativa de resposta inexistente (`404`) e tentativa de injetar `"is_correct": true` no payload JSON rejeitada com `400 Bad Request` (`DisallowUnknownFields`).
  - Acesso direto à URL de lição bloqueada por estudante não matriculado bloqueado com `403 Forbidden`.
  - Token JWT expirado e token malformado bloqueados com `401 Unauthorized`.

### Jornada 5 — Acessibilidade e Execução Web sem Mouse
- **Status:** **APROVADA após correção encontrada durante a homologação.**
- **Defeito encontrado e corrigido durante esta homologação:**
  - Na inspeção do HTML renderizado em `GET /` no servidor Next.js `standalone`, foi identificado o padrão `<a href="..."><button>...</button></a>` em `Header.tsx`, `src/app/page.tsx`, `courses/page.tsx`, `courses/[slug]/page.tsx`, `learn/page.tsx`, `review/page.tsx` e `LessonPlayerClient.tsx`, o que gerava elementos interativos aninhados prejudicando navegação por `Tab` e leitores de tela.
  - **Correção aplicada:** substituídos por `<Link className={buttonVariants(...)}>` em todos os 7 arquivos; verificado com busca global (`ZERO_LINK_BUTTON_NESTING`).
- **Verificações realizadas:**
  - Servidor Next.js `standalone` respondendo `200 OK` em `/`, `/courses`, `/login` com headers de segurança (`X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: strict-origin-when-cross-origin`) e redirecionamento `307` de `/learn` para `/login?next=%2Flearn` para visitantes não autenticados.
  - Presença de skip link (`Pular para o conteúdo principal`) no HTML inicial, foco visível (`focus-visible:ring-*`), zero emojis em `src/`, suporte a atalhos de teclado (`1`–`4`, `Enter`, `Espaço`, `Esc`) no player e classes `.high-contrast` / `.reduced-motion`.
  - Nota: execução interativa completa com leitor de tela humano (NVDA/VoiceOver) e Playwright em navegador real (`e2e/smoke.spec.ts`) permanece recomendada no pipeline de CI antes do lançamento público.

---

## 3. Verificações Finais Executadas Após Todas as Correções

- `go vet ./...` e `go test -race ./...` (com PostgreSQL 16 real): **100% PASS**.
- `npx tsc --noEmit`, `npm run lint` e `npm run build` (`output: "standalone"`): **100% PASS**.
