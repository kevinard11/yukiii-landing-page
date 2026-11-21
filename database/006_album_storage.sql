CREATE TABLE IF NOT EXISTS public.albums (
    album_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES public."user" (user_id) ON DELETE CASCADE,
    title VARCHAR(160) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT albums_title_not_blank CHECK (LENGTH(BTRIM(title)) > 0)
);

CREATE INDEX IF NOT EXISTS albums_user_created_idx
    ON public.albums (user_id, created_at DESC, album_id DESC);

CREATE TABLE IF NOT EXISTS public.photos (
    photo_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    album_id BIGINT NOT NULL REFERENCES public.albums (album_id) ON DELETE CASCADE,
    object_key TEXT NOT NULL UNIQUE,
    original_filename TEXT NOT NULL,
    content_type TEXT NOT NULL,
    size_bytes BIGINT NOT NULL CHECK (size_bytes > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT photos_original_filename_not_blank CHECK (LENGTH(BTRIM(original_filename)) > 0),
    CONSTRAINT photos_content_type_not_blank CHECK (LENGTH(BTRIM(content_type)) > 0)
);

CREATE INDEX IF NOT EXISTS photos_album_created_idx
    ON public.photos (album_id, created_at DESC, photo_id DESC);

CREATE OR REPLACE FUNCTION public.set_updated_at()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS set_albums_updated_at ON public.albums;
CREATE TRIGGER set_albums_updated_at
BEFORE UPDATE ON public.albums
FOR EACH ROW
EXECUTE FUNCTION public.set_updated_at();

DROP TRIGGER IF EXISTS set_photos_updated_at ON public.photos;
CREATE TRIGGER set_photos_updated_at
BEFORE UPDATE ON public.photos
FOR EACH ROW
EXECUTE FUNCTION public.set_updated_at();
