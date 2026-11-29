-- Favorite state belongs to each user and does not alter the shared Page record.
CREATE TABLE IF NOT EXISTS public.page_favorites (
    favorite_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES public."user" (user_id) ON DELETE CASCADE,
    page_id BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    CONSTRAINT page_favorites_owner_fk
        FOREIGN KEY (user_id, page_id)
        REFERENCES public.pages (user_id, page_id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX IF NOT EXISTS page_favorites_active_unique
    ON public.page_favorites (user_id, page_id)
    WHERE is_deleted = FALSE;

CREATE INDEX IF NOT EXISTS page_favorites_user_idx
    ON public.page_favorites (user_id, page_id)
    WHERE is_deleted = FALSE;

DROP TRIGGER IF EXISTS set_page_favorites_updated_at ON public.page_favorites;
CREATE TRIGGER set_page_favorites_updated_at
BEFORE UPDATE ON public.page_favorites
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();
