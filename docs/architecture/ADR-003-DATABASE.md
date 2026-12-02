# ADR-003 — Banco de Dados PostgreSQL, Modelagem Multi-Curso e Proteção de Dados

- **Status:** Aprovado
- **Data:** 2026-12-01
- **Responsáveis:** `sinaliza-backend-data-engineer`, `sinaliza-software-architect`, `sinaliza-security-privacy-engineer`

---

## 1. Contexto

Atualmente não existe nenhuma migration SQL no repositório e `src/types/database.types.ts` descreve um modelo incompleto e contaminado por mecânicas descartadas (`lives`, `coins`, `streak_freeze_count`). Com o backend Go como única camada de negócio e suporte a múltiplos cursos começando por Libras, o banco de dados precisa ser reprojetado de forma limpa, normalizada e segura.

## 2. Decisão

Adotar **PostgreSQL 16** dedicado exclusivamente ao backend Go (nenhum acesso direto pelo frontend), gerenciado por migrations SQL versionadas em `backend/migrations/`.

### 2.1 Estratégia de Conexão e Transações
- **Driver:** `github.com/jackc/pgx/v5/pgxpool` com prepared statements parametrizados (imune a SQL Injection).
- **Configuração de Pool:** limites explícitos via variáveis de ambiente (`DB_MAX_CONNS`, `DB_MIN_CONNS`, `DB_MAX_CONN_LIFETIME`, `DB_MAX_CONN_IDLE_TIME`) e `sslmode=require` obrigatório em produção.
- **Transações Atômicas:** helper `database.WithTx(ctx, fn)` obrigatório para operações compostas:
  - Provisionamento inicial de usuário (`users` + `user_profiles` + `user_accessibility_preferences`).
  - Conclusão de lição (`user_lesson_progress` + desbloqueio da próxima lição + `user_study_days` + inserção/atualização em `user_review_items`).
  - Exclusão de conta LGPD (`DELETE /api/v1/me`).

### 2.2 Migrations Versionadas
- Diretório: `backend/migrations/` com pares ordenados `000001_<nome>.up.sql` e `000001_<nome>.down.sql` executados via `golang-migrate`.
- Toda alteração de schema exige migration versionada e testada (`up` e `down`) antes de merge.
- Seeds de desenvolvimento vivem separadamente em `backend/seeds/` e nunca rodam automaticamente em produção.

### 2.3 Modelo Relacional Multi-Curso (Sem Gamificação Descartada)

1. **Identidade e Acessibilidade:**
   - `users`: `id UUID PK`, `auth_subject_id TEXT UNIQUE NOT NULL` (vínculo com `sub` do provedor de identidade), `email CITEXT UNIQUE NOT NULL`, `role TEXT NOT NULL DEFAULT 'student' CHECK (role IN ('student','instructor','admin'))`, `is_active BOOLEAN NOT NULL DEFAULT true`, `accepted_terms_at TIMESTAMPTZ`, `created_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`.
   - `user_profiles`: `user_id UUID PK FK -> users(id) ON DELETE CASCADE`, `display_name TEXT NOT NULL`, `daily_goal_lessons INT NOT NULL DEFAULT 1 CHECK (daily_goal_lessons BETWEEN 1 AND 20)`, `timezone TEXT NOT NULL DEFAULT 'America/Sao_Paulo'`, `updated_at TIMESTAMPTZ`.
   - `user_accessibility_preferences`: `user_id UUID PK FK -> users(id) ON DELETE CASCADE`, `high_contrast BOOLEAN NOT NULL DEFAULT false`, `reduced_motion BOOLEAN NOT NULL DEFAULT false`, `show_gloss_captions BOOLEAN NOT NULL DEFAULT true`, `default_video_speed NUMERIC(3,2) NOT NULL DEFAULT 1.00 CHECK (default_video_speed IN (0.50, 0.75, 1.00))`, `haptic_feedback BOOLEAN NOT NULL DEFAULT true`, `updated_at TIMESTAMPTZ`.

