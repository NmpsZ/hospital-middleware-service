# Development Planning Documentation

## 1. Project Structure

```
hospital-middleware-service/
├── cmd/
│   ├── app/                        # Main API entry point (main.go)
│   └── hospital-a-mock/            # Mock HIS server for Hospital A (main.go)
├── internal/
│   ├── application/
│   │   ├── dto/                    # Data Transfer Objects
│   │   │   ├── staff_dto.go        #   CreateStaffRequest, LoginStaffRequest, StaffResponse
│   │   │   └── patient_dto.go      #   PatientSearchRequest
│   │   ├── port/                   # Port interfaces (Hexagonal Architecture)
│   │   │   └── his_client.go       #   HISClient interface
│   │   └── usecase/                # Application use cases
│   │       ├── staff/
│   │       │   ├── create_staff.go #   CreateStaffUseCase
│   │       │   ├── login_staff.go  #   LoginStaffUseCase
│   │       │   └── errors.go       #   ErrInvalidInput, ErrInvalidCredentials
│   │       └── patient/
│   │           └── search_patient.go # SearchPatientUseCase (fetch from HIS + local search)
│   ├── config/
│   │   └── config.go               # Load environment variables
│   ├── domain/
│   │   ├── entity/                 # Domain entities
│   │   │   ├── hospital.go         #   Hospital entity
│   │   │   ├── staff.go            #   Staff entity
│   │   │   └── patient.go          #   Patient entity + PatientSearchCriteria
│   │   ├── repository/             # Repository interfaces (contracts)
│   │   │   ├── hospital_repository.go
│   │   │   ├── staff_repository.go
│   │   │   └── patient_repository.go
│   │   └── service/                # Domain services
│   │       ├── hospital_service.go
│   │       ├── staff_service.go
│   │       └── patient_service.go
│   ├── infrastructure/
│   │   ├── database/
│   │   │   └── db_connect.go       # PostgreSQL connection, migration & seed (GORM)
│   │   ├── his/                    # External HIS client implementations
│   │   │   └── hospital_a_client.go #  HospitalAClient (HTTP client for Hospital A HIS)
│   │   └── persistence/            # Repository implementations (GORM)
│   │       ├── hospital_repository.go
│   │       ├── staff_repository.go
│   │       └── patient_repository.go
│   ├── interfaces/
│   │   └── http/
│   │       ├── router.go           # Gin router setup
│   │       ├── handler.go          # HTTP handlers (create staff, login, search patient)
│   │       ├── middleware.go        # JWT auth middleware
│   │       └── router_test.go      # Integration tests (7 test scenarios)
│   └── utils/
│       └── auth/
│           └── token.go            # JWT token manager (sign + verify)
├── docker-compose.yml              # Docker Compose (PostgreSQL, API, Nginx, Mock HIS)
├── Dockerfile                      # Multi-stage build
├── nginx.conf                      # Nginx reverse proxy configuration
├── .env.example                    # Environment variable template
├── hospital_diagram.drawio.png     # Database ER diagram
└── go.mod                          # Go module definition
```

### Architecture Pattern

The project follows **Clean Architecture** (also known as Hexagonal Architecture) with 4 clear layers:

1. **Domain Layer** (`internal/domain/`) — Core business entities and repository interfaces. No external dependencies.
2. **Application Layer** (`internal/application/`) — Use cases that orchestrate business logic. Depends only on the domain layer.
3. **Infrastructure Layer** (`internal/infrastructure/`) — Concrete implementations of repositories (GORM/PostgreSQL) and external HIS clients (HTTP).
4. **Interface Layer** (`internal/interfaces/`) — HTTP handlers, routes, and auth middleware (Gin framework).

**Dependency Flow:**

```
Interface → Application → Domain ← Infrastructure
```

---

## 2. API Specification

### 2.1 POST /staff/create

Create a new staff account for a specific hospital.

**Request Body:**

| Field      | Type   | Required | Description              |
|------------|--------|----------|--------------------------|
| username   | string | Yes      | Staff username            |
| password   | string | Yes      | Staff password            |
| hospital   | string | Yes      | Hospital code (e.g. "hospital-a") |

**Example Request:**

```json
{
  "username": "doctor1",
  "password": "secret123",
  "hospital": "hospital-a"
}
```

**Response:**

| Status Code | Description                               |
|-------------|-------------------------------------------|
| 201 Created | Staff created successfully                |
| 400 Bad Request | Missing required fields (username, password, or hospital) |
| 409 Conflict | Staff with this username already exists for this hospital |

**Example Response (201):**

```json
{
  "id": 1,
  "username": "doctor1",
  "hospital": "hospital-a"
}
```

---

### 2.2 POST /staff/login

Authenticate a staff member and receive a JWT access token.

**Request Body:**

| Field      | Type   | Required | Description              |
|------------|--------|----------|--------------------------|
| username   | string | Yes      | Staff username            |
| password   | string | Yes      | Staff password            |
| hospital   | string | Yes      | Hospital code             |

**Example Request:**

```json
{
  "username": "doctor1",
  "password": "secret123",
  "hospital": "hospital-a"
}
```

**Response:**

| Status Code | Description                           |
|-------------|---------------------------------------|
| 200 OK      | Login successful, returns JWT token   |
| 400 Bad Request | Missing required fields            |
| 401 Unauthorized | Invalid username or password      |

**Example Response (200):**

```json
{
  "message": "login_success",
  "token_type": "Bearer",
  "access_token": "eyJhbGciOiJIUzI1NiIs..."
}
```

---

### 2.3 POST /patient/search

Search for patients. Requires a valid JWT Bearer token. Results are automatically filtered by the hospital associated with the authenticated staff.

