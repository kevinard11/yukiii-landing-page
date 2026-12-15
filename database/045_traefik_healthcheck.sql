-- Pembacaan status Traefik terpisah dari izin Nginx dan diberikan ke admin bawaan.
INSERT INTO public.rbac_permissions(feature, action)
VALUES ('healthcheck_traefik', 'read')
ON CONFLICT (feature, action) DO NOTHING;

INSERT INTO public.rbac_role_permissions(role_id, permission_id, scope)
SELECT r.role_id, p.permission_id, 'all'
FROM public."role" r CROSS JOIN public.rbac_permissions p
WHERE r.role_name = 'admin' AND NOT r.is_deleted
  AND p.feature = 'healthcheck_traefik' AND p.action = 'read'
ON CONFLICT (role_id, permission_id) DO NOTHING;
