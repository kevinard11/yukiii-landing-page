CREATE TABLE IF NOT EXISTS public.login_security_policy (
    policy_id SMALLINT PRIMARY KEY DEFAULT 1 CHECK (policy_id = 1),
    max_failed_attempts INTEGER NOT NULL DEFAULT 3
        CHECK (max_failed_attempts BETWEEN 1 AND 20),
    failure_window_minutes INTEGER NOT NULL DEFAULT 1
        CHECK (failure_window_minutes BETWEEN 1 AND 1440),
    lock_duration_minutes INTEGER NOT NULL DEFAULT 5
        CHECK (lock_duration_minutes BETWEEN 1 AND 10080),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO public.login_security_policy (policy_id)
VALUES (1)
ON CONFLICT (policy_id) DO NOTHING;

CREATE TABLE IF NOT EXISTS public.user_login_security (
    user_id BIGINT PRIMARY KEY REFERENCES public."user" (user_id) ON DELETE CASCADE,
    failed_attempts INTEGER NOT NULL DEFAULT 0 CHECK (failed_attempts >= 0),
    window_started_at TIMESTAMPTZ,
    last_failed_at TIMESTAMPTZ,
    is_locked BOOLEAN NOT NULL DEFAULT FALSE,
    locked_at TIMESTAMPTZ,
    lock_expires_at TIMESTAMPTZ,
    unlocked_at TIMESTAMPTZ,
    unlocked_by_user_id BIGINT REFERENCES public."user" (user_id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT user_login_security_lock_state_consistent CHECK (
        (is_locked AND locked_at IS NOT NULL AND lock_expires_at IS NOT NULL)
        OR (NOT is_locked AND locked_at IS NULL AND lock_expires_at IS NULL)
    )
);

CREATE INDEX IF NOT EXISTS user_login_security_locked_idx
    ON public.user_login_security (locked_at DESC, user_id)
    WHERE is_locked;

CREATE TABLE IF NOT EXISTS public.admin_notifications (
    notification_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_type TEXT NOT NULL CHECK (event_type IN ('account_locked', 'account_unlocked')),
    user_id BIGINT REFERENCES public."user" (user_id) ON DELETE SET NULL,
    username_snapshot TEXT NOT NULL,
    message TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    read_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS admin_notifications_read_created_idx
    ON public.admin_notifications (read_at, created_at DESC, notification_id DESC);

INSERT INTO public.user_login_security (user_id)
SELECT user_id FROM public."user"
ON CONFLICT (user_id) DO NOTHING;

DROP TRIGGER IF EXISTS set_login_security_policy_updated_at ON public.login_security_policy;
CREATE TRIGGER set_login_security_policy_updated_at
BEFORE UPDATE ON public.login_security_policy
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

DROP TRIGGER IF EXISTS set_user_login_security_updated_at ON public.user_login_security;
CREATE TRIGGER set_user_login_security_updated_at
BEFORE UPDATE ON public.user_login_security
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

DROP TRIGGER IF EXISTS set_admin_notifications_updated_at ON public.admin_notifications;
CREATE TRIGGER set_admin_notifications_updated_at
BEFORE UPDATE ON public.admin_notifications
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();