2. **Estrutura Multi-Curso:**
   - `courses`: `id UUID PK`, `slug TEXT UNIQUE NOT NULL`, `title TEXT NOT NULL`, `description TEXT NOT NULL`, `language_code TEXT NOT NULL` (ex.: `'libras'`), `level TEXT NOT NULL` (ex.: `'A1'`), `modality TEXT NOT NULL` (ex.: `'visual_spatial'`), `display_order INT NOT NULL`, `is_published BOOLEAN NOT NULL DEFAULT false`, `created_at`, `updated_at`.
   - `units`: `id UUID PK`, `course_id UUID NOT NULL FK -> courses(id) ON DELETE CASCADE`, `title TEXT NOT NULL`, `description TEXT NOT NULL`, `learning_objectives TEXT`, `display_order INT NOT NULL`, `min_mastery_percent INT NOT NULL DEFAULT 80 CHECK (min_mastery_percent BETWEEN 50 AND 100)`, `is_published BOOLEAN NOT NULL DEFAULT false`, `UNIQUE(course_id, display_order)`.
   - `lessons`: `id UUID PK`, `unit_id UUID NOT NULL FK -> units(id) ON DELETE CASCADE`, `title TEXT NOT NULL`, `description TEXT NOT NULL`, `lesson_type TEXT NOT NULL CHECK (lesson_type IN ('standard','review','checkpoint'))`, `display_order INT NOT NULL`, `estimated_minutes INT NOT NULL DEFAULT 5`, `is_published BOOLEAN NOT NULL DEFAULT false`, `UNIQUE(unit_id, display_order)`.

3. **Vocabulário, Parâmetros de Libras e Mídia:**
   - `vocabulary_items`: `id UUID PK`, `course_id UUID NOT NULL FK -> courses(id) ON DELETE CASCADE`, `canonical_key TEXT NOT NULL`, `term_pt TEXT NOT NULL`, `category TEXT NOT NULL`, `usage_context TEXT`, `regional_notes TEXT`, `validation_status TEXT NOT NULL DEFAULT 'draft' CHECK (validation_status IN ('draft','in_review','validated'))`, `validated_by TEXT`, `validated_at TIMESTAMPTZ`, `source_reference TEXT`, `created_at`, `updated_at`, `UNIQUE(course_id, canonical_key)`.
   - `libras_sign_metadata`: `vocabulary_item_id UUID PK FK -> vocabulary_items(id) ON DELETE CASCADE`, `gloss TEXT NOT NULL`, `hand_configuration TEXT`, `point_of_articulation TEXT`, `movement_type TEXT`, `palm_orientation TEXT`, `non_manual_expressions TEXT`, `requires_full_torso_frame BOOLEAN NOT NULL DEFAULT true`.
   - `media_assets`: `id UUID PK`, `vocabulary_item_id UUID FK -> vocabulary_items(id) ON DELETE SET NULL`, `media_type TEXT NOT NULL CHECK (media_type IN ('video','image'))`, `angle TEXT NOT NULL DEFAULT 'front' CHECK (angle IN ('front','side','three_quarters','none'))`, `storage_key TEXT UNIQUE NOT NULL`, `mime_type TEXT NOT NULL`, `size_bytes BIGINT NOT NULL CHECK (size_bytes > 0)`, `duration_ms INT`, `signaler_credit TEXT`, `license_type TEXT NOT NULL`, `consent_reference TEXT`, `is_loopable BOOLEAN NOT NULL DEFAULT true`, `created_at`.

4. **Exercícios:**
   - `exercises`: `id UUID PK`, `lesson_id UUID NOT NULL FK -> lessons(id) ON DELETE CASCADE`, `vocabulary_item_id UUID FK -> vocabulary_items(id) ON DELETE SET NULL`, `media_asset_id UUID FK -> media_assets(id) ON DELETE SET NULL`, `exercise_type TEXT NOT NULL CHECK (exercise_type IN ('sign_to_text','sign_to_image','text_to_sign','parameter_id','word_order','context_comprehension'))`, `prompt TEXT NOT NULL`, `show_gloss_hint BOOLEAN NOT NULL DEFAULT false`, `display_order INT NOT NULL`, `config_json JSONB NOT NULL DEFAULT '{}'::jsonb`, `UNIQUE(lesson_id, display_order)`.
   - `exercise_options`: `id UUID PK`, `exercise_id UUID NOT NULL FK -> exercises(id) ON DELETE CASCADE`, `option_text TEXT`, `media_asset_id UUID FK -> media_assets(id) ON DELETE SET NULL`, `is_correct BOOLEAN NOT NULL DEFAULT false`, `feedback_explanation TEXT NOT NULL`, `display_order INT NOT NULL`, `UNIQUE(exercise_id, display_order)`.

