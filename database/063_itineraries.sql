CREATE TABLE IF NOT EXISTS itineraries (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES public."user"(user_id),
    revision bigint NOT NULL DEFAULT 1,
    plan jsonb NOT NULL CHECK (jsonb_array_length(plan->'items') <= 300),
    is_deleted boolean NOT NULL DEFAULT false
);
CREATE INDEX IF NOT EXISTS trips_owner ON itineraries(user_id,id DESC) WHERE NOT is_deleted;

INSERT INTO rbac_permissions(feature,action) VALUES
 ('trips','read'),('trips','edit'),('trips','create'),('trips','delete')
ON CONFLICT DO NOTHING;
INSERT INTO rbac_role_permissions(role_id,permission_id,scope)
SELECT r.role_id,p.permission_id,'own' FROM public."role" r CROSS JOIN rbac_permissions p
WHERE p.feature='trips' AND r.role_name IN ('admin','user') AND NOT r.is_deleted
ON CONFLICT DO NOTHING;
