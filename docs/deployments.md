## Deployment & Operations

This document describes how to provision dependencies, run database migrations, seed data, and run the Blog app in different environments.

### Requirements

- Go 1.25+
- Docker (for Postgres or containerized runs)
- Postgres 14+
- golang-migrate (for DB migrations)

### Environment

Copy `.env.sample` to `.env` and edit values as needed:

```
PG_USER=blog
PG_PASSWORD=1234
PG_DB=blog
PG_HOST=127.0.0.1
PG_PORT=5433
API_TOKEN=secretToken
APP_DISABLE_SIGNUP=true
```

Export into your shell for local runs:

```
export $(cat .env | xargs)
```

### Postgres via Docker

```
docker volume create postgres-19-volume
docker run --name pg \
  -e POSTGRES_PASSWORD=$PG_PASSWORD \
  -e POSTGRES_USER=$PG_USER \
  -p $PG_PORT:5432 \
  -v postgres-19-volume:/var/lib/postgresql \
  -d postgres:19-alpine
```

Create DB if needed:

```
psql postgresql://$PG_USER:$PG_PASSWORD@$PG_HOST:$PG_PORT/$PG_USER\?sslmode=disable -c "create database $PG_DB"
```

### Migrations

Install migrate (macOS):

```
brew install golang-migrate
```

Run migrations:

```
migrate -source file://migrations \
  -database postgresql://$PG_USER:$PG_PASSWORD@$PG_HOST:$PG_PORT/$PG_DB\?sslmode=disable up
```

### Seeding

Use the helper script to insert roles, users, and sample posts:

```
./scripts/server db-seed
```

### Running locally

Start DB and app together:

```
./scripts/server start --force
```

Development (live reload via Air):

```
./scripts/server dev --force
```

Rebuild + restart (ensures embedded templates refresh):

```
./scripts/server restart-blog
```

### Docker image

Build (arm64):

```
docker buildx build --platform=linux/arm64/v8 -t biswas/blog:v0.1 .
```

Build (amd64):

```
docker buildx build --platform=linux/amd64 -t biswas/blog:v0.1 .
```

Run:

```
docker run -d -p 22222:22222 --env-file .env --name blog biswas/blog:v0.1
```

Alternate port:

```
docker run -d -p 8080:8080 --env-file .env --name blog biswas/blog:v0.1 ./main --listen-addr :8080
```

### Useful script commands

```
./scripts/server start|stop|restart|status
./scripts/server start-blog|restart-blog|start-db
./scripts/server db "SELECT * FROM users LIMIT 5;"
./scripts/server db-migrate|db-seed|db-users|db-posts
./scripts/server test-go|test-playwright|test-all
./scripts/server logs blog|db
```


### One‑shot: Create a Formatting Demo Post

To verify end‑to‑end rendering (headings, lists, tables, quotes, code fences, read‑more marker, inline images), use the `demo-post` helper. It writes directly to the database via SQL.

```
# Create a rich demo post by title (default user_id=2, category_id=1)
./scripts/server demo-post "Formatting Showcase"

# Optional: specify user and category IDs
./scripts/server demo-post "Formatting Showcase" 2 1
```

It generates a slug from the title and includes:

- Read‑more marker (`<more-->`) to control excerpts
- H2/H3 headings and paragraphs with bold/italic/inline code
- Unordered/ordered lists (with nesting)
- Markdown table
- Code fences (Python, CSS, Go) highlighted by Prism
- Inline image (`/static/placeholder-featured.svg`)

Open the new post at:

```
http://localhost:22222/blog/formatting-showcase
```

Notes:
- Listing excerpts: If `<more-->` exists, excerpts show only the text before it; otherwise, the first 40 cleaned words are shown.
- The marker never appears in preview or the final post.

## PostgreSQL 19 upgrade

Before the first deployment, migrate each existing cluster in a maintenance window.
Complete staging and UAT before production.

1. Check database roles, extensions, free space and the current volume. Save the current Compose file.
2. Initialize an isolated PostgreSQL 19 container with a new volume, `blog-postgres-19-data`, at `/var/lib/postgresql`. Use the existing database owner and credentials.
3. Stop application writes. Use `pg_dump -Fc` on the source database. Keep the archive in a private backup directory.
4. Restore the archive with `pg_restore --exit-on-error --single-transaction`. Check every table count, sequence state and migration version against the source. Run `ANALYZE`.
5. Stop both database containers. Start the new Compose database. Check its health, version and data before you restart the app.
6. Verify the backup checksum and test the site. Keep the original volume for recovery.

If verification fails before writes resume, stop the new database and start the old Compose configuration.
After writes resume, preserve and reconcile new data before any rollback.
