CREATE TABLE IF NOT EXISTS public.todos (
    todo_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES public."user" (user_id) ON DELETE CASCADE,
    parent_todo_id BIGINT,
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status VARCHAR(20) NOT NULL DEFAULT 'todo',
    priority VARCHAR(20) NOT NULL DEFAULT 'medium',
    position BIGINT NOT NULL DEFAULT 0,
    start_at TIMESTAMPTZ,
    due_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT todos_user_todo_unique UNIQUE (user_id, todo_id),
    CONSTRAINT todos_parent_same_user_fk
        FOREIGN KEY (user_id, parent_todo_id)
        REFERENCES public.todos (user_id, todo_id)
        ON DELETE CASCADE,
    CONSTRAINT todos_title_not_blank CHECK (LENGTH(BTRIM(title)) > 0),
    CONSTRAINT todos_status_valid
        CHECK (status IN ('todo', 'in_progress', 'blocked', 'done')),
    CONSTRAINT todos_priority_valid
        CHECK (priority IN ('low', 'medium', 'high', 'urgent')),
    CONSTRAINT todos_parent_not_self
        CHECK (parent_todo_id IS NULL OR parent_todo_id <> todo_id),
    CONSTRAINT todos_due_after_start
        CHECK (start_at IS NULL OR due_at IS NULL OR due_at >= start_at),
    CONSTRAINT todos_completed_at_consistent
        CHECK (status = 'done' OR completed_at IS NULL)
);

CREATE INDEX IF NOT EXISTS todos_user_board_position_idx
    ON public.todos (user_id, status, position, todo_id);

CREATE INDEX IF NOT EXISTS todos_user_parent_position_idx
    ON public.todos (user_id, parent_todo_id, position, todo_id)
    WHERE parent_todo_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS todos_user_due_at_idx
    ON public.todos (user_id, due_at)
    WHERE due_at IS NOT NULL;

DROP TRIGGER IF EXISTS set_todos_updated_at ON public.todos;
CREATE TRIGGER set_todos_updated_at
BEFORE UPDATE ON public.todos
FOR EACH ROW
EXECUTE FUNCTION public.set_updated_at();
