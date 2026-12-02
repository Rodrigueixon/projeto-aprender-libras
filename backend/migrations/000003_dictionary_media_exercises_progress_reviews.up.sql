-- 000003: Dicionário, Metadados de Libras, Mídia, Exercícios, Progresso, Domínio, Revisões e Histórico Editorial

CREATE TABLE IF NOT EXISTS dictionary_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    canonical_key TEXT NOT NULL,
    term_pt TEXT NOT NULL,
    category TEXT NOT NULL,
    usage_context TEXT NOT NULL DEFAULT '',
    regional_variations TEXT NOT NULL DEFAULT '',
    source_reference TEXT NOT NULL DEFAULT '',
    content_status TEXT NOT NULL DEFAULT 'rascunho' CHECK (content_status IN ('rascunho', 'em_revisao', 'validado', 'publicado')),
    validated_by TEXT,
    validated_at TIMESTAMPTZ,
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (course_id, canonical_key)
);

-- Extensão específica para os 5 parâmetros fonológicos da Libras (sem acoplar cursos não-Libras)
CREATE TABLE IF NOT EXISTS libras_sign_metadata (
    dictionary_entry_id UUID PRIMARY KEY REFERENCES dictionary_entries(id) ON DELETE CASCADE,
    gloss TEXT NOT NULL,
    hand_configuration TEXT NOT NULL DEFAULT '',
    point_of_articulation TEXT NOT NULL DEFAULT '',
    movement_type TEXT NOT NULL DEFAULT '',
    palm_orientation TEXT NOT NULL DEFAULT '',
    non_manual_expressions TEXT NOT NULL DEFAULT '',
    requires_full_torso_frame BOOLEAN NOT NULL DEFAULT true
);

CREATE TABLE IF NOT EXISTS media_assets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    course_id UUID REFERENCES courses(id) ON DELETE SET NULL,
    dictionary_entry_id UUID REFERENCES dictionary_entries(id) ON DELETE SET NULL,
    media_type TEXT NOT NULL CHECK (media_type IN ('video', 'image')),
    angle TEXT NOT NULL DEFAULT 'front' CHECK (angle IN ('front', 'side', 'three_quarters', 'none')),
    storage_key TEXT UNIQUE NOT NULL,
    public_url TEXT NOT NULL,
    mime_type TEXT NOT NULL,
    size_bytes BIGINT NOT NULL CHECK (size_bytes > 0),
    duration_ms INT,
    signaler_credit TEXT NOT NULL DEFAULT '',
    license_type TEXT NOT NULL,
    consent_reference TEXT NOT NULL DEFAULT '',
    is_loopable BOOLEAN NOT NULL DEFAULT true,
    uploaded_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS exercises (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    lesson_id UUID NOT NULL REFERENCES lessons(id) ON DELETE CASCADE,
    dictionary_entry_id UUID REFERENCES dictionary_entries(id) ON DELETE SET NULL,
    media_asset_id UUID REFERENCES media_assets(id) ON DELETE SET NULL,
    exercise_type TEXT NOT NULL CHECK (
        exercise_type IN (
            'sign_recognition',
            'sign_meaning_match',
            'parameter_identification',
            'communicative_situation',
            'non_manual_expression',
            'sign_in_context',
            'structure_ordering'
        )
    ),
    prompt TEXT NOT NULL,
    show_gloss_hint BOOLEAN NOT NULL DEFAULT false,
    display_order INT NOT NULL,
    config_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (lesson_id, display_order)
);

CREATE TABLE IF NOT EXISTS exercise_options (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    exercise_id UUID NOT NULL REFERENCES exercises(id) ON DELETE CASCADE,
    option_text TEXT,
    media_asset_id UUID REFERENCES media_assets(id) ON DELETE SET NULL,
    is_correct BOOLEAN NOT NULL DEFAULT false,
    feedback_explanation TEXT NOT NULL,
    display_order INT NOT NULL,
    UNIQUE (exercise_id, display_order)
);

