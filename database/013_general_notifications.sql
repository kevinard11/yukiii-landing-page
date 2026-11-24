CREATE TABLE IF NOT EXISTS public.notifications (
    notification_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    recipient_user_id BIGINT NOT NULL REFERENCES public."user" (user_id) ON DELETE CASCADE,
    actor_user_id BIGINT REFERENCES public."user" (user_id) ON DELETE SET NULL,
    related_user_id BIGINT REFERENCES public."user" (user_id) ON DELETE SET NULL,
    event_type TEXT NOT NULL,
    title TEXT NOT NULL,
    message TEXT NOT NULL,
    entity_type TEXT,
    entity_id BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    read_at TIMESTAMPTZ,
    CONSTRAINT notifications_event_type_not_blank CHECK (LENGTH(BTRIM(event_type)) > 0),
    CONSTRAINT notifications_title_not_blank CHECK (LENGTH(BTRIM(title)) > 0),
    CONSTRAINT notifications_message_not_blank CHECK (LENGTH(BTRIM(message)) > 0)
);

CREATE INDEX IF NOT EXISTS notifications_recipient_created_idx
    ON public.notifications (recipient_user_id, created_at DESC, notification_id DESC);
CREATE INDEX IF NOT EXISTS notifications_recipient_unread_idx
    ON public.notifications (recipient_user_id, read_at, created_at DESC, notification_id DESC);

DROP TRIGGER IF EXISTS set_notifications_updated_at ON public.notifications;
CREATE TRIGGER set_notifications_updated_at
BEFORE UPDATE ON public.notifications
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

-- Preserve existing admin-only events and give each active administrator their own inbox entry.
INSERT INTO public.notifications (
    recipient_user_id, related_user_id, event_type, title, message, entity_type, entity_id,
    created_at, updated_at, read_at
)
SELECT admin.user_id, event.user_id, event.event_type,
       CASE event.event_type
           WHEN 'account_locked' THEN 'Akun terkunci'
           ELSE 'Akun dibuka'
       END,
       event.message, 'user', event.user_id,
       event.created_at, event.updated_at, event.read_at
FROM public.admin_notifications event
CROSS JOIN public."user" admin
JOIN public.role role ON role.role_id = admin.role_id
WHERE role.role_name = 'admin' AND admin.is_active
ON CONFLICT DO NOTHING;

DROP TABLE IF EXISTS public.admin_notifications;
