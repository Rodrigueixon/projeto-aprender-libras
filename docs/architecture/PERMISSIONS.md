# Matriz de Permissões, Papéis e Segurança — Sinaliza

- **Versão:** 1.0
- **Data:** 2026-12-01
- **Responsáveis:** `sinaliza-security-privacy-engineer`, `sinaliza-backend-data-engineer`, `sinaliza-software-architect`

---

## 1. Modelo de Identidade e Autorização

1. **Identidade:** autenticada via Supabase Auth (JWT assinado). O backend Go valida criptograficamente assinatura (JWKS RS256/ES256 ou HS256), `exp`, `iss`, `aud` e `sub` em `internal/auth/verifier.go`.
2. **Proibição de Confiança no Cliente:** o backend **nunca** confia em `user_id` ou `role` enviados pelo frontend em body, query string ou claims editáveis. Toda operação usa exclusivamente `auth.FromContext(r.Context())`, resolvido a partir de `users` no PostgreSQL.
3. **Conta Inativa:** usuários com `users.is_active = false` recebem `403 Forbidden` em qualquer endpoint autenticado.

---

## 2. Papéis da Plataforma (`users.role`)

| Papel | Escopo de Acesso | Restrições Explícitas |
|---|---|---|
| **`student`** (padrão) | Catálogo publicado, matrícula própria, trilha, lições desbloqueadas, tentativas, conclusão, dicionário publicado, revisões SRS próprias, progresso próprio e perfil/acessibilidade próprios. | Bloqueado em `/api/v1/content/*` (`403`) e `/api/v1/admin/*` (`403`); não acessa lições `locked` (`403`); não visualiza conteúdos fora de `publicado`; nunca lê ou altera dados de outro estudante. |
| **`instructor`** | Todos os recursos de `student` + autoria em `/api/v1/content/*` **somente nos cursos em que está vinculado** em `course_instructors` (ou criados por ele), submissão para revisão (`rascunho -> em_revisao`) e publicação de itens já validados (`validado -> publicado`). | Não pode editar cursos de terceiros sem vínculo (`403`); não pode auto-aprovar validação linguística (`POST .../validate` restrito a `admin`); não acessa `/api/v1/admin/*` (`403`). |
| **`admin`** | Acesso integral a `/api/v1/content/*` (todos os cursos), validação editorial (`em_revisao -> validado` ou devolução `rascunho`), vínculo de instrutores a cursos e gestão de usuários/papéis em `/api/v1/admin/*`. | Impedido de remover o próprio papel ou desativar a conta se for o último administrador ativo (`409 Conflict`). |

---

## 3. Matriz de Permissões por Grupo de Endpoints

| Grupo / Endpoint | Público | `student` | `instructor` | `admin` |
|---|---|---|---|---|
| `GET /healthz`, `/readyz`, `/api/v1/version` | Permitido | Permitido | Permitido | Permitido |
| `GET /api/v1/courses`, `/courses/{id}`, `/courses/{id}/units` | Apenas `publicado` | Apenas `publicado` + progresso próprio | Permitido | Permitido |
| `GET /PATCH /api/v1/me*` | `401` | Próprio usuário | Próprio usuário | Próprio usuário |
| `POST /api/v1/courses/{id}/enroll` | `401` | Próprio usuário | Próprio usuário | Próprio usuário |
| `GET /api/v1/lessons/{id}` e `/exercises` | `401` | Apenas se desbloqueada e `publicado` | Permitido | Permitido |
| `POST /api/v1/lessons/{id}/exercises/{exId}/attempts` | `401` | Próprio usuário | Próprio usuário | Próprio usuário |
| `POST /api/v1/lessons/{id}/complete` | `401` | Próprio usuário | Próprio usuário | Próprio usuário |
| `GET /api/v1/dictionary*` | `401` | Apenas `publicado` | Apenas `publicado` | Apenas `publicado` |
| `GET /api/v1/progress*` e `/reviews/*` | `401` | Próprio usuário | Próprio usuário | Próprio usuário |
| `POST /PUT /api/v1/content/*` (autoria) | `401` | `403` | Apenas cursos autorizados | Todos os cursos |
| `POST /api/v1/content/{type}/{id}/submit-review` | `401` | `403` | Permitido (`rascunho -> em_revisao`) | Permitido |
| `POST /api/v1/content/{type}/{id}/validate` | `401` | `403` | `403` | Permitido (`em_revisao -> validado/rascunho`) |
| `POST /api/v1/content/{type}/{id}/publish` | `401` | `403` | Apenas se `validado` | Apenas se `validado` |
| `POST /api/v1/content/courses/{id}/instructors` | `401` | `403` | `403` | Permitido |
| `GET /PATCH /api/v1/admin/users*` | `401` | `403` | `403` | Permitido |
