INSERT INTO public."user" (username, email, password_hash, role_id)
SELECT 'ainaya', 'ainaya.dev@example.invalid',
       '$2a$10$j/8x6gP.JU5Q3XRSkGqSzea8ZNt84vt5ZD7aLlPhM2i6ZNURy8hN6',
       role.role_id
FROM public."role" AS role
WHERE role.role_name = 'user'
ON CONFLICT (username) DO UPDATE
SET email = EXCLUDED.email,
    role_id = EXCLUDED.role_id;

INSERT INTO public.profile (user_id, hobbies, phone, job)
SELECT user_id, 'Membaca dan fotografi', '+6281234567890', 'Mahasiswa'
FROM public."user"
WHERE username = 'ainaya'
ON CONFLICT (user_id) DO NOTHING;

INSERT INTO public.user_login_security (user_id)
SELECT user_id FROM public."user" WHERE username = 'ainaya'
ON CONFLICT (user_id) DO NOTHING;

INSERT INTO public.todos (
    user_id, parent_todo_id, title, description, status, priority, position,
    start_at, due_at, completed_at
)
SELECT user_id, NULL, 'Contoh To-Do Ainaya',
       'Task contoh untuk akun Ainaya; dapat diubah atau dihapus saat development.',
       'todo', 'medium', 1024, NULL, NULL, NULL
FROM public."user" AS account
WHERE account.username = 'ainaya'
  AND NOT EXISTS (
      SELECT 1 FROM public.todos AS existing
      WHERE existing.user_id = account.user_id
        AND existing.title = 'Contoh To-Do Ainaya'
  );
