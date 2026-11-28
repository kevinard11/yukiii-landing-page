CREATE TABLE IF NOT EXISTS public.pages (
    page_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES public."user" (user_id) ON DELETE CASCADE,
    title VARCHAR(200) NOT NULL,
    content JSONB NOT NULL DEFAULT '{"version": 1, "blocks": []}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT pages_title_not_blank CHECK (LENGTH(BTRIM(title)) > 0),
    CONSTRAINT pages_content_object CHECK (jsonb_typeof(content) = 'object')
);

CREATE INDEX IF NOT EXISTS pages_user_updated_idx
    ON public.pages (user_id, updated_at DESC, page_id DESC);

CREATE TABLE IF NOT EXISTS public.page_images (
    image_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    page_id BIGINT NOT NULL REFERENCES public.pages (page_id) ON DELETE CASCADE,
    object_key TEXT NOT NULL UNIQUE,
    original_filename TEXT NOT NULL,
    content_type TEXT NOT NULL,
    size_bytes BIGINT NOT NULL CHECK (size_bytes > 0),
    alt_text TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT page_images_filename_not_blank CHECK (LENGTH(BTRIM(original_filename)) > 0),
    CONSTRAINT page_images_content_type_not_blank CHECK (LENGTH(BTRIM(content_type)) > 0)
);

CREATE INDEX IF NOT EXISTS page_images_page_created_idx
    ON public.page_images (page_id, created_at, image_id);

DROP TRIGGER IF EXISTS set_pages_updated_at ON public.pages;
CREATE TRIGGER set_pages_updated_at
BEFORE UPDATE ON public.pages
FOR EACH ROW
EXECUTE FUNCTION public.set_updated_at();

DROP TRIGGER IF EXISTS set_page_images_updated_at ON public.page_images;
CREATE TRIGGER set_page_images_updated_at
BEFORE UPDATE ON public.page_images
FOR EACH ROW
EXECUTE FUNCTION public.set_updated_at();
