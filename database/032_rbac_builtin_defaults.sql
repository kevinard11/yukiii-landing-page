-- Admin bawaan mendapat seluruh katalog. Cakupan pemilik diperluas untuk operasi baca/tulis.
INSERT INTO public.rbac_role_permissions (role_id, permission_id, scope)
SELECT r.role_id, p.permission_id,
       CASE WHEN p.feature LIKE 'healthcheck_%' OR p.action IN ('create', 'read_shared')
            THEN CASE WHEN p.feature = 'roles' THEN 'all' ELSE 'own' END
            ELSE 'all' END
FROM public."role" r CROSS JOIN public.rbac_permissions p
WHERE r.role_name = 'admin' AND NOT r.is_deleted
ON CONFLICT (role_id, permission_id) DO UPDATE SET scope = EXCLUDED.scope;

-- Role User bawaan memiliki Dashboard, To-Do, Pages, Album, dan Snippet.
-- Migrasi ini berjalan sekali. Perubahan role User setelahnya dikelola melalui UI.
DELETE FROM public.rbac_role_permissions rp USING public."role" r, public.rbac_permissions p
WHERE rp.role_id = r.role_id AND rp.permission_id = p.permission_id
  AND r.role_name = 'user' AND p.feature NOT IN ('dashboard', 'todos', 'pages', 'albums', 'snippets');
