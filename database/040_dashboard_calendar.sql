-- Widget memakai izin tersendiri. Izin sumber Kalender dan To-Do tetap diperiksa saat membaca agenda.
INSERT INTO public.rbac_permissions(feature, action)
VALUES ('dashboard_calendar', 'read')
ON CONFLICT (feature, action) DO NOTHING;

INSERT INTO public.rbac_role_permissions(role_id, permission_id, scope)
SELECT r.role_id, p.permission_id, CASE WHEN r.role_name='admin' THEN 'all' ELSE 'own' END
FROM public."role" r CROSS JOIN public.rbac_permissions p
WHERE r.role_name IN ('admin','user') AND NOT r.is_deleted
  AND p.feature='dashboard_calendar' AND p.action='read'
ON CONFLICT (role_id, permission_id) DO NOTHING;
