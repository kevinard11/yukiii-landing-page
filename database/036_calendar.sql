CREATE TABLE IF NOT EXISTS public.calendar_events (
    event_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES public."user" (user_id),
    title VARCHAR(160) NOT NULL CHECK (length(btrim(title)) > 0),
    description TEXT NOT NULL DEFAULT '',
    location VARCHAR(160) NOT NULL DEFAULT '',
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    all_day BOOLEAN NOT NULL DEFAULT FALSE,
    color VARCHAR(12) NOT NULL CHECK (color IN ('blue', 'teal', 'violet', 'rose', 'amber')),
    tags TEXT[] NOT NULL DEFAULT '{}',
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (starts_at < ends_at)
);
CREATE INDEX IF NOT EXISTS calendar_events_owner_start ON public.calendar_events(user_id, starts_at) WHERE NOT is_deleted;
CREATE INDEX IF NOT EXISTS calendar_events_start ON public.calendar_events(starts_at) WHERE NOT is_deleted;

CREATE TABLE IF NOT EXISTS public.calendar_attachments (
    attachment_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id BIGINT NOT NULL REFERENCES public.calendar_events(event_id),
    object_key TEXT UNIQUE NOT NULL,
    filename TEXT NOT NULL,
    content_type TEXT NOT NULL,
    size_bytes BIGINT NOT NULL CHECK (size_bytes BETWEEN 1 AND 10485760),
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS calendar_attachments_event ON public.calendar_attachments(event_id) WHERE NOT is_deleted;

INSERT INTO public.rbac_permissions(feature, action)
VALUES ('calendar','read'), ('calendar','create'), ('calendar','edit'), ('calendar','delete')
ON CONFLICT (feature, action) DO NOTHING;

INSERT INTO public.rbac_role_permissions(role_id, permission_id, scope)
SELECT r.role_id, p.permission_id, CASE WHEN r.role_name = 'admin' AND p.action <> 'create' THEN 'all' ELSE 'own' END
FROM public."role" r CROSS JOIN public.rbac_permissions p
WHERE r.role_name IN ('admin','user') AND NOT r.is_deleted AND p.feature='calendar'
ON CONFLICT (role_id, permission_id) DO NOTHING;
