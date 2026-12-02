# Contrato da REST API v1 — Sinaliza (OpenAPI 3.1)

- **Versão do Contrato:** `1.0.0`
- **Prefixo Base:** `/api/v1`
- **Formato:** JSON (`application/json`) e erros RFC 7807 (`application/problem+json`)
- **Especificação Formal (Fonte de Verdade):** `backend/api/openapi.yaml` (a ser criado na Sprint G1)
- **Responsáveis:** `sinaliza-software-architect`, `sinaliza-backend-data-engineer`, `sinaliza-frontend-engineer`, `sinaliza-security-privacy-engineer`

---

## 1. Convenções Gerais da API

1. **Versionamento:** todas as rotas vivem sob `/api/v1`. Alterações incompatíveis exigem nova versão major (`/api/v2`).
2. **Autenticação:** endpoints protegidos exigem `Authorization: Bearer <supabase_access_jwt>`. O backend Go valida a assinatura via JWKS e resolve o usuário/papel (`student`, `instructor`, `admin`) no PostgreSQL.
3. **Nomenclatura JSON:** `snake_case` em todos os payloads de requisição e resposta; datas em ISO 8601 UTC (`2026-12-01T15:30:00Z`); identificadores em UUID v4.
4. **Paginação:** parâmetros `?page=1&page_size=20` (máximo `100`), retornando:
   ```json
   {
     "items": [],
     "pagination": {
       "page": 1,
       "page_size": 20,
       "total": 0,
       "total_pages": 0
     }
   }
   ```
5. **Erros Padronizados (RFC 7807):**
   ```json
   {
     "type": "https://sinaliza.edu/errors/validation",
     "title": "Dados de entrada inválidos",
     "status": 400,
     "detail": "Verifique os campos informados.",
     "request_id": "01JEXAMPLE",
     "errors": [
       { "field": "daily_goal_lessons", "message": "deve estar entre 1 e 20" }
     ]
   }
   ```
   Códigos HTTP padronizados: `200`, `201`, `204`, `400`, `401`, `403`, `404`, `409`, `422`, `429`, `500`, `503`.
6. **Cabeçalhos:** toda resposta inclui `X-Request-ID`. Endpoints de mutação crítica aceitam `Idempotency-Key` opcional quando aplicável.
7. **Segurança Pedagógica:** `GET /api/v1/lessons/{lessonId}` **nunca** inclui `is_correct` nas alternativas e omite `gloss` quando `show_gloss_hint = false`.

---

## 2. Catálogo Completo de Endpoints (`/api/v1`)

### 2.1 Saúde do Serviço
| Método | Rota | Acesso | Descrição |
|---|---|---|---|
| `GET` | `/api/v1/health` | Público | Retorna status do processo Go e conectividade com PostgreSQL (`200` ou `503`). |

### 2.2 Conta, Perfil, Acessibilidade e Privacidade (LGPD)
| Método | Rota | Acesso | Descrição |
|---|---|---|---|
| `GET` | `/api/v1/me` | Autenticado | Retorna usuário, perfil e preferências de acessibilidade (provisiona automaticamente no primeiro acesso válido). |
| `PATCH` | `/api/v1/me/profile` | Autenticado | Atualiza `display_name`, `daily_goal_lessons` (1–20) e `timezone`. |
| `PATCH` | `/api/v1/me/preferences` | Autenticado | Atualiza `high_contrast`, `reduced_motion`, `show_gloss_captions`, `default_video_speed` (`0.50`, `0.75`, `1.00`), `haptic_feedback`. |
| `GET` | `/api/v1/me/export` | Autenticado | Exporta resumo dos dados pessoais e histórico de estudo do titular (LGPD). |
| `DELETE` | `/api/v1/me` | Autenticado | Exclui conta, dados em cascata no PostgreSQL e identidade no Supabase Auth (via backend Go). |

### 2.3 Cursos Multi-Curso e Trilha de Aprendizagem
| Método | Rota | Acesso | Descrição |
|---|---|---|---|
| `GET` | `/api/v1/courses` | Público / Auth | Lista cursos publicados (`language_code`, `level`, `modality`); se autenticado, inclui `is_enrolled` e percentual real de conclusão. |
| `POST` | `/api/v1/courses/{courseId}/enroll` | Autenticado | Matricula o estudante no curso (idempotente) e marca a primeira lição como `available`. |
| `GET` | `/api/v1/courses/{courseId}/path` | Autenticado | Retorna unidades, lições, objetivos, status real (`locked`, `available`, `in_progress`, `completed`), próxima lição recomendada e contagem de revisões pendentes. |

