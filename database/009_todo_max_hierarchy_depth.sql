DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM public.todos child
        JOIN public.todos parent
          ON parent.user_id = child.user_id
         AND parent.todo_id = child.parent_todo_id
        WHERE parent.parent_todo_id IS NOT NULL
    ) THEN
        RAISE EXCEPTION 'Existing To-Do records exceed the supported depth of one subtask level; flatten those rows before applying this migration.';
    END IF;
END;
$$;

CREATE OR REPLACE FUNCTION public.enforce_todo_max_hierarchy_depth()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    parent_is_subtask BOOLEAN;
    task_has_subtasks BOOLEAN;
BEGIN
    IF NEW.parent_todo_id IS NULL THEN
        RETURN NEW;
    END IF;

    SELECT parent.parent_todo_id IS NOT NULL
      INTO parent_is_subtask
      FROM public.todos parent
     WHERE parent.user_id = NEW.user_id
       AND parent.todo_id = NEW.parent_todo_id
     FOR UPDATE;

    IF COALESCE(parent_is_subtask, FALSE) THEN
        RAISE EXCEPTION 'A subtask cannot have its own subtasks.'
            USING ERRCODE = 'check_violation';
    END IF;

    IF TG_OP = 'UPDATE'
       AND NEW.parent_todo_id IS DISTINCT FROM OLD.parent_todo_id THEN
        SELECT EXISTS (
            SELECT 1
              FROM public.todos child
             WHERE child.user_id = NEW.user_id
               AND child.parent_todo_id = NEW.todo_id
        ) INTO task_has_subtasks;

        IF task_has_subtasks THEN
            RAISE EXCEPTION 'A task with subtasks cannot be moved under another task.'
                USING ERRCODE = 'check_violation';
        END IF;
    END IF;

    RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS enforce_todo_max_hierarchy_depth ON public.todos;
CREATE TRIGGER enforce_todo_max_hierarchy_depth
BEFORE INSERT OR UPDATE OF parent_todo_id ON public.todos
FOR EACH ROW
EXECUTE FUNCTION public.enforce_todo_max_hierarchy_depth();
