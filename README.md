# TaskFlow - Full-Stack Task Management Application

A full-stack task management application built for the Full-Stack Developer Assessment. The application allows users to securely sign up, log in, create tasks, update tasks, mark tasks as completed, delete tasks, search/filter/sort tasks, and manage their own task dashboard.

## Tech Stack

### Frontend

* Next.js
* React.js
* Tailwind CSS
* React Hook Form
* Zod Validation
* Axios
* Lucide React Icons

### Backend

* Go
* Gin Framework
* GORM ORM
* PostgreSQL
* JWT Authentication
* HTTP-only Cookie Auth
* bcrypt Password Hashing

### Database

* PostgreSQL

## Features

### Authentication

* User signup
* User login
* JWT-based authentication
* HTTP-only cookie storage
* Password hashing using bcrypt
* Auth persistence after page refresh
* Protected task routes
* Users can only access their own tasks

### Task Management

* Create task
* View task list
* View single task
* Update task
* Delete task
* Mark task as completed
* Activity log generation for task events

### Search, Filter, Sort, Pagination

* Search tasks by title
* Filter tasks by status
* Sort tasks by created date
* Sort tasks by due date
* Sort tasks by priority
* Pagination support
* Search, filter, sort, and pagination work together

### UI States

* Loading states
* Empty states
* Error states
* Responsive layout for mobile and desktop

## Project Structure

```txt
rival-task-management-app
├── backend
│   ├── cmd
│   │   └── server
│   │       └── main.go
│   ├── internal
│   │   ├── config
│   │   ├── database
│   │   ├── handlers
│   │   ├── middleware
│   │   ├── models
│   │   ├── routes
│   │   └── utils
│   ├── tests
│   │   └── api_test.go
│   ├── .env.example
│   ├── go.mod
│   └── go.sum
│
├── frontend
│   ├── app
│   ├── components
│   ├── constants
│   ├── lib
│   ├── validations
│   ├── .env.example
│   └── package.json
│
└── README.md
```

## Backend Setup

### 1. Go to backend folder

```bash
cd backend
```

### 2. Install Go dependencies

```bash
go mod tidy
```

### 3. Create PostgreSQL databases

Create two PostgreSQL databases:

```sql
CREATE DATABASE task_management_db;
CREATE DATABASE task_management_test_db;
```

### 4. Create `.env` file

Create a `.env` file inside the `backend` folder using `.env.example`.

```env
APP_ENV=development
PORT=8080
CLIENT_URL=http://localhost:3000
JWT_SECRET=your_secret_key
JWT_EXPIRES_IN=7d
DATABASE_URL=postgres://postgres:your_password@localhost:5432/task_management_db?sslmode=disable
TEST_DATABASE_URL=postgres://postgres:your_password@localhost:5432/task_management_test_db?sslmode=disable
```

### 5. Run backend server

```bash
go run cmd/server/main.go
```

Backend will run on:

```txt
http://localhost:8080
```

Health check endpoint:

```txt
GET http://localhost:8080/api/health
```

## Frontend Setup

### 1. Go to frontend folder

```bash
cd frontend
```

### 2. Install dependencies

```bash
npm install
```

### 3. Create `.env.local`

Create `.env.local` inside the `frontend` folder.

```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api
```

### 4. Run frontend server

```bash
npm run dev
```

Frontend will run on:

```txt
http://localhost:3000
```

## API Endpoints

### Health

```txt
GET /api/health
```

### Authentication

```txt
POST /api/auth/signup
POST /api/auth/login
POST /api/auth/logout
GET  /api/auth/me
```

### Tasks

```txt
POST   /api/tasks
GET    /api/tasks
GET    /api/tasks/:id
PATCH  /api/tasks/:id
DELETE /api/tasks/:id
PATCH  /api/tasks/:id/complete
GET    /api/tasks/:id/activity
```

## Task Query Parameters

The task list API supports search, filter, sort, and pagination.

```txt
GET /api/tasks?page=1&limit=5&search=api&status=TODO&sortBy=dueDate&order=asc
```

Supported query parameters:

```txt
page
limit
search
status
sortBy
order
```

Supported status values:

```txt
TODO
IN_PROGRESS
COMPLETED
```

Supported sortBy values:

```txt
createdAt
dueDate
priority
```

Supported order values:

```txt
asc
desc
```

## Running Tests

Backend tests are written using Go testing and httptest.

Run tests from the backend folder:

```bash
go test ./...
```

Test coverage includes:

```txt
Health check API
Signup, login, and current user API
Protected task CRUD flow
Unauthorized protected route access
```

Expected result:

```txt
ok rival-task-management-backend/tests
```

## Environment Variables

### Backend `.env.example`

```env
APP_ENV=development
PORT=8080
CLIENT_URL=http://localhost:3000
JWT_SECRET=your_jwt_secret
JWT_EXPIRES_IN=7d
DATABASE_URL=postgres://postgres:your_password@localhost:5432/task_management_db?sslmode=disable
TEST_DATABASE_URL=postgres://postgres:your_password@localhost:5432/task_management_test_db?sslmode=disable
```

### Frontend `.env.example`

```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api
```

## Completed Requirements

```txt
Next.js frontend
PostgreSQL database
Go + Gin backend
Task CRUD APIs
Input validation
Proper HTTP status codes
Consistent error responses
JWT authentication
Password hashing
Protected routes
User-specific task ownership
Frontend auth persistence
Task list with filtering and pagination
Create/edit task forms
Mark complete and delete task from UI
Loading, empty, and error states
Responsive UI
Search by title
Sort by due date, priority, and created date
At least 3 meaningful tests
Clear setup instructions
```

## Bonus Features Implemented

```txt
Activity logs for task events
```

## Author

Akshay Chavan
