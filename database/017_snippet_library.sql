-- Snippet dapat bersifat pribadi atau dibagikan ke semua user yang terautentikasi.
CREATE TABLE IF NOT EXISTS public.snippets (
    snippet_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT REFERENCES public."user" (user_id) ON DELETE CASCADE,
    visibility VARCHAR(16) NOT NULL DEFAULT 'private' CHECK (visibility IN ('private', 'shared')),
    language VARCHAR(24) NOT NULL CHECK (language IN ('go', 'java', 'docker', 'terraform', 'javascript')),
    title VARCHAR(160) NOT NULL CHECK (LENGTH(BTRIM(title)) BETWEEN 1 AND 160),
    description VARCHAR(500) NOT NULL DEFAULT '',
    content TEXT NOT NULL CHECK (LENGTH(BTRIM(content)) BETWEEN 1 AND 20000),
    tags TEXT[] NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    CONSTRAINT snippets_private_owner_required CHECK (visibility = 'shared' OR user_id IS NOT NULL)
);

CREATE INDEX IF NOT EXISTS snippets_private_owner_idx
    ON public.snippets (user_id, updated_at DESC, snippet_id DESC)
    WHERE is_deleted = FALSE AND user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS snippets_shared_updated_idx
    ON public.snippets (updated_at DESC, snippet_id DESC)
    WHERE is_deleted = FALSE AND visibility = 'shared';
CREATE INDEX IF NOT EXISTS snippets_tags_gin_idx ON public.snippets USING GIN (tags)
    WHERE is_deleted = FALSE;
CREATE UNIQUE INDEX IF NOT EXISTS snippets_system_seed_unique ON public.snippets (language, title)
    WHERE user_id IS NULL AND is_deleted = FALSE;

DROP TRIGGER IF EXISTS set_snippets_updated_at ON public.snippets;
CREATE TRIGGER set_snippets_updated_at BEFORE UPDATE ON public.snippets
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

-- Simpan favorit per user agar favorit pada snippet shared tetap bersifat pribadi.
CREATE TABLE IF NOT EXISTS public.snippet_favorites (
    favorite_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES public."user" (user_id) ON DELETE CASCADE,
    snippet_id BIGINT NOT NULL REFERENCES public.snippets (snippet_id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE
);
CREATE UNIQUE INDEX IF NOT EXISTS snippet_favorites_active_unique
    ON public.snippet_favorites (user_id, snippet_id) WHERE is_deleted = FALSE;
CREATE INDEX IF NOT EXISTS snippet_favorites_user_idx
    ON public.snippet_favorites (user_id, snippet_id) WHERE is_deleted = FALSE;
DROP TRIGGER IF EXISTS set_snippet_favorites_updated_at ON public.snippet_favorites;
CREATE TRIGGER set_snippet_favorites_updated_at BEFORE UPDATE ON public.snippet_favorites
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

-- Contoh command bersama dimiliki sistem sehingga user tidak dapat mengubahnya.
INSERT INTO public.snippets (user_id, visibility, language, title, description, content, tags)
VALUES
    (NULL,'shared','go','Initialize a Go module','Create a module manifest for a new Go project.','go mod init example.com/myapp',ARRAY['module','setup']),
    (NULL,'shared','go','Resolve Go dependencies','Download and clean up module dependencies.','go mod tidy',ARRAY['dependencies']),
    (NULL,'shared','go','Format Go source','Format Go files in the current module.','go fmt ./...',ARRAY['format']),
    (NULL,'shared','go','Run Go tests','Run tests for all packages in the module.','go test ./...',ARRAY['test']),
    (NULL,'shared','go','Run the current Go package','Run the main package from the current directory.','go run .',ARRAY['run']),
    (NULL,'shared','go','Build all Go packages','Compile all packages in the current module.','go build ./...',ARRAY['build']),
    (NULL,'shared','java','Run Maven tests','Execute the test phase with the Maven wrapper.','./mvnw test',ARRAY['maven','test']),
    (NULL,'shared','java','Package with Maven','Clean and package the application using the Maven wrapper.','./mvnw clean package',ARRAY['maven','build']),
    (NULL,'shared','java','Run Spring Boot with Maven','Start a Spring Boot application using the Maven wrapper.','./mvnw spring-boot:run',ARRAY['maven','spring-boot','run']),
    (NULL,'shared','java','Inspect Maven dependencies','Print the resolved Maven dependency tree.','./mvnw dependency:tree',ARRAY['maven','dependencies']),
    (NULL,'shared','java','Run a packaged JAR','Run a JAR produced in the Maven target directory.','java -jar target/app.jar',ARRAY['java','run']),
    (NULL,'shared','java','Run Gradle tests','Execute tests with the Gradle wrapper.','./gradlew test',ARRAY['gradle','test']),
    (NULL,'shared','docker','Build a local image','Build an image from the Dockerfile in the current directory.','docker build -t myapp:local .',ARRAY['image','build']),
    (NULL,'shared','docker','Run a container locally','Run the image and publish container port 8080 on local port 8080.','docker run --rm --name myapp -p 8080:8080 myapp:local',ARRAY['container','run']),
    (NULL,'shared','docker','Start Compose services','Build and start Compose services in the background.','docker compose up --build -d',ARRAY['compose','start']),
    (NULL,'shared','docker','Follow Compose logs','Follow logs from every service in the current Compose project.','docker compose logs -f',ARRAY['compose','logs']),
    (NULL,'shared','docker','Open a shell in a container','Start a shell in a running container; replace the service name as needed.','docker compose exec <service> sh',ARRAY['compose','shell']),
    (NULL,'shared','docker','Stop Compose services','Stop and remove containers and the default network.','docker compose down',ARRAY['compose','stop']),
    (NULL,'shared','terraform','Initialize Terraform','Download providers and initialize the current working directory.','terraform init',ARRAY['init']),
    (NULL,'shared','terraform','Format Terraform files','Format Terraform files recursively from the current directory.','terraform fmt -recursive',ARRAY['format']),
    (NULL,'shared','terraform','Validate Terraform configuration','Check configuration syntax and internal consistency.','terraform validate',ARRAY['validate']),
    (NULL,'shared','terraform','Review an infrastructure plan','Preview infrastructure changes before applying them.','terraform plan',ARRAY['plan']),
    (NULL,'shared','terraform','Apply an infrastructure plan','Create or modify infrastructure after reviewing the plan.','terraform apply',ARRAY['apply']),
    (NULL,'shared','terraform','List Terraform state resources','List resources currently recorded in the Terraform state.','terraform state list',ARRAY['state']),
    (NULL,'shared','javascript','Install npm dependencies','Install dependencies declared by package.json.','npm install',ARRAY['npm','dependencies']),
    (NULL,'shared','javascript','Start the development server','Run the development script declared in package.json.','npm run dev',ARRAY['npm','development']),
    (NULL,'shared','javascript','Build for production','Run the production build script declared in package.json.','npm run build',ARRAY['npm','build']),
    (NULL,'shared','javascript','Run project tests','Run the test script declared in package.json.','npm test',ARRAY['npm','test']),
    (NULL,'shared','javascript','Run a Node.js file','Execute a JavaScript file with Node.js.','node src/index.js',ARRAY['node','run']),
    (NULL,'shared','javascript','Watch a Node.js file','Restart Node.js when files change (Node.js versions with --watch support).','node --watch src/index.js',ARRAY['node','watch'])
ON CONFLICT (language, title) WHERE user_id IS NULL AND is_deleted = FALSE DO NOTHING;

