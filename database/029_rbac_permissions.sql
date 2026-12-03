-- Katalog memisahkan fitur dari aksi agar satu role dapat memiliki banyak izin.
CREATE TABLE IF NOT EXISTS public.rbac_permissions (
    permission_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    feature TEXT NOT NULL,
    action TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (feature, action)
);

-- Cakupan berlaku untuk tiap izin, bukan untuk seluruh role.
CREATE TABLE IF NOT EXISTS public.rbac_role_permissions (
    role_id SMALLINT NOT NULL REFERENCES public."role" (role_id),
    permission_id BIGINT NOT NULL REFERENCES public.rbac_permissions (permission_id),
    scope TEXT NOT NULL DEFAULT 'own' CHECK (scope IN ('own', 'all', 'role')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (role_id, permission_id)
);

-- Saat scope adalah role, daftar ini membatasi role pemilik data yang dapat diakses.
CREATE TABLE IF NOT EXISTS public.rbac_scope_roles (
    role_id SMALLINT NOT NULL,
    permission_id BIGINT NOT NULL,
    target_role_id SMALLINT NOT NULL REFERENCES public."role" (role_id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (role_id, permission_id, target_role_id),
    FOREIGN KEY (role_id, permission_id)
        REFERENCES public.rbac_role_permissions (role_id, permission_id) ON DELETE CASCADE
);

-- Seed katalog idempoten agar migrasi dapat digunakan pada setiap environment.
INSERT INTO public.rbac_permissions (feature, action)
SELECT feature, action
FROM (VALUES ('todos'), ('pages'), ('albums'), ('snippets')) AS f(feature)
CROSS JOIN (VALUES ('read'), ('create'), ('edit'), ('delete')) AS a(action)
ON CONFLICT (feature, action) DO NOTHING;

INSERT INTO public.rbac_permissions (feature, action)
VALUES ('dashboard', 'read'), ('audit_logs', 'read'), ('system', 'read'), ('system', 'edit'),
       ('trash', 'read'), ('trash', 'restore'),
       ('roles', 'read'), ('roles', 'create'), ('roles', 'edit'), ('roles', 'delete'), ('roles', 'assign'),
       ('healthcheck_backend', 'read'), ('healthcheck_frontend', 'read'),
       ('healthcheck_minio', 'read'), ('healthcheck_wazuh', 'read'), ('healthcheck_nginx', 'read')
ON CONFLICT (feature, action) DO NOTHING;

-- Role bawaan memperoleh izin awal sekali; perubahan admin berikutnya tidak ditimpa.
INSERT INTO public.rbac_role_permissions (role_id, permission_id, scope)
SELECT r.role_id, p.permission_id,
       CASE WHEN r.role_name = 'admin' AND p.feature IN ('audit_logs','system','roles') THEN 'all' ELSE 'own' END
FROM public."role" r
CROSS JOIN public.rbac_permissions p
WHERE r.is_deleted = FALSE
  AND (r.role_name = 'admin' OR
       (r.role_name = 'user' AND p.feature IN ('todos', 'pages', 'albums', 'snippets', 'dashboard', 'trash')))
ON CONFLICT (role_id, permission_id) DO NOTHING;
