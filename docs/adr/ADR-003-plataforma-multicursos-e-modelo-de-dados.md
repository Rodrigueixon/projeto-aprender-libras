# ADR-003 — Plataforma Multi-Curso e Modelo de Dados Relacional (PostgreSQL)

- **Status:** Aprovado
- **Data:** 2026-12-01
- **Responsáveis:** `sinaliza-software-architect`, `sinaliza-backend-data-engineer`, `sinaliza-libras-pedagogy`, `sinaliza-content-learning-designer`

---

## 1. Contexto

O Sinaliza nasce focado em **Libras**, mas sua arquitetura deve suportar **múltiplos cursos** (por exemplo: diferentes níveis de Libras, módulos temáticos como Libras na Saúde ou Educação, e futuramente outras línguas ou trilhas educacionais) sem criar abstrações excessivas nem diluir o rigor específico dos cinco parâmetros fonológicos da Libras.

## 2. Decisão

Projetar um schema relacional enxuto em **PostgreSQL 16** com núcleo multi-curso limpo e extensão dedicada aos metadados linguísticos de Libras, sem nenhuma tabela de gamificação descartada (sem `lives`, `coins`, `streak_freeze_count`, `shop`, `leagues` ou `achievements` cosméticos).

### 2.1 Entidades do Schema v1

1. **Identidade e Acessibilidade:**
   - `users` (`id UUID PK`, `email CITEXT UNIQUE`, `password_hash TEXT`, `role TEXT CHECK (student|instructor|admin)`, `is_active BOOLEAN`, `accepted_terms_at TIMESTAMPTZ`, `created_at`, `updated_at`)
   - `user_profiles` (`user_id UUID PK FK`, `display_name TEXT`, `daily_goal_lessons INT DEFAULT 1`, `timezone TEXT DEFAULT 'America/Sao_Paulo'`, `updated_at`)
   - `user_accessibility_preferences` (`user_id UUID PK FK`, `high_contrast BOOLEAN DEFAULT false`, `reduced_motion BOOLEAN DEFAULT false`, `show_gloss_captions BOOLEAN DEFAULT true`, `default_video_speed NUMERIC(3,2) DEFAULT 1.00`, `haptic_feedback BOOLEAN DEFAULT true`, `updated_at`)
   - `refresh_tokens` (`id UUID PK`, `user_id UUID FK`, `token_hash TEXT UNIQUE`, `expires_at TIMESTAMPTZ`, `revoked_at TIMESTAMPTZ`, `created_at`)

2. **Catálogo Multi-Curso e Estrutura Curricular:**
   - `courses` (`id UUID PK`, `slug TEXT UNIQUE`, `title TEXT`, `description TEXT`, `language_code TEXT` ex: `'libras'`, `level TEXT` ex: `'A1'`, `modality TEXT` ex: `'visual_spatial'`, `display_order INT`, `is_published BOOLEAN DEFAULT false`, `created_at`, `updated_at`)
   - `units` (`id UUID PK`, `course_id UUID FK`, `title TEXT`, `description TEXT`, `learning_objectives TEXT`, `display_order INT`, `min_mastery_percent INT DEFAULT 80`, `is_published BOOLEAN DEFAULT false`)
   - `lessons` (`id UUID PK`, `unit_id UUID FK`, `title TEXT`, `description TEXT`, `lesson_type TEXT CHECK (standard|review|checkpoint)`, `display_order INT`, `estimated_minutes INT DEFAULT 5`, `is_published BOOLEAN DEFAULT false`)

3. **Vocabulário, Metadados de Libras e Governança de Mídia:**
   - `vocabulary_items` (`id UUID PK`, `course_id UUID FK`, `canonical_key TEXT` ex: `'BOM-DIA'`, `term_pt TEXT`, `category TEXT`, `usage_context TEXT`, `regional_notes TEXT`, `validation_status TEXT CHECK (draft|in_review|validated)`, `validated_by TEXT`, `validated_at TIMESTAMPTZ`, `source_reference TEXT`, `created_at`, `updated_at`, `UNIQUE(course_id, canonical_key)`)
   - `libras_sign_metadata` (`vocabulary_item_id UUID PK FK`, `gloss TEXT NOT NULL`, `hand_configuration TEXT` [CM], `point_of_articulation TEXT` [PA], `movement_type TEXT` [M], `palm_orientation TEXT` [O], `non_manual_expressions TEXT` [ENM], `requires_full_torso_frame BOOLEAN DEFAULT true`)
   - `media_assets` (`id UUID PK`, `vocabulary_item_id UUID FK NULL`, `media_type TEXT CHECK (video|image)`, `angle TEXT CHECK (front|side|three_quarters|none)`, `storage_key TEXT NOT NULL`, `mime_type TEXT NOT NULL`, `duration_ms INT`, `signaler_credit TEXT`, `license_type TEXT NOT NULL`, `consent_reference TEXT`, `is_loopable BOOLEAN DEFAULT true`, `created_at`)

