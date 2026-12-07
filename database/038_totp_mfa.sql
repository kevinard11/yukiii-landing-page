-- Kebijakan terpisah dari faktor, sehingga admin dapat meminta enrolmen pada login berikutnya.
ALTER TABLE public."user"
    ADD COLUMN IF NOT EXISTS totp_required BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS totp_revision BIGINT NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS public.user_totp (
    user_id BIGINT PRIMARY KEY REFERENCES public."user"(user_id) ON DELETE CASCADE,
    secret_ciphertext BYTEA NOT NULL,
    confirmed BOOLEAN NOT NULL DEFAULT FALSE,
    last_step BIGINT NOT NULL DEFAULT -1,
    recovery_hashes TEXT[] NOT NULL DEFAULT '{}',
    challenge_hash TEXT UNIQUE,
    challenge_expires_at TIMESTAMPTZ,
    attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    attempt_window_started_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Reset password membatalkan proses login tertunda tanpa menonaktifkan faktor yang sudah didaftarkan.
CREATE OR REPLACE FUNCTION public.invalidate_totp_challenge_on_password_change()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE public.user_totp
    SET challenge_hash = NULL, challenge_expires_at = NULL, updated_at = now()
    WHERE user_id = NEW.user_id;
    RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS invalidate_totp_challenge_on_password_change ON public."user";
CREATE TRIGGER invalidate_totp_challenge_on_password_change
AFTER UPDATE OF password_hash ON public."user"
FOR EACH ROW WHEN (OLD.password_hash IS DISTINCT FROM NEW.password_hash)
EXECUTE FUNCTION public.invalidate_totp_challenge_on_password_change();