### 2.4 Player de Lições e Exercícios
| Método | Rota | Acesso | Descrição |
|---|---|---|---|
| `GET` | `/api/v1/lessons/{lessonId}` | Autenticado | Retorna metadados da lição e exercícios ordenados com URLs de vídeo/imagem e alternativas (sem `is_correct`). Bloqueia com `403` se a lição estiver `locked`. |
| `POST` | `/api/v1/lessons/{lessonId}/attempts` | Autenticado | Recebe `{ "exercise_id", "selected_option_id" | "ordered_tokens", "response_time_ms" }`, registra tentativa e retorna `{ "is_correct", "correct_option_id", "feedback_explanation", "sign_gloss" }`. |
| `POST` | `/api/v1/lessons/{lessonId}/complete` | Autenticado | Consolida conclusão da lição em transação atômica: calcula aproveitamento, atualiza `user_lesson_progress`, desbloqueia próxima lição se >= `min_mastery_percent`, registra `user_study_days` e agenda sinais em `user_review_items`. |

### 2.5 Dicionário Visual de Libras
| Método | Rota | Acesso | Descrição |
|---|---|---|---|
| `GET` | `/api/v1/dictionary` | Autenticado | Busca paginada de sinais validados. Filtros: `?course_id=&q=&category=&hand_configuration=&point_of_articulation=&page=&page_size=`. |
| `GET` | `/api/v1/dictionary/{itemId}` | Autenticado | Ficha completa do sinal: tradução, glosa, 5 parâmetros fonológicos, contexto, notas regionais, vídeos (múltiplos ângulos), crédito do sinalizador e status de validação. |

### 2.6 Sistema de Revisão Espaçada (SRS)
| Método | Rota | Acesso | Descrição |
|---|---|---|---|
| `GET` | `/api/v1/reviews/due` | Autenticado | Retorna fila priorizada de sinais com `next_review_at <= NOW()` (suporta `?course_id=&limit=20`). |
| `POST` | `/api/v1/reviews/{itemId}/submit` | Autenticado | Recebe `{ "is_correct": bool, "response_time_ms": int }`, recalcula SM-2 (`ease_factor`, `interval_days`, `repetitions`, `mastery_level`, `next_review_at`) e retorna o estado atualizado. |

### 2.7 Progresso e Domínio Real
| Método | Rota | Acesso | Descrição |
|---|---|---|---|
| `GET` | `/api/v1/progress/summary` | Autenticado | Retorna progresso por curso/unidade, contagem de sinais (`mastered`, `reviewing`, `learning`), taxa de acerto recente, revisões pendentes e dias ativos da semana (sem XP artificial ou vidas). |

### 2.8 Gestão Essencial de Conteúdo (RBAC: `instructor` / `admin`)
| Método | Rota | Acesso | Descrição |
|---|---|---|---|
| `POST` | `/api/v1/admin/courses` | `admin` | Cria curso (inicia como `is_published = false`). |
| `POST` | `/api/v1/admin/courses/{courseId}/units` | `instructor`, `admin` | Cria unidade curricular com objetivos de aprendizagem. |
| `POST` | `/api/v1/admin/units/{unitId}/lessons` | `instructor`, `admin` | Cria lição (`standard`, `review`, `checkpoint`). |
| `POST` | `/api/v1/admin/vocabulary` | `instructor`, `admin` | Cria ou atualiza item de vocabulário + `libras_sign_metadata` em status `draft`. |
| `PATCH` | `/api/v1/admin/vocabulary/{itemId}/validation` | `instructor`, `admin` | Transiciona `validation_status` (`draft` -> `in_review` -> `validated`) registrando `validated_by` e `validated_at`. |
| `POST` | `/api/v1/admin/media/upload-url` | `instructor`, `admin` | Valida MIME/tamanho/licença/crédito e gera URL pré-assinada S3 para upload direto. |
| `POST` | `/api/v1/admin/media/{assetId}/confirm` | `instructor`, `admin` | Confirma integridade do objeto enviado ao S3 e disponibiliza `media_asset_id`. |
| `POST` | `/api/v1/admin/lessons/{lessonId}/exercises` | `instructor`, `admin` | Cria exercício e suas alternativas com `feedback_explanation` obrigatório. |

---

## 3. Fluxo de Integração Contrato -> Frontend Next.js

1. `backend/api/openapi.yaml` é atualizado junto a cada alteração de endpoint no Go.
2. O frontend gera tipos TypeScript estritos em `src/types/api.generated.ts` (via `openapi-typescript`), garantindo verificação em tempo de compilação (`tsc --noEmit`).
3. O módulo `src/services/api/client.ts` encapsula chamadas `fetch` contra `NEXT_PUBLIC_API_BASE_URL`, anexa o Bearer JWT da sessão Supabase Auth, converte respostas RFC 7807 em `ApiError` tipado e trata renovação de sessão em `401`.
4. Nenhum componente React em `src/app/` ou `src/features/` chama `fetch` diretamente nem acessa tabelas do banco.
