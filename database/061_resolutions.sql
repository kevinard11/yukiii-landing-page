-- Satu dokumen kecil per pengguna dan tahun. Surat tidak ikut berubah saat progres disimpan.
CREATE TABLE annual_resolutions (
    user_id bigint REFERENCES public."user"(user_id),
    year integer CHECK (year BETWEEN 2000 AND 2100),
    revision bigint NOT NULL DEFAULT 1,
    goals jsonb NOT NULL CHECK (jsonb_array_length(goals) <= 40),
    letter text NOT NULL DEFAULT '' CHECK (length(letter) <= 1200),
    PRIMARY KEY (user_id, year)
);
INSERT INTO rbac_permissions(feature, action) VALUES ('resolutions','read'), ('resolutions','edit')
ON CONFLICT DO NOTHING;
INSERT INTO rbac_role_permissions(role_id,permission_id,scope)
SELECT r.role_id,p.permission_id,'own' FROM public."role" r CROSS JOIN rbac_permissions p
WHERE p.feature='resolutions' AND r.role_name IN ('admin','user') AND NOT r.is_deleted
ON CONFLICT DO NOTHING;
