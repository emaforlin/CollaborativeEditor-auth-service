#!/bin/bash

DB_USER=postgres DB_PASSWORD=postgres DB_HOST=localhost DB_PORT=5432 DB_NAME=auth_service go run ./cmd/migrations/migrate.go