CREATE TABLE IF NOT EXISTS user_lesson_progress (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    lesson_id UUID NOT NULL REFERENCES lessons(id) ON DELETE CASCADE,
    status TEXT NOT NULL DEFAULT 'locked' CHECK (status IN ('locked', 'available', 'in_progress', 'completed')),
    best_score_percent INT NOT NULL DEFAULT 0 CHECK (best_score_percent BETWEEN 0 AND 100),
    attempts_count INT NOT NULL DEFAULT 0,
    completed_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, lesson_id)
);

CREATE TABLE IF NOT EXISTS user_exercise_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    lesson_id UUID NOT NULL REFERENCES lessons(id) ON DELETE CASCADE,
    exercise_id UUID NOT NULL REFERENCES exercises(id) ON DELETE CASCADE,
    selected_option_id UUID REFERENCES exercise_options(id) ON DELETE SET NULL,
    submitted_tokens JSONB,
    is_correct BOOLEAN NOT NULL,
    response_time_ms INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_competency_mastery (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    unit_id UUID NOT NULL REFERENCES units(id) ON DELETE CASCADE,
    mastery_percent INT NOT NULL DEFAULT 0 CHECK (mastery_percent BETWEEN 0 AND 100),
    mastered_items_count INT NOT NULL DEFAULT 0,
    total_items_count INT NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'not_started' CHECK (status IN ('not_started', 'in_progress', 'mastered')),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, unit_id)
);

CREATE TABLE IF NOT EXISTS user_review_items (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    dictionary_entry_id UUID NOT NULL REFERENCES dictionary_entries(id) ON DELETE CASCADE,
    ease_factor NUMERIC(4,2) NOT NULL DEFAULT 2.50 CHECK (ease_factor BETWEEN 1.30 AND 2.80),
    interval_days INT NOT NULL DEFAULT 1 CHECK (interval_days >= 1),
    repetitions INT NOT NULL DEFAULT 0,
    mastery_level TEXT NOT NULL DEFAULT 'learning' CHECK (mastery_level IN ('new', 'learning', 'reviewing', 'mastered')),
    next_review_at TIMESTAMPTZ NOT NULL,
    last_reviewed_at TIMESTAMPTZ,
    PRIMARY KEY (user_id, dictionary_entry_id)
);

CREATE TABLE IF NOT EXISTS user_study_days (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    study_date DATE NOT NULL,
    lessons_completed INT NOT NULL DEFAULT 0,
    reviews_completed INT NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, study_date)
);

CREATE TABLE IF NOT EXISTS content_publication_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_type TEXT NOT NULL CHECK (entity_type IN ('course', 'unit', 'lesson', 'dictionary_entry')),
    entity_id UUID NOT NULL,
    from_status TEXT NOT NULL,
    to_status TEXT NOT NULL,
    actor_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_dictionary_course_status ON dictionary_entries (course_id, content_status, category);
CREATE INDEX IF NOT EXISTS idx_dictionary_term_search ON dictionary_entries USING GIN (to_tsvector('portuguese', term_pt || ' ' || canonical_key));
CREATE INDEX IF NOT EXISTS idx_libras_params ON libras_sign_metadata (hand_configuration, point_of_articulation);
CREATE INDEX IF NOT EXISTS idx_media_dictionary ON media_assets (dictionary_entry_id);
CREATE INDEX IF NOT EXISTS idx_exercises_lesson_order ON exercises (lesson_id, display_order);
CREATE INDEX IF NOT EXISTS idx_options_exercise_order ON exercise_options (exercise_id, display_order);
CREATE INDEX IF NOT EXISTS idx_progress_user_status ON user_lesson_progress (user_id, status);
CREATE INDEX IF NOT EXISTS idx_attempts_user_created ON user_exercise_attempts (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_attempts_user_lesson ON user_exercise_attempts (user_id, lesson_id);
CREATE INDEX IF NOT EXISTS idx_competency_user_course ON user_competency_mastery (user_id, course_id);
CREATE INDEX IF NOT EXISTS idx_reviews_user_due ON user_review_items (user_id, next_review_at);
CREATE INDEX IF NOT EXISTS idx_pub_history_entity ON content_publication_history (entity_type, entity_id, created_at DESC);
