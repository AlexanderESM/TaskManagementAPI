package docs

import "github.com/swaggo/swag"

const docTemplate = `{
  "swagger": "2.0",
  "info": {
    "title": "Task Management API",
    "version": "1.0",
    "description": "Collaborative task management backend with JWT auth, projects, tasks, comments, notifications, workers, and Redis-backed middleware."
  },
  "basePath": "{{.BasePath}}",
  "schemes": ["http", "https"],
  "securityDefinitions": {
    "BearerAuth": {
      "type": "apiKey",
      "name": "Authorization",
      "in": "header",
      "description": "Use Bearer <access_token>"
    }
  },
  "definitions": {
    "ErrorResponse": {
      "type": "object",
      "properties": {
        "error": {
          "type": "object",
          "properties": {
            "code": { "type": "string" },
            "message": { "type": "string" },
            "details": {}
          }
        }
      }
    },
    "TokenPair": {
      "type": "object",
      "properties": {
        "access_token": { "type": "string" },
        "refresh_token": { "type": "string" },
        "access_expires_at": { "type": "string", "format": "date-time" },
        "refresh_expires_at": { "type": "string", "format": "date-time" }
      }
    },
    "User": {
      "type": "object",
      "properties": {
        "id": { "type": "string" },
        "email": { "type": "string" },
        "name": { "type": "string" },
        "created_at": { "type": "string", "format": "date-time" },
        "updated_at": { "type": "string", "format": "date-time" }
      }
    },
    "Project": {
      "type": "object",
      "properties": {
        "id": { "type": "string" },
        "name": { "type": "string" },
        "description": { "type": "string" },
        "owner_id": { "type": "string" },
        "created_at": { "type": "string", "format": "date-time" },
        "updated_at": { "type": "string", "format": "date-time" }
      }
    },
    "ProjectMember": {
      "type": "object",
      "properties": {
        "project_id": { "type": "string" },
        "user_id": { "type": "string" },
        "role": { "type": "string", "enum": ["owner", "admin", "member", "viewer"] },
        "created_at": { "type": "string", "format": "date-time" }
      }
    },
    "Task": {
      "type": "object",
      "properties": {
        "id": { "type": "string" },
        "project_id": { "type": "string" },
        "title": { "type": "string" },
        "description": { "type": "string" },
        "status": { "type": "string", "enum": ["todo", "in_progress", "review", "done", "archived"] },
        "priority": { "type": "string", "enum": ["low", "medium", "high", "critical"] },
        "assignee_id": { "type": "string" },
        "created_by": { "type": "string" },
        "due_date": { "type": "string", "format": "date-time" },
        "created_at": { "type": "string", "format": "date-time" },
        "updated_at": { "type": "string", "format": "date-time" }
      }
    },
    "Comment": {
      "type": "object",
      "properties": {
        "id": { "type": "string" },
        "task_id": { "type": "string" },
        "author_id": { "type": "string" },
        "content": { "type": "string" },
        "created_at": { "type": "string", "format": "date-time" },
        "updated_at": { "type": "string", "format": "date-time" }
      }
    },
    "Notification": {
      "type": "object",
      "properties": {
        "id": { "type": "string" },
        "user_id": { "type": "string" },
        "type": { "type": "string" },
        "title": { "type": "string" },
        "message": { "type": "string" },
        "is_read": { "type": "boolean" },
        "created_at": { "type": "string", "format": "date-time" }
      }
    },
    "RegisterRequest": {
      "type": "object",
      "required": ["email", "name", "password"],
      "properties": {
        "email": { "type": "string", "example": "test@example.com" },
        "name": { "type": "string", "example": "Test User" },
        "password": { "type": "string", "example": "secret123" }
      }
    },
    "LoginRequest": {
      "type": "object",
      "required": ["email", "password"],
      "properties": {
        "email": { "type": "string", "example": "test@example.com" },
        "password": { "type": "string", "example": "secret123" }
      }
    },
    "RefreshRequest": {
      "type": "object",
      "required": ["refresh_token"],
      "properties": {
        "refresh_token": { "type": "string" }
      }
    },
    "CreateProjectRequest": {
      "type": "object",
      "required": ["name"],
      "properties": {
        "name": { "type": "string", "example": "Demo Project" },
        "description": { "type": "string", "example": "First team project" }
      }
    },
    "AddMemberRequest": {
      "type": "object",
      "required": ["user_id", "role"],
      "properties": {
        "user_id": { "type": "string" },
        "role": { "type": "string", "enum": ["admin", "member", "viewer"] }
      }
    },
    "CreateTaskRequest": {
      "type": "object",
      "required": ["title"],
      "properties": {
        "title": { "type": "string", "example": "Implement JWT auth" },
        "description": { "type": "string", "example": "Access and refresh tokens" },
        "status": { "type": "string", "enum": ["todo", "in_progress", "review", "done", "archived"] },
        "priority": { "type": "string", "enum": ["low", "medium", "high", "critical"] },
        "assignee_id": { "type": "string" },
        "due_date": { "type": "string", "format": "date-time" }
      }
    },
    "UpdateTaskRequest": {
      "type": "object",
      "properties": {
        "title": { "type": "string" },
        "description": { "type": "string" },
        "status": { "type": "string", "enum": ["todo", "in_progress", "review", "done", "archived"] },
        "priority": { "type": "string", "enum": ["low", "medium", "high", "critical"] },
        "assignee_id": { "type": "string" },
        "due_date": { "type": "string", "format": "date-time" }
      }
    },
    "CreateCommentRequest": {
      "type": "object",
      "required": ["content"],
      "properties": {
        "content": { "type": "string", "example": "Looks good, but needs tests." }
      }
    }
  },
  "paths": {
    "/health": {
      "get": {
        "tags": ["system"],
        "produces": ["application/json"],
        "responses": {
          "200": {
            "description": "Service is healthy"
          }
        }
      }
    },
    "/auth/register": {
      "post": {
        "tags": ["auth"],
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "parameters": [
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/RegisterRequest" } }
        ],
        "responses": {
          "201": { "description": "User registered" },
          "400": { "$ref": "#/definitions/ErrorResponse" },
          "409": { "$ref": "#/definitions/ErrorResponse" }
        }
      }
    },
    "/auth/login": {
      "post": {
        "tags": ["auth"],
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "parameters": [
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/LoginRequest" } }
        ],
        "responses": {
          "200": { "description": "Login successful" },
          "400": { "$ref": "#/definitions/ErrorResponse" },
          "401": { "$ref": "#/definitions/ErrorResponse" }
        }
      }
    },
    "/auth/refresh": {
      "post": {
        "tags": ["auth"],
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "parameters": [
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/RefreshRequest" } }
        ],
        "responses": {
          "200": { "description": "Token refreshed" },
          "400": { "$ref": "#/definitions/ErrorResponse" },
          "401": { "$ref": "#/definitions/ErrorResponse" }
        }
      }
    },
    "/auth/logout": {
      "post": {
        "tags": ["auth"],
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "parameters": [
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/RefreshRequest" } }
        ],
        "responses": {
          "200": { "description": "Logged out" },
          "400": { "$ref": "#/definitions/ErrorResponse" }
        }
      }
    },
    "/users/me": {
      "get": {
        "tags": ["users"],
        "security": [{ "BearerAuth": [] }],
        "produces": ["application/json"],
        "responses": {
          "200": { "description": "Current user", "schema": { "$ref": "#/definitions/User" } },
          "401": { "$ref": "#/definitions/ErrorResponse" }
        }
      }
    },
    "/projects": {
      "get": {
        "tags": ["projects"],
        "security": [{ "BearerAuth": [] }],
        "produces": ["application/json"],
        "responses": {
          "200": { "description": "Project list" },
          "401": { "$ref": "#/definitions/ErrorResponse" }
        }
      },
      "post": {
        "tags": ["projects"],
        "security": [{ "BearerAuth": [] }],
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "parameters": [
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/CreateProjectRequest" } }
        ],
        "responses": {
          "201": { "description": "Project created", "schema": { "$ref": "#/definitions/Project" } },
          "400": { "$ref": "#/definitions/ErrorResponse" },
          "401": { "$ref": "#/definitions/ErrorResponse" }
        }
      }
    },
    "/projects/{project_id}": {
      "get": {
        "tags": ["projects"],
        "security": [{ "BearerAuth": [] }],
        "produces": ["application/json"],
        "parameters": [
          { "in": "path", "name": "project_id", "required": true, "type": "string" }
        ],
        "responses": {
          "200": { "description": "Project", "schema": { "$ref": "#/definitions/Project" } },
          "403": { "$ref": "#/definitions/ErrorResponse" },
          "404": { "$ref": "#/definitions/ErrorResponse" }
        }
      }
    },
    "/projects/{project_id}/members": {
      "get": {
        "tags": ["projects"],
        "security": [{ "BearerAuth": [] }],
        "produces": ["application/json"],
        "parameters": [
          { "in": "path", "name": "project_id", "required": true, "type": "string" }
        ],
        "responses": {
          "200": { "description": "Project members" }
        }
      },
      "post": {
        "tags": ["projects"],
        "security": [{ "BearerAuth": [] }],
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "parameters": [
          { "in": "path", "name": "project_id", "required": true, "type": "string" },
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/AddMemberRequest" } }
        ],
        "responses": {
          "200": { "description": "Member added" },
          "400": { "$ref": "#/definitions/ErrorResponse" },
          "403": { "$ref": "#/definitions/ErrorResponse" }
        }
      }
    },
    "/projects/{project_id}/tasks": {
      "get": {
        "tags": ["tasks"],
        "security": [{ "BearerAuth": [] }],
        "produces": ["application/json"],
        "parameters": [
          { "in": "path", "name": "project_id", "required": true, "type": "string" },
          { "in": "query", "name": "status", "type": "string", "enum": ["todo", "in_progress", "review", "done", "archived"] },
          { "in": "query", "name": "priority", "type": "string", "enum": ["low", "medium", "high", "critical"] },
          { "in": "query", "name": "assignee_id", "type": "string" },
          { "in": "query", "name": "created_by", "type": "string" },
          { "in": "query", "name": "due_before", "type": "string" },
          { "in": "query", "name": "due_after", "type": "string" },
          { "in": "query", "name": "search", "type": "string" },
          { "in": "query", "name": "page", "type": "integer" },
          { "in": "query", "name": "limit", "type": "integer" },
          { "in": "query", "name": "sort", "type": "string" }
        ],
        "responses": {
          "200": { "description": "Task list" },
          "400": { "$ref": "#/definitions/ErrorResponse" },
          "403": { "$ref": "#/definitions/ErrorResponse" }
        }
      },
      "post": {
        "tags": ["tasks"],
        "security": [{ "BearerAuth": [] }],
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "parameters": [
          { "in": "path", "name": "project_id", "required": true, "type": "string" },
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/CreateTaskRequest" } }
        ],
        "responses": {
          "201": { "description": "Task created", "schema": { "$ref": "#/definitions/Task" } },
          "400": { "$ref": "#/definitions/ErrorResponse" },
          "403": { "$ref": "#/definitions/ErrorResponse" }
        }
      }
    },
    "/projects/{project_id}/tasks/{task_id}": {
      "get": {
        "tags": ["tasks"],
        "security": [{ "BearerAuth": [] }],
        "produces": ["application/json"],
        "parameters": [
          { "in": "path", "name": "project_id", "required": true, "type": "string" },
          { "in": "path", "name": "task_id", "required": true, "type": "string" }
        ],
        "responses": {
          "200": { "description": "Task", "schema": { "$ref": "#/definitions/Task" } },
          "404": { "$ref": "#/definitions/ErrorResponse" }
        }
      },
      "patch": {
        "tags": ["tasks"],
        "security": [{ "BearerAuth": [] }],
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "parameters": [
          { "in": "path", "name": "project_id", "required": true, "type": "string" },
          { "in": "path", "name": "task_id", "required": true, "type": "string" },
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/UpdateTaskRequest" } }
        ],
        "responses": {
          "200": { "description": "Task updated", "schema": { "$ref": "#/definitions/Task" } },
          "400": { "$ref": "#/definitions/ErrorResponse" },
          "403": { "$ref": "#/definitions/ErrorResponse" },
          "404": { "$ref": "#/definitions/ErrorResponse" }
        }
      },
      "delete": {
        "tags": ["tasks"],
        "security": [{ "BearerAuth": [] }],
        "produces": ["application/json"],
        "parameters": [
          { "in": "path", "name": "project_id", "required": true, "type": "string" },
          { "in": "path", "name": "task_id", "required": true, "type": "string" }
        ],
        "responses": {
          "200": { "description": "Task deleted" },
          "403": { "$ref": "#/definitions/ErrorResponse" },
          "404": { "$ref": "#/definitions/ErrorResponse" }
        }
      }
    },
    "/projects/{project_id}/tasks/{task_id}/comments": {
      "get": {
        "tags": ["comments"],
        "security": [{ "BearerAuth": [] }],
        "produces": ["application/json"],
        "parameters": [
          { "in": "path", "name": "project_id", "required": true, "type": "string" },
          { "in": "path", "name": "task_id", "required": true, "type": "string" }
        ],
        "responses": {
          "200": { "description": "Comment list" }
        }
      },
      "post": {
        "tags": ["comments"],
        "security": [{ "BearerAuth": [] }],
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "parameters": [
          { "in": "path", "name": "project_id", "required": true, "type": "string" },
          { "in": "path", "name": "task_id", "required": true, "type": "string" },
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/CreateCommentRequest" } }
        ],
        "responses": {
          "201": { "description": "Comment created", "schema": { "$ref": "#/definitions/Comment" } },
          "400": { "$ref": "#/definitions/ErrorResponse" },
          "403": { "$ref": "#/definitions/ErrorResponse" }
        }
      }
    },
    "/notifications": {
      "get": {
        "tags": ["notifications"],
        "security": [{ "BearerAuth": [] }],
        "produces": ["application/json"],
        "responses": {
          "200": { "description": "Notification list" },
          "401": { "$ref": "#/definitions/ErrorResponse" }
        }
      }
    }
  }
}`

type s struct{}

func (s *s) ReadDoc() string {
	return docTemplate
}

var SwaggerInfo = &swag.Spec{
	Version:          "1.0",
	Host:             "",
	BasePath:         "/",
	Schemes:          []string{"http", "https"},
	Title:            "Task Management API",
	Description:      "Collaborative task management backend with JWT auth, projects, tasks, comments, notifications, workers, and Redis-backed middleware.",
	InfoInstanceName: "swagger",
	SwaggerTemplate:  docTemplate,
}

func init() {
	swag.Register(SwaggerInfo.InstanceName(), &s{})
}
