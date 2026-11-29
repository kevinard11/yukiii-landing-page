-- Katalog bahasa tersedia untuk semua user; bahasa bawaan dimiliki sistem.
CREATE TABLE IF NOT EXISTS public.snippet_languages (
    language_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    language_code VARCHAR(64) NOT NULL UNIQUE,
    language_name VARCHAR(64) NOT NULL,
    created_by_user_id BIGINT REFERENCES public."user" (user_id) ON DELETE SET NULL,
    is_system BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    CONSTRAINT snippet_languages_system_owner_check CHECK (NOT is_system OR created_by_user_id IS NULL)
);

CREATE UNIQUE INDEX IF NOT EXISTS snippet_languages_active_name_unique
    ON public.snippet_languages (lower(language_name))
    WHERE is_deleted = FALSE;

CREATE INDEX IF NOT EXISTS snippet_languages_active_name_idx
    ON public.snippet_languages (lower(language_name))
    WHERE is_deleted = FALSE;

DROP TRIGGER IF EXISTS set_snippet_languages_updated_at ON public.snippet_languages;
CREATE TRIGGER set_snippet_languages_updated_at
BEFORE UPDATE ON public.snippet_languages
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

-- Remove the former fixed language constraint; active catalog entries now validate new snippets.
ALTER TABLE public.snippets DROP CONSTRAINT IF EXISTS snippets_language_check;
ALTER TABLE public.snippets ALTER COLUMN language TYPE VARCHAR(64);

INSERT INTO public.snippet_languages (language_code, language_name, is_system)
VALUES
    ('go', 'Go', TRUE),
    ('java', 'Java', TRUE),
    ('docker', 'Docker', TRUE),
    ('terraform', 'Terraform', TRUE),
    ('javascript', 'JavaScript', TRUE)
ON CONFLICT (language_code) DO NOTHING;
