# Time Tracker Service

Track how long users spend on tasks.

## Overview

The Time Tracker REST API lets you:
- Create, update, retrieve, and delete users
- Create tasks for users
- Track time spent on tasks
- Retrieve task completion statistics

## Behavior

### Tasks
- The service lists only **completed** tasks with both a start and an end time
- Task durations use the format "Xd XXh XXm" (days, hours, and minutes)
- If you omit the start time when creating a task, the service sets it automatically
- A task can be completed only once
- Timestamps must use RFC 3339, for example "2020-12-10T15:30:00.000+03:00"

### Users
- Each user has a unique passport number
- The user list supports pagination through the Limit and Offset parameters
- You can filter users by any field

## API Endpoints

### Health Check
GET /health
Check whether the service is running

### Users
GET /users - List users with optional filters
GET /users/:id - Retrieve a user by ID
POST /users - Create a user
PUT /users/:id - Update a user
DELETE /users/:id - Delete a user

### Tasks
GET /tasks - List completed tasks
POST /tasks - Create a task
PUT /tasks/:id - Complete a task
DELETE /tasks/:id - Delete a task

## Request Examples

### Create a Task
POST /tasks
{
    "name": "New task",
    "start_time": "2020-12-10T15:30:00.000+03:00",
    "user_id": 1
}

### List a User's Tasks
GET /tasks?user_id=1&start_time=2024-03-01T00:00:00Z&end_time=2024-03-31T23:59:59Z

### Create a User
POST /users
{
    "passport_number": "1234 567890",
    "name": "Ivan",
    "patronymic": "Ivanovich",
    "surname": "Ivanov",
    "addr": "1 Primernaya Street, Moscow"
}

## Configuration

Configure the service through environment variables in the .env file.

## Database

The service uses PostgreSQL. The schema contains two tables.

### users Table
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    passport_number VARCHAR(11) NOT NULL,
    name VARCHAR(255) NOT NULL,
    patronymic VARCHAR(255) NOT NULL,
    addr VARCHAR(255) NOT NULL,
    surname VARCHAR(255) NOT NULL
);

### tasks Table
CREATE TABLE tasks (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL,
    name VARCHAR(255) NOT NULL,
    start_time TIMESTAMP WITH TIME ZONE,
    end_time TIMESTAMP WITH TIME ZONE,
    FOREIGN KEY (user_id) REFERENCES users(id)
);

## Running the Service

1. Clone the repository
git clone <repository-url>

2. Create the .env file

3. Download the dependencies
go mod download

4. Start PostgreSQL

5. Create the database
CREATE DATABASE timeDB;

6. Run the application
go run cmd/main.go

## Swagger Documentation

Swagger UI is available at http://localhost:8080/swagger/index.html

Regenerate the documentation with the following command.
swag init -g cmd/main.go -o ./docs

## Main Dependencies

- Go 1.15+
- PostgreSQL
- gin-gonic/gin (web framework)
- swaggo/swag (API documentation)
- jmoiron/sqlx (database access)
- golang-migrate/migrate (database migrations)