**Headers:**

| Header         | Value                      | Required |
|----------------|----------------------------|----------|
| Authorization  | Bearer \<access_token\>    | Yes      |
| Content-Type   | application/json           | Yes      |

**Request Body:**

| Field         | Type   | Required | Description                        |
|---------------|--------|----------|------------------------------------|
| national_id   | string | No       | Thai National ID (13 digits)       |
| passport_id   | string | No       | Passport number                    |
| first_name    | string | No       | First name (English)               |
| middle_name   | string | No       | Middle name (English)              |
| last_name     | string | No       | Last name (English)                |
| date_of_birth | string | No       | Date of birth (YYYY-MM-DD)         |
| phone_number  | string | No       | Phone number                       |
| email         | string | No       | Email address                      |

All fields are optional. When `national_id` or `passport_id` is provided, the middleware fetches patient data from the external Hospital Information System (HIS) and stores it in the local database before returning results.

**Example Request:**

```json
{
  "national_id": "1101700203451"
}
```

**Response:**

| Status Code | Description                              |
|-------------|------------------------------------------|
| 200 OK      | Array of matching patients               |
| 400 Bad Request | Invalid input                        |
| 401 Unauthorized | Missing or invalid Bearer token     |

**Example Response (200):**

```json
[
  {
    "national_id": "1101700203451",
    "passport_id": "",
    "first_name_th": "",
    "middle_name_th": "",
    "last_name_th": "",
    "first_name_en": "Somchai",
    "middle_name_en": "",
    "last_name_en": "Jaidee",
    "date_of_birth": "1985-03-12",
    "patient_hn": "HNA0001",
    "phone_number": "",
    "email": "somchai@example.com",
    "gender": "M"
  }
]
```

---

### 2.4 External APIs (HIS Integration)

The middleware integrates with external Hospital Information Systems (HIS) to fetch patient data when searching by `national_id` or `passport_id`. The following defines the expected interface for Hospital A's HIS API.

#### Hospital A API

**Route:** `GET https://hospital-a.api.co.th/patient/search/{id}`

**Request Parameters:**
- `id` (string): Can be either `national_id` or `passport_id`

**Response Body (JSON):**

| Field | Type | Description |
|-------|------|-------------|
| `first_name_th` | string | First name (Thai) |
| `middle_name_th`| string | Middle name (Thai) |
| `last_name_th`  | string | Last name (Thai) |
| `first_name_en` | string | First name (English) |
| `middle_name_en`| string | Middle name (English) |
| `last_name_en`  | string | Last name (English) |
| `date_of_birth` | string | Date of birth (YYYY-MM-DD) |
| `patient_hn`    | string | Hospital Number (HN) |
| `national_id`   | string | Thai National ID |
| `passport_id`   | string | Passport number |
| `phone_number`  | string | Phone number |
| `email`         | string | Email address |
| `gender`        | string | Gender (M, F) |

---

## 3. ER Diagram

![Database ER Diagram](../hospital_diagram.drawio.png)


### Relationships

- **hospitals → staff**: One hospital has many staff members. Staff username is unique per hospital (`UNIQUE INDEX: hospital_id, username`).
- **hospitals → patients**: One hospital has many patients. Patient HN (Hospital Number) is unique per hospital (`UNIQUE INDEX: hospital_id, patient_hn`).

### Key Constraints

| Table    | Constraint                                   | Description                              |
|----------|----------------------------------------------|------------------------------------------|
| hospitals | `UNIQUE(code)`                              | Each hospital has a unique code           |
| staff    | `UNIQUE(hospital_id, username)`              | Username unique within each hospital      |
| patients | `UNIQUE(hospital_id, patient_hn)`            | Patient HN unique within each hospital    |
| patients | `INDEX(hospital_id, national_id)`            | Fast lookup by national ID per hospital   |
| patients | `INDEX(hospital_id, passport_id)`            | Fast lookup by passport ID per hospital   |
| patients | `INDEX(hospital_id, first_name_en, last_name_en)` | Fast lookup by name per hospital    |

---

## 4. Multi-Tenant Data Isolation

The system enforces **data isolation by hospital** using the following mechanism:

1. Staff credentials are scoped by `(username, hospital_id)` — the same username can exist across different hospitals.
2. Upon login, the JWT token is signed with the hospital code embedded in the claims.
3. `POST /patient/search` extracts the hospital code from the JWT token (never from user input) and applies it to all database queries.
4. This ensures that staff from Hospital A can never see patient data belonging to Hospital B.

---

## 5. Docker Compose Architecture

```
                    ┌──────────────┐
    Client ────────►│    Nginx     │ :8080 (exposed)
                    │  (reverse    │
                    │   proxy)     │
                    └──────┬───────┘
                           │
                    ┌──────▼───────┐
                    │  Golang API  │ :8080 (internal)
                    │ (middleware)  │
                    └──┬───────┬───┘
                       │       │
              ┌────────▼──┐ ┌──▼───────────────┐
              │ PostgreSQL │ │ Hospital A Mock  │
              │   :5432    │ │   (HIS) :8081    │
              └────────────┘ └──────────────────┘
```

| Service           | Image / Build       | Port  | Description                                |
|-------------------|---------------------|-------|--------------------------------------------|
| postgres          | postgres:16-alpine  | 5432  | PostgreSQL database                        |
| api               | ./Dockerfile        | 8080  | Middleware API (Go)                        |
| hospital-a-mock   | ./Dockerfile        | 8081  | Mock Hospital A HIS server                 |
| nginx             | nginx:1.27-alpine   | 8080  | Reverse proxy (entry point for clients)    |
