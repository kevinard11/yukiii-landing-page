INSERT INTO public.rbac_permissions(feature, action)
VALUES ('watermark', 'read')
ON CONFLICT (feature, action) DO NOTHING;

INSERT INTO public.rbac_role_permissions(role_id, permission_id, scope)
SELECT r.role_id, p.permission_id, CASE WHEN r.role_name = 'admin' THEN 'all' ELSE 'own' END
FROM public."role" r CROSS JOIN public.rbac_permissions p
WHERE r.role_name IN ('admin', 'user') AND NOT r.is_deleted
  AND p.feature = 'watermark' AND p.action = 'read'
ON CONFLICT (role_id, permission_id) DO NOTHING;
