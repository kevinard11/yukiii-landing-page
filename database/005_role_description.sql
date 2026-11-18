ALTER TABLE public."role"
    ADD COLUMN IF NOT EXISTS role_description TEXT NOT NULL DEFAULT '';

UPDATE public."role"
SET role_description = CASE role_name
    WHEN 'admin' THEN 'Administrator yang dapat mengelola pengguna dan data aplikasi.'
    WHEN 'user' THEN 'Pengguna terdaftar yang dapat menggunakan fitur aplikasi.'
    ELSE role_description
END
WHERE BTRIM(role_description) = '';

ALTER TABLE public."role"
    ALTER COLUMN role_description DROP DEFAULT;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'role_description_not_blank'
          AND conrelid = 'public."role"'::regclass
    ) THEN
        ALTER TABLE public."role"
            ADD CONSTRAINT role_description_not_blank
            CHECK (LENGTH(BTRIM(role_description)) > 0);
    END IF;
END;
$$;
