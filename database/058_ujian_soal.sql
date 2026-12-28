INSERT INTO public.rbac_permissions(feature, action)
VALUES ('exams', 'read')
ON CONFLICT (feature, action) DO NOTHING;

INSERT INTO public.rbac_role_permissions(role_id, permission_id, scope)
SELECT r.role_id, p.permission_id, CASE WHEN r.role_name = 'admin' THEN 'all' ELSE 'own' END
FROM public."role" r CROSS JOIN public.rbac_permissions p
WHERE r.role_name IN ('admin', 'user') AND NOT r.is_deleted
  AND p.feature = 'exams' AND p.action = 'read'
ON CONFLICT (role_id, permission_id) DO NOTHING;

CREATE TABLE exam_images (
  digest text PRIMARY KEY,
  content bytea NOT NULL
);
CREATE TABLE exam_questions (
  id text PRIMARY KEY,
  body jsonb NOT NULL
);
CREATE TABLE exams (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  config jsonb NOT NULL
);
CREATE TABLE exam_assignments (
  exam bigint REFERENCES exams,
  user_id bigint REFERENCES public."user",
  PRIMARY KEY (exam, user_id)
);
CREATE INDEX exam_participant ON exam_assignments(user_id);
-- Snapshot menjaga isi ujian dan nilai lama ketika admin mengedit bank soal.
CREATE TABLE exam_runs (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  exam bigint NOT NULL REFERENCES exams,
  user_id bigint NOT NULL REFERENCES public."user",
  deadline bigint NOT NULL,
  finished bigint,
  config jsonb NOT NULL,
  questions jsonb NOT NULL,
  answers jsonb NOT NULL DEFAULT '{}',
  marks jsonb NOT NULL DEFAULT '[]',
  grades jsonb NOT NULL DEFAULT '{}',
  score numeric(5,2)
);
CREATE INDEX exam_attempts ON exam_runs(user_id, exam, id DESC);
CREATE UNIQUE INDEX exam_in_progress ON exam_runs(user_id, exam) WHERE finished IS NULL;
