-- Example data for the admin account: one standalone task and one task with
-- a single subtask. The title checks make this migration safe to retry.

INSERT INTO public.todos (
    user_id,
    parent_todo_id,
    title,
    description,
    status,
    priority,
    position,
    start_at,
    due_at,
    completed_at
)
SELECT
    admin.user_id,
    NULL,
    'Contoh To-Do Admin',
    'Task mandiri untuk contoh. Task ini tidak memiliki subtask.',
    'todo',
    'medium',
    1024,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP + INTERVAL '7 days',
    NULL
FROM public."user" AS admin
WHERE admin.username = 'admin'
  AND NOT EXISTS (
      SELECT 1
      FROM public.todos AS existing
      WHERE existing.user_id = admin.user_id
        AND existing.title = 'Contoh To-Do Admin'
  );

INSERT INTO public.todos (
    user_id,
    parent_todo_id,
    title,
    description,
    status,
    priority,
    position,
    start_at,
    due_at,
    completed_at
)
SELECT
    admin.user_id,
    NULL,
    'Contoh Task dengan Subtask',
    'Task induk untuk menunjukkan hubungan parent_todo_id.',
    'in_progress',
    'high',
    2048,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP + INTERVAL '5 days',
    NULL
FROM public."user" AS admin
WHERE admin.username = 'admin'
  AND NOT EXISTS (
      SELECT 1
      FROM public.todos AS existing
      WHERE existing.user_id = admin.user_id
        AND existing.title = 'Contoh Task dengan Subtask'
        AND existing.parent_todo_id IS NULL
  );

INSERT INTO public.todos (
    user_id,
    parent_todo_id,
    title,
    description,
    status,
    priority,
    position,
    start_at,
    due_at,
    completed_at
)
SELECT
    parent.user_id,
    parent.todo_id,
    'Contoh Subtask Pertama',
    'Subtask langsung dari Contoh Task dengan Subtask.',
    'todo',
    'medium',
    1024,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP + INTERVAL '2 days',
    NULL
FROM public.todos AS parent
JOIN public."user" AS admin ON admin.user_id = parent.user_id
WHERE admin.username = 'admin'
  AND parent.title = 'Contoh Task dengan Subtask'
  AND parent.parent_todo_id IS NULL
  AND NOT EXISTS (
      SELECT 1
      FROM public.todos AS existing
      WHERE existing.user_id = parent.user_id
        AND existing.parent_todo_id = parent.todo_id
        AND existing.title = 'Contoh Subtask Pertama'
  );