4. **Exercícios:**
   - `exercises` (`id UUID PK`, `lesson_id UUID FK`, `vocabulary_item_id UUID FK NULL`, `media_asset_id UUID FK NULL`, `exercise_type TEXT CHECK (sign_to_text|sign_to_image|text_to_sign|parameter_id|word_order|context_comprehension)`, `prompt TEXT NOT NULL`, `show_gloss_hint BOOLEAN DEFAULT false`, `display_order INT NOT NULL`, `config_json JSONB DEFAULT '{}'`)
   - `exercise_options` (`id UUID PK`, `exercise_id UUID FK`, `option_text TEXT`, `media_asset_id UUID FK NULL`, `is_correct BOOLEAN NOT NULL DEFAULT false`, `feedback_explanation TEXT NOT NULL`, `display_order INT NOT NULL`)

5. **Progresso Real, Tentativas e Revisão Espaçada (SRS):**
   - `user_course_enrollments` (`user_id UUID FK`, `course_id UUID FK`, `enrolled_at TIMESTAMPTZ`, `last_accessed_at TIMESTAMPTZ`, `PRIMARY KEY (user_id, course_id)`)
   - `user_lesson_progress` (`user_id UUID FK`, `lesson_id UUID FK`, `status TEXT CHECK (locked|available|in_progress|completed)`, `best_score_percent INT DEFAULT 0`, `attempts_count INT DEFAULT 0`, `completed_at TIMESTAMPTZ`, `updated_at TIMESTAMPTZ`, `PRIMARY KEY (user_id, lesson_id)`)
   - `user_exercise_attempts` (`id UUID PK`, `user_id UUID FK`, `exercise_id UUID FK`, `lesson_id UUID FK`, `is_correct BOOLEAN NOT NULL`, `response_time_ms INT`, `created_at TIMESTAMPTZ DEFAULT NOW()`)
   - `user_review_items` (`user_id UUID FK`, `vocabulary_item_id UUID FK`, `ease_factor NUMERIC(4,2) DEFAULT 2.50`, `interval_days INT DEFAULT 1`, `repetitions INT DEFAULT 0`, `mastery_level TEXT CHECK (new|learning|reviewing|mastered)`, `next_review_at TIMESTAMPTZ NOT NULL`, `last_reviewed_at TIMESTAMPTZ`, `PRIMARY KEY (user_id, vocabulary_item_id)`)
   - `user_study_days` (`user_id UUID FK`, `study_date DATE`, `lessons_completed INT DEFAULT 0`, `reviews_completed INT DEFAULT 0`, `PRIMARY KEY (user_id, study_date)`)

### 2.2 Regras Estruturais de Integridade
- Conteúdos públicos para estudantes só retornam registros com `is_published = true` e, para vocabulário/sinais, `validation_status = 'validated'` (em produção). Em ambiente de desenvolvimento/homologação interna, flag de configuração permite visualizar itens `draft`/`in_review` com aviso explícito.
- Índices obrigatórios em todas as chaves estrangeiras e índices compostos em `user_review_items(user_id, next_review_at)` e `user_lesson_progress(user_id, status)`.
- Armazenamento de vídeos abstraído atrás da interface `media.Storage` em Go, usando S3-compatível (MinIO local / R2 ou S3 em produção) com URLs públicas cacheadas por CDN ou assinadas conforme configuração.

## 3. Consequências

- Suporta múltiplos cursos nativamente sem sacrificar os 5 parâmetros fonológicos da Libras.
- Garante rastreabilidade jurídica e pedagógica de cada sinal e vídeo (`validation_status`, `validated_by`, `signaler_credit`, `license_type`, `consent_reference`).
- Elimina 100% das tabelas e colunas de gamificação descartada.
