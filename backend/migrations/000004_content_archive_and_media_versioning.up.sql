-- 000004: Suporte ao estado 'arquivado' no ciclo editorial e versionamento de mídias

ALTER TABLE courses DROP CONSTRAINT IF EXISTS courses_content_status_check;
ALTER TABLE courses ADD CONSTRAINT courses_content_status_check
    CHECK (content_status IN ('rascunho', 'em_revisao', 'validado', 'publicado', 'arquivado'));

ALTER TABLE units DROP CONSTRAINT IF EXISTS units_content_status_check;
ALTER TABLE units ADD CONSTRAINT units_content_status_check
    CHECK (content_status IN ('rascunho', 'em_revisao', 'validado', 'publicado', 'arquivado'));

ALTER TABLE lessons DROP CONSTRAINT IF EXISTS lessons_content_status_check;
ALTER TABLE lessons ADD CONSTRAINT lessons_content_status_check
    CHECK (content_status IN ('rascunho', 'em_revisao', 'validado', 'publicado', 'arquivado'));

ALTER TABLE dictionary_entries DROP CONSTRAINT IF EXISTS dictionary_entries_content_status_check;
ALTER TABLE dictionary_entries ADD CONSTRAINT dictionary_entries_content_status_check
    CHECK (content_status IN ('rascunho', 'em_revisao', 'validado', 'publicado', 'arquivado'));

ALTER TABLE media_assets
    ADD COLUMN IF NOT EXISTS version INT NOT NULL DEFAULT 1 CHECK (version >= 1),
    ADD COLUMN IF NOT EXISTS replaces_media_id UUID REFERENCES media_assets(id) ON DELETE SET NULL;
