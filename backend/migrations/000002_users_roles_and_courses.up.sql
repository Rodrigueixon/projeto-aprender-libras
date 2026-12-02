-- 000002: Usuários, Perfis, Acessibilidade, Cursos Multi-Curso, Matrículas, Unidades e Lições

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    auth_subject_id TEXT UNIQUE NOT NULL,
    email CITEXT UNIQUE NOT NULL,
    role TEXT NOT NULL DEFAULT 'student' CHECK (role IN ('student', 'instructor', 'admin')),
    is_active BOOLEAN NOT NULL DEFAULT true,
    accepted_terms_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_profiles (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    display_name TEXT NOT NULL,
    daily_goal_lessons INT NOT NULL DEFAULT 1 CHECK (daily_goal_lessons BETWEEN 1 AND 20),
    timezone TEXT NOT NULL DEFAULT 'America/Sao_Paulo',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_accessibility_preferences (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    high_contrast BOOLEAN NOT NULL DEFAULT false,
    reduced_motion BOOLEAN NOT NULL DEFAULT false,
    show_gloss_captions BOOLEAN NOT NULL DEFAULT true,
    default_video_speed NUMERIC(3,2) NOT NULL DEFAULT 1.00 CHECK (default_video_speed IN (0.50, 0.75, 1.00)),
    haptic_feedback BOOLEAN NOT NULL DEFAULT true,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS courses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug TEXT UNIQUE NOT NULL,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    language_code TEXT NOT NULL,
    level TEXT NOT NULL,
    modality TEXT NOT NULL DEFAULT 'visual_spatial',
    prerequisites TEXT NOT NULL DEFAULT '',
    objectives TEXT NOT NULL DEFAULT '',
    competencies TEXT NOT NULL DEFAULT '',
    display_order INT NOT NULL DEFAULT 1,
    content_status TEXT NOT NULL DEFAULT 'rascunho' CHECK (content_status IN ('rascunho', 'em_revisao', 'validado', 'publicado')),
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS course_instructors (
    course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (course_id, user_id)
);

CREATE TABLE IF NOT EXISTS course_enrollments (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    enrolled_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_accessed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, course_id)
);

CREATE TABLE IF NOT EXISTS units (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    learning_objectives TEXT NOT NULL DEFAULT '',
    application_contexts TEXT NOT NULL DEFAULT '',
    display_order INT NOT NULL,
    min_mastery_percent INT NOT NULL DEFAULT 80 CHECK (min_mastery_percent BETWEEN 50 AND 100),
    content_status TEXT NOT NULL DEFAULT 'rascunho' CHECK (content_status IN ('rascunho', 'em_revisao', 'validado', 'publicado')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (course_id, display_order)
);

CREATE TABLE IF NOT EXISTS lessons (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    unit_id UUID NOT NULL REFERENCES units(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    introduction TEXT NOT NULL DEFAULT '',
    explanation TEXT NOT NULL DEFAULT '',
    lesson_type TEXT NOT NULL DEFAULT 'standard' CHECK (lesson_type IN ('standard', 'review', 'checkpoint')),
    display_order INT NOT NULL,
    estimated_minutes INT NOT NULL DEFAULT 5 CHECK (estimated_minutes BETWEEN 1 AND 60),
    min_mastery_percent INT NOT NULL DEFAULT 80 CHECK (min_mastery_percent BETWEEN 50 AND 100),
    content_status TEXT NOT NULL DEFAULT 'rascunho' CHECK (content_status IN ('rascunho', 'em_revisao', 'validado', 'publicado')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (unit_id, display_order)
);

CREATE INDEX IF NOT EXISTS idx_courses_status_order ON courses (content_status, display_order);
CREATE INDEX IF NOT EXISTS idx_courses_language_level ON courses (language_code, level);
CREATE INDEX IF NOT EXISTS idx_course_instructors_user ON course_instructors (user_id);
CREATE INDEX IF NOT EXISTS idx_course_enrollments_course ON course_enrollments (course_id);
CREATE INDEX IF NOT EXISTS idx_units_course_order ON units (course_id, display_order);
CREATE INDEX IF NOT EXISTS idx_lessons_unit_order ON lessons (unit_id, display_order);
