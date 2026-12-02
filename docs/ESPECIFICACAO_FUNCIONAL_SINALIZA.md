# Especificação Funcional e Contratos de Produto — Sinaliza

- **Versão:** 1.0 (Pós-Enxugamento e Arquitetura Go + PostgreSQL + OpenAPI)
- **Data:** 2026-12-01
- **Responsáveis:** `sinaliza-product-manager`, `sinaliza-ux-ui-accessibility`, `sinaliza-security-privacy-engineer`, `sinaliza-qa-engineer`
- **Coordenação:** `sinaliza-director`

---

## 1. Visão do Produto e Escopo Multi-Curso

O **Sinaliza — Conectando Mundos pelas Mãos** é uma plataforma educacional visual-first, acessível e enxuta, projetada para suportar múltiplos cursos e inaugurada com o ensino da **Língua Brasileira de Sinais (Libras)**.

Cada módulo existe exclusivamente para melhorar a compreensão, retenção e autonomia de aprendizagem do estudante. Mecânicas punitivas ou decorativas (vidas, moedas, loja, rankings, ligas, mascote, emojis, rede social e IA sem justificativa) foram removidas do escopo.

---

## 2. Requisitos Funcionais por Módulo (10 Módulos Essenciais)

### Módulo 1 — Autenticação e Perfil (`M1`)
- **RF-01 (Cadastro e Autenticação):** permitir cadastro com nome de exibição, e-mail e senha (mínimo 8 caracteres), login, renovação de sessão via refresh token rotacionado e logout real.
- **RF-02 (Perfil e Privacidade):** permitir visualizar/editar nome de exibição, meta pessoal diária de estudo (não punitiva) e fuso horário; permitir exclusão de conta e dados pessoais (LGPD).
- **RF-03 (Preferências de Acessibilidade Persistidas):** permitir configurar e persistir alto contraste, movimento reduzido, exibição de legendas/glosa em vídeos (quando permitido pelo exercício), velocidade padrão de vídeo (`0.5x`, `0.75x`, `1.0x`) e feedback háptico em dispositivos móveis.

### Módulo 2 — Estrutura Curricular Multi-Curso (`M2`)
- **RF-04 (Catálogo de Cursos):** listar cursos publicados com idioma/modalidade, nível, objetivos e percentual real de conclusão do estudante, permitindo matrícula em múltiplos cursos (começando por *Libras — Fundamentos de Comunicação A1*).
- **RF-05 (Hierarquia Curricular):** organizar cada curso em `Curso -> Unidades -> Lições -> Exercícios`, com objetivos de aprendizagem claros por unidade.

### Módulo 3 — Trilha de Aprendizagem (`M3`)
- **RF-06 (Trilha Progressiva):** exibir as unidades e lições do curso ativo com estados claros (`locked`, `available`, `in_progress`, `completed`), desbloqueando a próxima lição após conclusão da anterior com aproveitamento mínimo definido (padrão 80%).
- **RF-07 (Continuidade Rápida):** destacar a próxima lição recomendada e o total de revisões pendentes do dia diretamente na entrada da trilha, eliminando a necessidade de telas redundantes.

### Módulo 4 — Player de Lições (`M4`)
- **RF-08 (Player de Vídeo Visual-First):** reproduzir vídeos reais em formato leve (WebM/MP4) sem dependência de áudio, com controles acessíveis de: reprodução/pausa (`Espaço`), repetição contínua (loop), velocidade (`0.5x`, `0.75x`, `1.0x`) e alternância de ângulo (frontal/lateral) quando disponível.
- **RF-09 (Sessão de Lição sem Distrações):** exibir barra de progresso real, botão de saída com confirmação (`Esc`), validação de resposta no servidor e reenfileiramento automático das questões erradas ao final da sessão até a fixação (sem perda de vidas).

### Módulo 5 — Exercícios Interativos (`M5`)
- **RF-10 (Formatos Pedagógicos):** suportar de forma incremental:
  1. `sign_to_text`: vídeo do sinal -> seleção do significado/contexto correto em português (sem exibir a glosa como dica na pergunta).
  2. `sign_to_image`: vídeo do sinal -> seleção da imagem/situação correspondente.
  3. `text_to_sign`: conceito/contexto -> seleção entre vídeos de sinais.
  4. `parameter_id`: vídeo do sinal -> identificação de parâmetro fonológico (CM, PA, M, O ou ENM).
  5. `word_order`: blocos de conceitos/glosas -> organização respeitando a sintaxe da Libras.
  6. `context_comprehension`: diálogo curto ou situação comunicativa em vídeo -> escolha da resposta contextual adequada.
- **RF-11 (Feedback Pedagógico Imediato):** exibir banner visual inequívoco (ícone + cor contrastada + texto explicativo) tanto no acerto quanto no erro, detalhando o traço visual/linguístico relevante.