5. **Progresso, Histórico e Revisão Espaçada (SRS):**
   - `user_course_enrollments`: `user_id UUID FK -> users(id) ON DELETE CASCADE`, `course_id UUID FK -> courses(id) ON DELETE CASCADE`, `enrolled_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`, `last_accessed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`, `PRIMARY KEY (user_id, course_id)`.
   - `user_lesson_progress`: `user_id UUID FK -> users(id) ON DELETE CASCADE`, `lesson_id UUID FK -> lessons(id) ON DELETE CASCADE`, `status TEXT NOT NULL CHECK (status IN ('locked','available','in_progress','completed'))`, `best_score_percent INT NOT NULL DEFAULT 0 CHECK (best_score_percent BETWEEN 0 AND 100)`, `attempts_count INT NOT NULL DEFAULT 0`, `completed_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`, `PRIMARY KEY (user_id, lesson_id)`.
   - `user_exercise_attempts`: `id UUID PK`, `user_id UUID NOT NULL FK -> users(id) ON DELETE CASCADE`, `exercise_id UUID NOT NULL FK -> exercises(id) ON DELETE CASCADE`, `lesson_id UUID NOT NULL FK -> lessons(id) ON DELETE CASCADE`, `is_correct BOOLEAN NOT NULL`, `response_time_ms INT`, `created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`.
   - `user_review_items`: `user_id UUID FK -> users(id) ON DELETE CASCADE`, `vocabulary_item_id UUID FK -> vocabulary_items(id) ON DELETE CASCADE`, `ease_factor NUMERIC(4,2) NOT NULL DEFAULT 2.50 CHECK (ease_factor BETWEEN 1.30 AND 2.80)`, `interval_days INT NOT NULL DEFAULT 1 CHECK (interval_days >= 1)`, `repetitions INT NOT NULL DEFAULT 0`, `mastery_level TEXT NOT NULL DEFAULT 'learning' CHECK (mastery_level IN ('new','learning','reviewing','mastered'))`, `next_review_at TIMESTAMPTZ NOT NULL`, `last_reviewed_at TIMESTAMPTZ`, `PRIMARY KEY (user_id, vocabulary_item_id)`.
   - `user_study_days`: `user_id UUID FK -> users(id) ON DELETE CASCADE`, `study_date DATE NOT NULL`, `lessons_completed INT NOT NULL DEFAULT 0`, `reviews_completed INT NOT NULL DEFAULT 0`, `PRIMARY KEY (user_id, study_date)`.

### 2.4 Índices Essenciais
- `idx_units_course_order` em `units(course_id, display_order)`
- `idx_lessons_unit_order` em `lessons(unit_id, display_order)`
- `idx_vocabulary_course_validation` em `vocabulary_items(course_id, validation_status, category)`
- `idx_vocabulary_search_pt` (GIN/trigram ou `to_tsvector('portuguese', term_pt)`) para busca rápida no dicionário
- `idx_user_review_due` em `user_review_items(user_id, next_review_at)`
- `idx_user_attempts_user_created` em `user_exercise_attempts(user_id, created_at DESC)`

### 2.5 Proteção dos Dados dos Estudantes
- Banco isolado em rede privada, acessível apenas pelo serviço Go com usuário de banco de privilégio mínimo (sem superuser em runtime).
- Dados pessoais minimizados (`email`, `display_name`), criptografados em trânsito (TLS) e em repouso (disco/backups gerenciados).
- Exclusão em cascata (`ON DELETE CASCADE`) garantindo remoção completa de dados de aprendizagem ao atender solicitação LGPD de exclusão de conta.

## 3. Alternativas Avaliadas
- **Usar Supabase PostgreSQL com acesso direto do frontend via RLS (rejeitada):** violaria a decisão arquitetural de manter o Go como única camada de negócio e acoplaria regras de SRS e validação de exercícios ao cliente ou a triggers SQL difíceis de testar.
- **Usar banco NoSQL (rejeitada):** o domínio curricular (`course -> unit -> lesson -> exercise -> options`) e o progresso transacional são inerentemente relacionais.

## 4. Consequências
- Integridade referencial forte, migrações auditáveis, suporte nativo a múltiplos cursos e proteção rigorosa dos dados dos estudantes.
- Exige disciplina no versionamento de migrations e backups automatizados (detalhados na `ADR-005-DEPLOYMENT.md`).
