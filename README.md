# notes-api

A REST API for personal notes, built with Go, Gin, GORM and PostgreSQL.

## Requirements

- Go 1.26 or newer
- Docker with Docker Compose

## Setup

1. Clone the repo and enter the folder:

   ```bash
   git clone https://github.com/Aakash-Gupta101/notes-api.git
   cd notes-api
   ```

2. Create your `.env` from the example and set a password:

   ```bash
   cp .env.example .env
   ```

   | Key | Required | Default | Used for |
   |-----|----------|---------|----------|
   | `PORT` | No | `8080` | Port the API listens on |
   | `POSTGRES_PASSWORD` | Yes | none | Password Docker gives the database user |
   | `DATABASE_URL` | Yes | none | How the API connects to Postgres. Use the same password. |

3. Start Postgres:

   ```bash
   docker compose up -d
   ```

   Postgres runs on host port **5433** (user `aakash`, database `notes`).

4. Run the API:

   ```bash
   go run ./cmd/api
   ```

   The `notes` table is created automatically at startup. The API listens on `http://localhost:8080`.

To stop Postgres: `docker compose down`. Your notes are kept in the `pgdata` volume. To delete them too: `docker compose down -v`.

## Endpoints

| Method | Path | Does | Success |
|--------|------|------|---------|
| POST | `/api/v1/notes` | Create a note | 201 + the note |
| GET | `/api/v1/notes` | List notes, newest first. `?search=` filters by title | 200 + list |
| GET | `/api/v1/notes/:id` | Get one note | 200 + the note |
| PUT | `/api/v1/notes/:id` | Update title, body and pinned | 200 + the note |
| DELETE | `/api/v1/notes/:id` | Delete a note | 204, no body |

### Request body (POST and PUT)

```json
{
  "title": "Learn Go",
  "body": "slices and maps",
  "pinned": false
}
```

| Field | Rule |
|-------|------|
| `title` | Required, 2 to 200 characters |
| `body` | Optional, up to 10,000 characters |
| `pinned` | Optional, `true` or `false` (default `false`) |

## Try it with Postman

1. In Postman, choose **Import** and select `notes-api.postman_collection.json`.
2. The collection uses the variable `baseUrl` (default `http://localhost:8080`).
3. Run the whole collection in order with the **Collection Runner**. Each request checks its own status code. The create request saves the new note's ID for the requests after it.
