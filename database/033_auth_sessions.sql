-- Session ID acak menghubungkan JWT dengan catatan yang dapat dicabut.
-- Token JWT, cookie, dan token CSRF tidak disimpan dalam bentuk asli.
CREATE TABLE IF NOT EXISTS public.auth_sessions (
    session_id UUID PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES public."user" (user_id),
    user_agent TEXT NOT NULL DEFAULT '',
    source_ip TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE
);

-- Indeks parsial mempercepat pencarian sesi yang masih berpotensi aktif.
CREATE INDEX IF NOT EXISTS auth_sessions_user_active_idx
    ON public.auth_sessions (user_id, expires_at)
    WHERE revoked_at IS NULL AND is_deleted = FALSE;

-- Izin khusus untuk admin atau role yang ditugaskan mengelola sesi user lain.
INSERT INTO public.rbac_permissions (feature, action)
VALUES ('sessions', 'revoke')
ON CONFLICT (feature, action) DO NOTHING;

INSERT INTO public.rbac_role_permissions (role_id, permission_id, scope)
SELECT r.role_id, p.permission_id, 'all'
FROM public."role" r
JOIN public.rbac_permissions p ON p.feature = 'sessions' AND p.action = 'revoke'
WHERE r.role_name = 'admin' AND NOT r.is_deleted
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Trigger mencabut sesi di transaksi yang sama untuk semua jalur perubahan password.
CREATE OR REPLACE FUNCTION public.revoke_sessions_on_password_change()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE public.auth_sessions
    SET revoked_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
    WHERE user_id = NEW.user_id AND revoked_at IS NULL AND NOT is_deleted;
    RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS revoke_sessions_on_password_change ON public."user";
CREATE TRIGGER revoke_sessions_on_password_change
AFTER UPDATE OF password_hash ON public."user"
FOR EACH ROW WHEN (OLD.password_hash IS DISTINCT FROM NEW.password_hash)
EXECUTE FUNCTION public.revoke_sessions_on_password_change();
