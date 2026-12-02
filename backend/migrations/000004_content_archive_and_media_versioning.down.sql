ALTER TABLE media_assets
    DROP COLUMN IF EXISTS replaces_media_id,
    DROP COLUMN IF EXISTS version;
