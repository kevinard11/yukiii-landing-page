-- Composite reference support ensures a task and linked page belong to the same user.
CREATE UNIQUE INDEX IF NOT EXISTS pages_user_page_unique
    ON public.pages (user_id, page_id);

CREATE TABLE IF NOT EXISTS public.todo_links (
    todo_link_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES public."user" (user_id) ON DELETE CASCADE,
    todo_id BIGINT NOT NULL,
    page_id BIGINT,
    url TEXT,
    title VARCHAR(200),
    position INTEGER NOT NULL DEFAULT 0 CHECK (position >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT todo_links_todo_owner_fk
        FOREIGN KEY (user_id, todo_id)
        REFERENCES public.todos (user_id, todo_id) ON DELETE CASCADE,
    CONSTRAINT todo_links_page_owner_fk
        FOREIGN KEY (user_id, page_id)
        REFERENCES public.pages (user_id, page_id) ON DELETE CASCADE,
    CONSTRAINT todo_links_exactly_one_target CHECK (
        (page_id IS NOT NULL AND url IS NULL)
        OR
        (page_id IS NULL AND url IS NOT NULL AND LENGTH(BTRIM(url)) > 0)
    ),
    CONSTRAINT todo_links_title_length CHECK (title IS NULL OR LENGTH(title) <= 200)
);

CREATE UNIQUE INDEX IF NOT EXISTS todo_links_page_unique
    ON public.todo_links (user_id, todo_id, page_id)
    WHERE page_id IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS todo_links_url_unique
    ON public.todo_links (user_id, todo_id, url)
    WHERE url IS NOT NULL;

CREATE INDEX IF NOT EXISTS todo_links_todo_position_idx
    ON public.todo_links (user_id, todo_id, position, todo_link_id);

CREATE INDEX IF NOT EXISTS todo_links_page_idx
    ON public.todo_links (user_id, page_id, todo_id)
    WHERE page_id IS NOT NULL;

DROP TRIGGER IF EXISTS set_todo_links_updated_at ON public.todo_links;
CREATE TRIGGER set_todo_links_updated_at
BEFORE UPDATE ON public.todo_links
FOR EACH ROW
EXECUTE FUNCTION public.set_updated_at();
