# Hospital Middleware Service

A multi-tenant middleware API built with Go that enables hospital staff to register, authenticate, and search patient records across hospital information systems (HIS). Each hospital's data is isolated — staff can only access patients belonging to their own hospital.

## Tech Stack

| Component   | Technology         |
|-------------|--------------------|
| Language    | Go 1.24            |
| Framework   | Gin                |
| Database    | PostgreSQL 16      |
| Reverse Proxy | Nginx 1.27       |
| Container   | Docker Compose     |
| ORM         | GORM               |

## Project Structure

```
hospital-middleware-service/
├── cmd/
│   ├── app/                    # Main API entry point
│   └── hospital-a-mock/        # Mock HIS server for Hospital A
├── internal/
│   ├── application/
│   │   ├── dto/                # Request/Response data transfer objects
│   │   ├── port/               # HIS client interface (port)
│   │   └── usecase/            # Business use cases (staff, patient)
│   ├── config/                 # Environment configuration
│   ├── domain/
│   │   ├── entity/             # Core entities (Hospital, Staff, Patient)
│   │   ├── repository/         # Repository interfaces
│   │   └── service/            # Domain services
│   ├── infrastructure/
│   │   ├── database/           # Database connection, migration & seed
│   │   ├── his/                # HIS client implementations
│   │   └── persistence/        # Repository implementations (GORM)
│   ├── interfaces/
│   │   └── http/               # Gin handlers, router, middleware
│   └── utils/
│       └── auth/               # JWT token manager
├── docker-compose.yml
├── Dockerfile
├── nginx.conf
├── .env.example
├── hospital_diagram.drawio.png # Database ER diagram
└── docs/
    └── development-plan.md     # Project Structure, API Spec, ER Diagram
```

## Getting Started

### Prerequisites

- Go 1.24+
- Docker & Docker Compose
- PostgreSQL (or use Docker)

### Run with Docker Compose

```bash
docker compose up --build
```

This starts 4 services:

| Service          | URL                     | Description                      |
|------------------|-------------------------|----------------------------------|
| Nginx            | http://localhost:8080    | Reverse proxy (entry point)      |
| Middleware API   | (internal :8080)        | Go API server                    |
| Hospital A Mock  | http://localhost:8081    | Mock HIS for Hospital A          |
| PostgreSQL       | localhost:5432           | Database                         |

### Run Locally (Development)

1. Copy and configure environment variables:
   ```bash
   cp .env.example .env
   ```

2. Start PostgreSQL (via Docker or local installation)

3. Run the mock HIS server:
   ```bash
   go run cmd/hospital-a-mock/main.go
   ```

4. Run the middleware API:
   ```bash
   go run cmd/app/main.go
   ```

## API Endpoints

### POST /staff/create

Create a new staff account.

**Request:**
```json
{
  "username": "doctor1",
  "password": "secret123",
  "hospital": "hospital-a"
}
```

**Responses:**
| Status | Description |
|--------|-------------|
| 201    | Staff created successfully |
| 400    | Invalid input (missing fields) |
| 409    | Staff already exists for this hospital |

---

### POST /staff/login

Authenticate and receive a JWT token.

**Request:**
```json
{
  "username": "doctor1",
  "password": "secret123",
  "hospital": "hospital-a"
}
```

**Responses:**
| Status | Description |
|--------|-------------|
| 200    | Returns `{ "message": "login_success", "token_type": "Bearer", "access_token": "..." }` |
| 400    | Invalid input (missing fields) |
| 401    | Invalid credentials |

---

### POST /patient/search

Search for patients (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Request:**
```json
{
  "national_id": "1101700203451",
  "passport_id": "",
  "first_name": "",
  "middle_name": "",
  "last_name": "",
  "date_of_birth": "",
  "phone_number": "",
  "email": ""
}
```

All search fields are optional. If `national_id` or `passport_id` is provided, the middleware fetches the patient from the external HIS and stores it locally. Results are always filtered by the staff's hospital (from the JWT token).

**Responses:**
| Status | Description |
|--------|-------------|
| 200    | Array of matching patients |
| 400    | Invalid input |
| 401    | Missing or invalid token |

---

### External Integration (Hospital A HIS API)

The middleware acts as a client to the external Hospital Information System (HIS).

**Route:** `GET https://hospital-a.api.co.th/patient/search/{id}`
- **Path Param:** `id` (string) - Can be either `national_id` or `passport_id`

**Expected Response (JSON):**
```json
{
  "first_name_th": "...",
  "middle_name_th": "...",
  "last_name_th": "...",
  "first_name_en": "...",
  "middle_name_en": "...",
  "last_name_en": "...",
  "date_of_birth": "YYYY-MM-DD",
  "patient_hn": "...",
  "national_id": "...",
  "passport_id": "...",
  "phone_number": "...",
  "email": "...",
  "gender": "M" 
}
```

## Architecture

The project follows **Clean Architecture** principles with clear separation of layers:

```
HTTP Request → Router → Middleware (Auth) → Handler → UseCase → Domain Service → Repository → Database
                                                        ↓
                                                   HIS Client → External Hospital API
```

- **Domain Layer**: Entities and repository interfaces (no external dependencies)
- **Application Layer**: Use cases that orchestrate business logic
- **Infrastructure Layer**: Database connection, migration, seed, and HIS client implementations
- **Interface Layer**: HTTP handlers and middleware

## Database Schema

![Database ER Diagram](hospital_diagram.drawio.png)

All tables include `created_at`, `updated_at`, and `deleted_at` (soft delete) columns. The database is automatically migrated and seeded on startup via `db_connect.go`.

## Multi-Tenant Data Isolation

Staff credentials are scoped by `(username, hospital)`. The JWT token contains the hospital code. `POST /patient/search` reads the hospital from the token (never from user input) and applies it to all database queries, ensuring staff can only see patients from their own hospital.

## Testing

Run all unit tests:

```bash
go test ./internal/interfaces/http -v -cover
```

Test coverage: **~83%** of statements in the API layer.

### Test Scenarios

| Test | Type | Description |
|------|------|-------------|
| TestStaffCreateAndLogin | ✅ Positive | Create staff and login successfully |
| TestStaffCreateDuplicate | ❌ Negative | Duplicate staff returns 409 Conflict |
| TestLoginRejectsWrongPassword | ❌ Negative | Wrong password returns 401 |
| TestPatientSearchRequiresAuth | ❌ Negative | Missing token returns 401 |
| TestPatientSearchFetchesFromHISAndFiltersHospital | ✅ Positive + ❌ Negative | Fetch from HIS works + cross-hospital isolation |
| TestHandlersBadJSON | ❌ Negative | Malformed JSON returns 400 |
| TestHandlersInvalidInput | ❌ Negative | Empty fields return 400 |

## Documentation

See [docs/development-plan.md](docs/development-plan.md) for:
- Project Structure
- API Specification
- ER Diagram