### Módulo 6 — Dicionário Visual de Libras (`M6`)
- **RF-12 (Consulta e Busca):** disponibilizar `/dictionary` com busca por termo em português ou glosa, filtro por categoria temática, unidade do curso ou parâmetro fonológico (CM/PA).
- **RF-13 (Ficha Completa do Sinal):** exibir vídeo em loop/velocidade ajustável, tradução contextual, exemplos de uso, notas regionais, os 5 parâmetros fonológicos, crédito do sinalizador e status de validação linguística.

### Módulo 7 — Sistema de Revisão Espaçada (`M7`)
- **RF-14 (Agendamento Inteligente — SRS):** registrar automaticamente os sinais praticados em `user_review_items` e calcular a próxima data de revisão usando algoritmo SM-2 adaptado conforme desempenho do aluno.
- **RF-15 (Sessão de Revisão em `/review`):** apresentar fila de sinais vencidos priorizando itens com maior taxa de erro ou intervalo expirado, atualizando o nível de domínio (`new`, `learning`, `reviewing`, `mastered`) ao final de cada item.

### Módulo 8 — Progresso e Domínio do Conteúdo (`M8`)
- **RF-16 (Painel de Domínio Real em `/progress`):** exibir progresso por curso/unidade, contagem de sinais dominados vs. em aprendizagem, taxa de acerto recente e histórico real de dias ativos na semana (sem XP artificial ou ranking).

### Módulo 9 — Acessibilidade (`M9`)
- **RF-17 (Conformidade WCAG 2.2 AA):** operação integral por teclado (`Tab`, `1`–`4`, `Enter`, `Espaço`, `Esc`), foco visível de alto contraste, link "Pular para o conteúdo principal", respeito a `prefers-reduced-motion`, modo alto contraste funcional e zero dependência de áudio.

### Módulo 10 — Gerenciamento Essencial de Conteúdo (`M10`)
- **RF-18 (Curadoria e Fluxo de Validação):** disponibilizar endpoints administrativos protegidos por RBAC (`instructor`/`admin`) para cadastrar/editar cursos, unidades, lições, sinais, exercícios e vídeos, exigindo metadados de origem, licença/cessão de imagem e aprovação de `validation_status` (`draft` -> `in_review` -> `validated`) antes da publicação.

---

## 3. Requisitos Não Funcionais (RNF)

| ID | Categoria | Critério Objetivo |
|---|---|---|
| **RNF-01** | Acessibilidade | Conformidade WCAG 2.2 Nível AA; 0 violações críticas/sérias no `axe-core`; 100% operável sem áudio e apenas por teclado. |
| **RNF-02** | Linguagem Visual | Zero emojis em código de UI, favicon, mensagens da API e documentação; uso exclusivo de ícones funcionais consistentes (`lucide-react` ou SVG próprio). |
| **RNF-03** | Performance de Vídeo | Vídeos otimizados (WebM VP9 / MP4 H.264, < 2 MB por clipe curto), preload inteligente e fallback claro em caso de erro de rede. |
| **RNF-04** | Segurança e Privacidade | Argon2id para senhas, JWT curto + refresh rotacionado em cookie `HttpOnly`, validação estrita de payload no backend Go, isolamento total por `user_id`, headers HTTP seguros e conformidade LGPD. |
| **RNF-05** | Contrato de API | 100% dos endpoints versionados em `/api/v1` documentados em `backend/api/openapi.yaml` (OpenAPI 3.1) com erros no formato RFC 7807. |
| **RNF-06** | Qualidade e Testes | Testes unitários e de integração em Go (`go test ./...`) cobrindo auth, progressão, SRS e RBAC; testes de frontend e E2E (Playwright + `axe-core`) nos fluxos críticos. |
| **RNF-07** | Responsividade | Layout funcional e confortável de 360px (mobile) a 1920px+ (desktop), com alvos de toque >= 44x44px. |
| **RNF-08** | Integridade | Zero funcionalidades simuladas ou dados mockados em produção. |

---

## 4. Arquitetura de Navegação Consolidada (Frontend Next.js)

Sem reescrever o frontend existente, a evolução incremental consolidará a navegação em 4 áreas centrais + perfil:

