# User API

## Setup Guide

### Prerequisites

- **Go** 1.26 or later — [Install Go](https://go.dev/dl/)
- **Git** — [Install Git](https://git-scm.com/downloads)
- **NeonDB account** — [Sign up at neon.tech](https://neon.tech/) (free tier available)
- **SQLC** (optional, only if you modify SQL queries) — [Install SQLC](https://docs.sqlc.dev/en/latest/overview/install.html)

### 1. Clone the Repository

```bash
git clone https://github.com/bhaskarchand/user-api.git
cd user-api
```

### 2. Set Up NeonDB (PostgreSQL)

1. Go to the [Neon Console](https://console.neon.tech/).
2. Create a **new project** (or use an existing one).
3. Navigate to **Connection Details** and copy your **connection string**.  
   It will look like:
   ```
   postgresql://<user>:<password>@<host>/<dbname>?sslmode=require
   ```
4. Run the migration to create the `users` table.  
   Open the **SQL Editor** in the Neon Console and execute:

   ```sql
   CREATE TABLE IF NOT EXISTS users (
       id   SERIAL PRIMARY KEY,
       name TEXT   NOT NULL,
       dob  DATE   NOT NULL
   );
   ```


### 3. Configure Environment Variables

Copy the example env file and fill in your values:

```bash
cp .example.env .env
```

Edit `.env`:

```env
# NeonDB PostgreSQL connection string
DATABASE_URL="postgresql://<user>:<password>@<host>/<dbname>?sslmode=require"

# Application port (defaults to 3000 if not set)
APP_PORT="3000"
```

### 4. Install Dependencies

```bash
go mod download
```

### 5. Run the Server

```bash
go run cmd/server/main.go
```

You should see output like:

```
{"level":"info","msg":"database connection established"}
{"level":"info","msg":"starting server","address":":3000"}
```

The API is now running at `http://localhost:3000`.

---

## API Routes

**Base URL:** `http://localhost:3000/api/v1`

All responses include a `X-Request-Id` header for tracing.

| Method   | Endpoint             | Description              |
| -------- | -------------------- | ------------------------ |
| `POST`   | `/api/v1/users/`     | Create a new user        |
| `GET`    | `/api/v1/users/:id`  | Get a user by ID         |
| `PUT`    | `/api/v1/users/:id`  | Update a user by ID      |
| `DELETE` | `/api/v1/users/:id`  | Delete a user by ID      |
| `GET`    | `/api/v1/users/`     | List users (paginated)   |

---

### 1. Create User

**`POST /api/v1/users/`**

**Request Body:**

```json
{
  "name": "Bhaskar Chand",
  "dob": "2000-05-15"
}
```

| Field  | Type   | Required | Validation                          |
| ------ | ------ | -------- | ----------------------------------- |
| `name` | string | ✅       | Min 1, Max 100 characters           |
| `dob`  | string | ✅       | Date format `YYYY-MM-DD`            |

**Response — `201 Created`:**

```json
{
  "id": 1,
  "name": "Bhaskar Chand",
  "dob": "2000-05-15",
  "age": 26
}
```

**Error — `422 Unprocessable Entity` (validation failed):**

```json
{
  "error": "validation failed",
  "detail": "Key: 'CreateUserRequest.Name' Error:Field validation for 'Name' failed on the 'required' tag"
}
```

---

### 2. Get User by ID

**`GET /api/v1/users/:id`**

**Example:**

```
GET /api/v1/users/1
```

**Response — `200 OK`:**

```json
{
  "id": 1,
  "name": "Bhaskar Chand",
  "dob": "2000-05-15",
  "age": 26
}
```

**Error — `404 Not Found`:**

```json
{
  "error": "user not found"
}
```

**Error — `400 Bad Request` (invalid ID):**

```json
{
  "error": "invalid user ID"
}
```

---

### 3. Update User

**`PUT /api/v1/users/:id`**

**Example:**

```
PUT /api/v1/users/1
```

**Request Body:**

```json
{
  "name": "Bhaskar C.",
  "dob": "2000-05-15"
}
```

| Field  | Type   | Required | Validation                          |
| ------ | ------ | -------- | ----------------------------------- |
| `name` | string | No       | Min 1, Max 100 characters           |
| `dob`  | string | No       | Date format `YYYY-MM-DD`            |

**Response — `200 OK`:**

```json
{
  "id": 1,
  "name": "Bhaskar C.",
  "dob": "2000-05-15",
  "age": 26
}
```

**Error — `404 Not Found`:**

```json
{
  "error": "user not found"
}
```

---

### 4. Delete User

**`DELETE /api/v1/users/:id`**

**Example:**

```
DELETE /api/v1/users/1
```

**Response — `200 OK`:**

```json
{
  "message": "user deleted successfully"
}
```

**Error — `500 Internal Server Error`:**

```json
{
  "error": "could not delete user"
}
```

---

### 5. List Users (Paginated)

**`GET /api/v1/users/`**

**Query Parameters:**

| Parameter   | Type | Default | Description                      |
| ----------- | ---- | ------- | -------------------------------- |
| `page`      | int  | `1`     | Page number                      |
| `page_size` | int  | `10`    | Items per page (max `100`)       |

**Example:**

```
GET /api/v1/users/?page=1&page_size=5
```

**Response — `200 OK`:**

```json
{
  "current_page": 1,
  "total_pages": 3,
  "total_items": 12,
  "data": [
    {
      "id": 1,
      "name": "Bhaskar Chand",
      "dob": "2000-05-15",
      "age": 26
    },
    {
      "id": 2,
      "name": "Jane Doe",
      "dob": "1995-08-22",
      "age": 30
    }
  ]
}
```



---

## Regenerating SQLC Code

If you modify the SQL queries in `queries/`, regenerate the Go code:

```bash
sqlc generate
```
