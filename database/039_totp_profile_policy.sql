-- Seluruh status TOTP dari 038 berasal dari RBAC, jadi pertahankan sebagai kebijakan admin.
ALTER TABLE public."user"
    ADD COLUMN IF NOT EXISTS totp_required_by_admin BOOLEAN NOT NULL DEFAULT FALSE;

UPDATE public."user" SET totp_required_by_admin = TRUE WHERE totp_required;
