CREATE TABLE IF NOT EXISTS public."role" (
    role_id SMALLINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    role_name TEXT NOT NULL UNIQUE
);

INSERT INTO public."role" (role_name)
VALUES ('admin'), ('user')
ON CONFLICT (role_name) DO NOTHING;

ALTER TABLE public."user"
    ADD COLUMN IF NOT EXISTS email TEXT,
    ADD COLUMN IF NOT EXISTS role_id SMALLINT;

UPDATE public."user"
SET email = 'drlobsterard@gmail.com'
WHERE username = 'admin' AND email IS NULL;

UPDATE public."user"
SET email = LOWER(username) || '+' || user_id::TEXT || '@example.invalid'
WHERE email IS NULL;

UPDATE public."user" AS u
SET role_id = r.role_id
FROM public."role" AS r
WHERE u.role_id IS NULL
  AND r.role_name = CASE WHEN u.username = 'admin' THEN 'admin' ELSE 'user' END;

ALTER TABLE public."user"
    ALTER COLUMN email SET NOT NULL,
    ALTER COLUMN role_id SET NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS user_email_unique_idx
    ON public."user" (LOWER(email));

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'user_role_id_fkey'
    ) THEN
        ALTER TABLE public."user"
            ADD CONSTRAINT user_role_id_fkey
            FOREIGN KEY (role_id) REFERENCES public."role" (role_id);
    END IF;
END;
$$;

CREATE TABLE IF NOT EXISTS public.profile (
    user_id BIGINT PRIMARY KEY REFERENCES public."user" (user_id) ON DELETE CASCADE,
    hobbies TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    job TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO public.profile (user_id, hobbies, phone, job)
SELECT user_id,
       CASE WHEN username = 'admin' THEN 'Membaca' ELSE '' END,
       CASE WHEN username = 'admin' THEN '+620000000000' ELSE '' END,
       CASE WHEN username = 'admin' THEN 'Administrator' ELSE '' END
FROM public."user"
ON CONFLICT (user_id) DO NOTHING;

CREATE TABLE IF NOT EXISTS public.password_reset_tokens (
    token_hash TEXT PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES public."user" (user_id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    used_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS password_reset_tokens_user_id_idx
    ON public.password_reset_tokens (user_id);
