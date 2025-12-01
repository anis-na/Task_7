# Task Management REST API Documentation

## Overview

A secure Task Management REST API built in Go using the Gin framework with MongoDB for persistent data storage and JWT-based authentication. This API demonstrates RESTful principles, CRUD operations, database integration, user authentication, and role-based access control.

## Features

- User registration and authentication
- JWT-based authorization
- Role-based access control (Admin and Regular Users)
- Create, update, and delete tasks (Admin only)
- View all tasks and specific tasks by ID (All authenticated users)
- User promotion to admin role (Admin only)
- Persistent data storage with MongoDB
- Secure password hashing with bcrypt
- Proper error handling and HTTP status codes

## Project Structure

**task_manager**/

- ├── *main.go*
- ├── **controllers**/
- │   └── *task_controller.go*
- ├── **models**/
- │   ├── *task.go*
- │   └── *user.go*
- ├── **data**/
- │   ├── *task_service.go*
- │   └── *user_service.go*
- ├── **middleware**/
- │   └── *auth_middleware.go*
- ├── **router**/
- │   └── *router.go*
- ├── **docs**/
- │   └── *api_documentation.md*
- └── *go.mod*

## File Descriptions

| File | Purpose |
|------|---------|
| `main.go` | Entry point of the application |
| `controllers/task_controller.go` | Handles HTTP requests and responses for tasks and users |
| `models/task.go` | Defines the Task data structure |
| `models/user.go` | Defines the User data structure |
| `data/task_service.go` | Contains business logic and MongoDB operations for tasks |
| `data/user_service.go` | Contains business logic, MongoDB operations, and authentication logic for users |
| `middleware/auth_middleware.go` | Implements JWT validation and role-based authorization middleware |
| `router/router.go` | Sets up API routes, applies middleware, and configures the Gin router |
| `go.mod` | Module and dependencies definition |

## Prerequisites

- Go 1.16 or higher
- MongoDB instance (local or cloud)
- MongoDB Go Driver (`go.mongodb.org/mongo-driver`)
- JWT library (`github.com/dgrijalva/jwt-go`)
- Bcrypt library (`golang.org/x/crypto/bcrypt`)
- Gin framework (`github.com/gin-gonic/gin`)

## MongoDB Configuration

The API connects to MongoDB using the following default configuration:

- **MongoDB URI:** `mongodb://localhost:27017`
- **Task Database:** `TaskManagerMongodb`
- **User Database:** `users`
- **Task Collection:** `Tasks`
- **User Collection:** `users`

To modify the connection settings, update the connection URI in `data/task_service.go` and `data/user_service.go`.

## Installation

1. Clone the repository
2. Install dependencies:

    ```bash
    go mod download
    ```

3. Ensure MongoDB is running on `localhost:27017` (or update the connection string)
4. Run the application:

    ```bash
    go run main.go
    ```

## Authentication & Authorization

### User Roles

- **Admin**: Can create, update, delete tasks, view all tasks, and promote other users to admin
- **Regular User**: Can only view all tasks and view specific tasks by ID

### First User

The first user registered in the system is automatically assigned the admin role.

### JWT Token

Upon successful login, users receive a JWT token that must be included in the `Authorization` header for protected routes:

``
Authorization: Bearer <your_jwt_token>
``

**Token Claims:**

- `user_id`: User's MongoDB ObjectID
- `username`: User's username
- `isAdmin`: Boolean indicating admin status
- `exp`: Token expiration time (72 hours from creation)

## API Endpoints

### Public Endpoints (No Authentication Required)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/register` | Create a new user account |
| POST | `/login` | Authenticate user and receive JWT token |

### Protected Endpoints (Authentication Required)

#### Task Endpoints - Regular Users & Admins

| Method | Endpoint | Description | Required Role |
|--------|----------|-------------|---------------|
| GET | `/tasks` | Get all tasks | User or Admin |
| GET | `/tasks/:id` | Get a specific task by ID | User or Admin |

#### Task Endpoints - Admins Only

| Method | Endpoint | Description | Required Role |
|--------|----------|-------------|---------------|
| POST | `/tasks` | Create a new task | Admin |
| PUT | `/tasks/:id` | Update an existing task | Admin |
| DELETE | `/tasks/:id` | Delete a task | Admin |

#### User Management Endpoints - Admins Only

| Method | Endpoint | Description | Required Role |
|--------|----------|-------------|---------------|
| PUT | `/users/:username` | Promote a user to admin | Admin |

## HTTP Status Codes

| Status Code | Description |
|-------------|-------------|
| 200 OK | Request successful |
| 201 Created | Resource created successfully |
| 400 Bad Request | Invalid request body or malformed JSON |
| 401 Unauthorized | Missing, invalid, or expired JWT token |
| 403 Forbidden | User does not have permission (not an admin) |
| 404 Not Found | Task or user not found |
| 500 Internal Server Error | Database or server error |

## Security Features

### Password Security

- Passwords are hashed using bcrypt with default cost factor
- Plain text passwords are never stored in the database
- Password hashes are never exposed in API responses

### JWT Security

- Tokens are signed using HMAC-SHA256
- Tokens expire after 72 hours
- Tokens include user role information for authorization
- Token signature is validated on every protected request

### Authorization Middleware

- `UserAuthMiddleWare`: Validates JWT token for authenticated users
- `AdminAuthMiddleWare`: Validates JWT token and checks admin role
- Middleware prevents unauthorized access to protected routes

## API Documentation

**View Postman collection:** [view](https://khiarinassimanis82-7402193.postman.co/workspace/Khiari-Anis's-Workspace~b76a203e-0942-4372-888a-d13598e4ddfb/collection/49901107-31684c80-f0ba-4a51-b2d0-8072bb6f9ef7?action=share&creator=49901107)

## Troubleshooting

- **Connection Error:** Ensure MongoDB is running on `localhost:27017`
- **Database Not Found:** The databases and collections are created automatically on first insert
- **401 Unauthorized:** Check that your JWT token is valid and included in the Authorization header with "Bearer " prefix
- **403 Forbidden:** Ensure your user has admin privileges for admin-only endpoints
- **Invalid JWT:** Token may be expired (72 hours validity) - login again to get a new token
