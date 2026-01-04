# Djentlemen Guitars API

## Description

This is the backend API service for Djentlemen Guitars.  
Djentlemen Guitars is a web app for booking guitar lessons.

The API has routes for creating users, logging them in, fetching their lessons, and allowing them to book lessons.  
It also allows teachers to create accounts, log in, and view their lessons.

The api should be used with the [frontend application](https://github.com/sshaheen/djentlemen-guitars-frontend)

## Motivation

I built this project for the Boot.dev backend developer course.  
My goal was to build a guitar lesson scheduling app that allowed students to book lessons with teachers.

## Tech Stack

- Language: Go
- HTTP: `net/http`
- Database: PostgreSQL
- Migrations: [goose](https://github.com/pressly/goose)
- Query generation: [sqlc](https://sqlc.dev/)
- Auth: JSON Web Tokens (JWT)

## Features

- Student registration and login
- Teacher registration and login
- JWT-based authentication
- Students can book lessons with teachers
- Students can view all their lessons
- Teachers can view all their lessons
- Role-based access (student vs teacher)

## Quick Start
- Clone the repository
- Set up the DB
- Clone the frontend
- Set up the env variables
- Run the backend and frontend
- Test the app by creating students and teachers and booking lessons

## Usage

### Prerequisites

- Go 1.xx or later
- PostgreSQL 13+ installed and running locally
  - You should have:
    - A Postgres user (e.g. `postgres` or your OS user)
    - Permission to create databases
  - Example: you can run `psql -U postgres` successfully
- `goose` (for migrations)
- `sqlc` (for query generation)

### 1. Clone the repository

```bash
git clone <repo-url>
cd djentlemen-guitars-api
go mod download
```

### 2. Create the local database

From a terminal with access to `psql`:

```bash
createdb djentlemen_guitars
# or, if needed:
# createdb -U postgres djentlemen_guitars
```

### 3. Create the .env file

Create a .env file with the following data

```
DB_URL=<your_db_url>
SECRET=<your_secret> (you can use openssl to generate this)
```

### 4. Run goose migrations in /sql/schema

From the project root, with DB_URL set in your environment:

```bash
goose -dir sql/schema postgres "$DB_URL" up
```

### 5. Generate SQL go code in project root

```bash
sqlc generate
```

### 6. Build and Run project

```bash
go build -o out && ./out
```

## Contributing
Feel free to clone the backend and frontend and test it as you like.  
If you find any bugs please report them. I encourage you to take a crack at fixing them if you'd like!
