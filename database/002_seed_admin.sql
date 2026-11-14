INSERT INTO public."user" (username, password_hash)
VALUES ('admin', '$2a$12$o9cW4UToxFbdaaeMTXrYR.k08IlxL7SThgTsXUxJsU0W8zBswFUre')
ON CONFLICT (username) DO NOTHING;
