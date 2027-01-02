CREATE TABLE document_templates (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 owner_id bigint NOT NULL REFERENCES public."user"(user_id),
 kind text NOT NULL, source bytea NOT NULL,
 is_deleted boolean NOT NULL DEFAULT false,
 UNIQUE(owner_id,id)
);
CREATE TABLE document_drafts (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 owner_id bigint NOT NULL REFERENCES public."user"(user_id),
 template_id bigint,
 title text NOT NULL, state jsonb NOT NULL,
 revision bigint NOT NULL DEFAULT 1,
 created_at timestamptz NOT NULL DEFAULT now(),
 updated_at timestamptz NOT NULL DEFAULT now(),
 is_deleted boolean NOT NULL DEFAULT false,
 FOREIGN KEY(owner_id,template_id) REFERENCES document_templates(owner_id,id)
);
CREATE INDEX draft_owner ON document_drafts(owner_id,updated_at DESC) WHERE NOT is_deleted;
CREATE INDEX template_owner ON document_templates(owner_id,id) WHERE NOT is_deleted;
INSERT INTO rbac_permissions(feature,action) VALUES
 ('documents','read'),('documents','create'),('documents','edit'),('documents','delete'),('documents','templates')
 ON CONFLICT DO NOTHING;
INSERT INTO rbac_role_permissions(role_id,permission_id,scope)
 SELECT r.role_id,p.permission_id,'own' FROM public."role" r CROSS JOIN rbac_permissions p
 WHERE p.feature='documents' AND r.role_name IN ('admin','user') AND NOT r.is_deleted
 ON CONFLICT DO NOTHING;
