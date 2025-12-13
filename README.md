# authenticator-go

Authenticator backend project written in Go.

## Requirements

- Go 1.21+
- PostgreSQL

## Setup

1. Clone the repository:
```bash
git clone https://github.com/hdelafuente/authenticator-go.git
cd authenticator-go
```

2. Install dependencies:
```bash
go mod download
```

3. Create the database and run the schema:
```bash
psql -d your_database -f schema.sql
```

4. Create a `.env` file with your database credentials:
```
DB_USER=your_user
DB_PASSWORD=your_password
DB_HOST=localhost
DB_PORT=5432
DB_NAME=your_database
DEBUG=1
```

5. Run the server:
```bash
go run main.go
```

The server will start on `http://localhost:8080`.

## API Endpoints

### Users

#### GET /users
Get all users.

**Response:**
```json
{
  "message": "Users retrieved",
  "code": 200,
  "data": [
    {
      "uuid": "2fcf48cb-0fda-4c73-ba19-06bcebbbd3e4",
      "name": "Test User",
      "email": "test@example.com",
      "created_at": "2025-12-12T20:54:08.881418Z",
      "updated_at": "2025-12-12T20:54:08.881418Z"
    }
  ]
}
```

#### POST /users
Create a new user.

**Request:**
```json
{
  "name": "Test User",
  "email": "test@example.com",
  "password": "mypassword123"
}
```

**Response:**
```json
{
  "message": "User created",
  "code": 201,
  "data": {
    "uuid": "2fcf48cb-0fda-4c73-ba19-06bcebbbd3e4",
    "name": "Test User",
    "email": "test@example.com",
    "created_at": "2025-12-12T20:54:08.881418Z",
    "updated_at": "2025-12-12T20:54:08.881418Z"
  }
}
```

### Auth

#### POST /login
Authenticate a user.

**Request:**
```json
{
  "email": "test@example.com",
  "password": "mypassword123"
}
```

**Response:**
```json
{
  "message": "Login successful",
  "code": 200,
  "data": {
    "uuid": "2fcf48cb-0fda-4c73-ba19-06bcebbbd3e4",
    "name": "Test User",
    "email": "test@example.com",
    "created_at": "2025-12-12T20:54:08.881418Z",
    "updated_at": "2025-12-12T20:54:08.881418Z"
  }
}
```

## Project Structure

```
├── main.go                 # Entry point and router
├── schema.sql              # Database schema
├── src/
│   ├── controllers/
│   │   ├── auth.go         # Login controller
│   │   └── users.go        # Users controllers
│   ├── db/
│   │   ├── db.go           # Database connection
│   │   └── models.go       # User model
│   └── shared/
│       ├── logger.go       # Error logging
│       └── types.go        # Request/Response types
```