| Rota | Papel | Status na Transição |
|---|---|---|
| `/` | Apresentação visual-first do Sinaliza | Refatorar futuramente (remover emojis, mascote e falso vídeo) |
| `/login` e `/register` | Autenticação real via `/api/v1/auth/*` | Conectar à API Go com React Hook Form + Zod |
| `/learn` | Trilha do curso ativo + cartão de continuidade e revisões pendentes | Evoluir para consumir `/api/v1/courses/*` (absorvendo o essencial de `/dashboard`) |
| `/lesson/[id]` | Player imersivo com vídeo real e exercícios | Conectar à API Go, corrigir bugs e remover vidas |
| `/dictionary` | Dicionário visual de Libras | Nova rota consumindo `/api/v1/dictionary` |
| `/review` | Sessão de revisão espaçada (SRS) | Nova rota consumindo `/api/v1/reviews/*` |
| `/progress` | Domínio de vocabulário, unidades e constância real | Conectar a `/api/v1/progress/summary` |
| `/profile` | Dados da conta, acessibilidade persistida, privacidade/LGPD | Conectar a `/api/v1/me` e `/api/v1/me/preferences` |
| `/dashboard` e `/achievements` | Rotas legadas do protótipo | Deprecar gradualmente (redirecionar `/dashboard` -> `/learn` e remover `/achievements` na fase de enxugamento) |

---

## 5. Mapa de Endpoints da REST API v1 (Contrato Base para OpenAPI)

| Domínio | Método e Rota | Auth / Papel | Finalidade |
|---|---|---|---|
| Saúde | `GET /api/v1/health` | Público | Status da API e conectividade PostgreSQL |
| Auth | `POST /api/v1/auth/register` | Público | Criar conta (`student`) + aceitar termos |
| Auth | `POST /api/v1/auth/login` | Público | Autenticar e emitir cookies de sessão |
| Auth | `POST /api/v1/auth/refresh` | Cookie Refresh | Rotacionar refresh token e emitir novo access token |
| Auth | `POST /api/v1/auth/logout` | Autenticado | Revogar refresh token e limpar sessão |
| Perfil | `GET /api/v1/me` | Autenticado | Dados do usuário, perfil e preferências |
| Perfil | `PATCH /api/v1/me/profile` | Autenticado | Atualizar nome, meta diária e fuso horário |
| Perfil | `PATCH /api/v1/me/preferences` | Autenticado | Atualizar preferências de acessibilidade |
| Perfil | `DELETE /api/v1/me` | Autenticado | Exclusão de conta e dados pessoais (LGPD) |
| Cursos | `GET /api/v1/courses` | Público/Auth | Listar cursos publicados (com progresso se autenticado) |
| Cursos | `POST /api/v1/courses/{courseId}/enroll` | Autenticado | Matricular estudante e desbloquear primeira lição |
| Cursos | `GET /api/v1/courses/{courseId}/path` | Autenticado | Unidades e lições com status real do estudante |
| Lições | `GET /api/v1/lessons/{lessonId}` | Autenticado | Carregar exercícios da lição (sem `is_correct`) |
| Lições | `POST /api/v1/lessons/{lessonId}/attempts` | Autenticado | Validar resposta de um exercício e retornar feedback |
| Lições | `POST /api/v1/lessons/{lessonId}/complete` | Autenticado | Consolidar conclusão, desbloquear próxima lição e agendar SRS |
| Dicionário | `GET /api/v1/dictionary` | Autenticado | Buscar sinais validados (texto, curso, categoria, parâmetro) |
| Dicionário | `GET /api/v1/dictionary/{itemId}` | Autenticado | Ficha completa do sinal com vídeos e 5 parâmetros |
| Revisão | `GET /api/v1/reviews/due` | Autenticado | Listar sinais vencidos para revisão espaçada |
| Revisão | `POST /api/v1/reviews/{itemId}/submit` | Autenticado | Registrar resultado da revisão e recalcular SM-2 |
| Progresso | `GET /api/v1/progress/summary` | Autenticado | Domínio por curso/unidade, sinais dominados e dias ativos |
| Conteúdo | `POST /api/v1/admin/vocabulary` | `instructor`/`admin` | Criar/editar sinal em `draft` com metadados Libras |
| Conteúdo | `PATCH /api/v1/admin/vocabulary/{id}/validation` | `instructor`/`admin` | Atualizar status (`draft`/`in_review`/`validated`) |
| Conteúdo | `POST /api/v1/admin/media` | `instructor`/`admin` | Registrar/enviar mídia com crédito e licença obrigatórios |

---

## 6. Critérios de Aceitação Globais por Entrega

1. Cada endpoint implementado está descrito em `backend/api/openapi.yaml` e validado por testes automatizados (casos felizes, validação de entrada e casos negativos de autorização).
2. Nenhuma resposta de `GET /api/v1/lessons/{lessonId}` vaza a alternativa correta ou entrega a glosa quando `show_gloss_hint = false`.
3. O fluxo completo `Cadastro -> Matrícula -> Lição -> Tentativas -> Conclusão -> Desbloqueio -> Revisão SRS -> Progresso` persiste integralmente no PostgreSQL e sobrevive a recarregamento de sessão.
4. Toda rota administrativa bloqueia estudantes com HTTP `403 Forbidden`.
5. Nenhum emoji ou campo de gamificação descartada aparece nas respostas da API ou nas telas atualizadas.
