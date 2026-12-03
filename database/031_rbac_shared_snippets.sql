-- Berbagi snippet tetap tersedia bagi role bawaan. Role baru memilih izin ini secara eksplisit.
INSERT INTO public.rbac_permissions (feature, action)
VALUES ('snippets','read_shared')
ON CONFLICT (feature,action) DO NOTHING;

INSERT INTO public.rbac_role_permissions (role_id,permission_id,scope)
SELECT r.role_id,p.permission_id,'own'
FROM public."role" r CROSS JOIN public.rbac_permissions p
WHERE r.role_name IN ('admin','user') AND NOT r.is_deleted
  AND p.feature='snippets' AND p.action='read_shared'
ON CONFLICT (role_id,permission_id) DO NOTHING;
