-- Hanya perbarui dokumen bawaan yang masih sama dengan seed 044, 046, 049 dan 050.
WITH originals(title, checksum) AS (
  VALUES
    ('KevInside · Arsitektur dan peta repositori', '3e35ec2d62a6ac5f11aa45290bf8d0b1d229ddc6e0b9b1db4c7b7cc53c5cf565'),
    ('KevInside · Runbook startup semua service', '52d2718d327af6d2af3ac39150598c38a9837e7a3a7172aee0be70da62b26d40'),
    ('KevInside · Topologi 01 · DEV — make dev', '21342b5abf3007d12f301e3b8e0eeaf8f59e07d5c075da767a039a2fa982aab9'),
    ('KevInside · Topologi 05 · GitHub Codespaces — lab Compose', '532d2df73a115b260b75631e64e8379e7cb10edd4172b4e01f6382bb721e13bf'),
    ('KevInside · Cloudflare — DNS, HTTPS, Redirect Rules dan Tunnel', '9f37019e0ff66d239082496aad5c881fc13f39ab4a7fd7001b9dde81068c24da')
)
UPDATE public.pages AS p
SET content = replace(p.content::text, 'Enjoy', 'Playground')::jsonb, updated_at = CURRENT_TIMESTAMP
FROM originals o, public."user" u JOIN public."role" r ON r.role_id = u.role_id
WHERE p.user_id = u.user_id AND p.title = o.title
  AND u.username = 'admin' AND r.role_name = 'admin'
  AND NOT p.is_deleted AND NOT u.is_deleted AND NOT r.is_deleted
  AND encode(sha256(convert_to(p.content::text, 'UTF8')), 'hex') = o.checksum;

UPDATE public.snippets
SET content = replace(content, '/enjoy', '/playground')
WHERE title = 'Traefik · Uji HTTPS dengan CA lokal'
  AND user_id IS NULL AND visibility = 'shared' AND NOT is_deleted
  AND encode(sha256(convert_to(content, 'UTF8')), 'hex') = 'f776bc591e004b10949feafe7d86eb4534133320c4fe377abb85167934dcf46a';
