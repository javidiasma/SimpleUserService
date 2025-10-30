# Simple RESTful User Management API

This project implements a simple **RESTful API** that allows basic user management operations. It provides endpoints to **list, add, retrieve, and delete users**.

Each user record contains the following properties:
- **ID** — Unique identifier for the user
- **NAME** — The user’s name
- **PHONE** — The user’s phone number (nullable)

---

## 🚀 Features

- Show the list of users
- Add a user to the list
- Get a user by ID from the list
- Delete a user by ID from the list

---

## 🛠️ Installation & Setup

Follow the steps below to set up and run the project using Docker:

```bash
# Start all services
docker-compose up -d

# Check running containers
docker ps

# Connect to PostgreSQL using the default database
docker exec -it postgres_db psql -U admin -d postgres

# Create the avaairport database
CREATE DATABASE avaairport;

# Connect to the avaairport database
\c avaairport

# Grant privileges to the admin user
GRANT ALL PRIVILEGES ON DATABASE avaairport TO admin;

# Check logs for the PostgreSQL container
docker-compose logs db

# Stop and remove containers
docker-compose down

# Optionally remove the volume to start fresh
docker volume rm avaairportproject_postgres_data

# Recreate and start containers
docker-compose up -d

```
---

## 📡 API Endpoints

After successfully running the project, you can interact with the API using tools like **Postman** or **curl**.

### 🔹 Get All Users
Retrieve the list of all users.

**Request:**
```bash
GET http://localhost:8080/users
```
**Response Example:**
```bash
[
  {
    "id": 1,
    "name": "asma javidi",
    "phone": "09123456789"
  },
  {
    "id": 2,
    "name": "ali zamani",
    "phone": null
  }
]
```

### 🔹 Add a New User
Add a new user to the database.

**Request:**
```bash
POST http://localhost:8080/users
```
**Request Body (JSON):**
```bash
{
  "name": "asma javidi",
  "phone": "09123456789"
}

```
**Response Example:**
```bash
{
  "id": 3,
  "name": "asma javidi",
  "phone": "09123456789",
  "message": "User created successfully"
}

```

### 🔹 Get a User by ID
Retrieve a user’s details using their ID.

**Request:**
```bash
GET http://localhost:8080/users/{id}
```
**Response Example:**
```bash
{
  "id": 1,
  "name": "asma javidi",
  "phone": "09123456789",
}
```

### 🔹 Delete a User by ID
Remove a user from the database using their ID.

**Request:**
```bash
DELETE http://localhost:8080/users/{id}
```
**Response Example:**
```bash
{
  "message": "User deleted successfully."
}

```

