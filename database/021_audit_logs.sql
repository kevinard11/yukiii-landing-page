-- Audit log bersifat append-only dan menyimpan metadata aktivitas tanpa body request.
CREATE TABLE IF NOT EXISTS public.audit_logs (
    audit_log_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    actor_user_id BIGINT REFERENCES public."user" (user_id) ON DELETE SET NULL,
    actor_username VARCHAR(160),
    actor_identifier VARCHAR(160),
    action VARCHAR(40) NOT NULL,
    http_method VARCHAR(12) NOT NULL,
    request_path VARCHAR(512) NOT NULL,
    entity_type VARCHAR(40),
    entity_id BIGINT,
    source_ip VARCHAR(64) NOT NULL,
    response_status SMALLINT NOT NULL CHECK (response_status BETWEEN 100 AND 599),
    outcome VARCHAR(16) NOT NULL CHECK (outcome IN ('success', 'failure')),
    CONSTRAINT audit_logs_action_not_blank CHECK (LENGTH(BTRIM(action)) > 0),
    CONSTRAINT audit_logs_method_not_blank CHECK (LENGTH(BTRIM(http_method)) > 0),
    CONSTRAINT audit_logs_path_not_blank CHECK (LENGTH(BTRIM(request_path)) > 0)
);

CREATE INDEX IF NOT EXISTS audit_logs_occurred_idx
    ON public.audit_logs (occurred_at DESC, audit_log_id DESC);
CREATE INDEX IF NOT EXISTS audit_logs_actor_idx
    ON public.audit_logs (actor_user_id, occurred_at DESC, audit_log_id DESC);
CREATE INDEX IF NOT EXISTS audit_logs_action_idx
    ON public.audit_logs (action, occurred_at DESC, audit_log_id DESC);

-- Tidak ada endpoint hapus untuk tabel ini agar riwayat audit tetap utuh.
