# Golang Backend Assignment

## Features
- Signup API
- Login API
- JWT Authentication
- Password Hashing
- Role-Based Access
- Protected APIs
- SQLite Database

## Tech Stack
- Golang
- Gin
- GORM
- SQLite
- JWT

## APIs

### POST /signup
Create new user

### POST /login
Login and get JWT token

### GET /profile
Protected route for logged in user

### GET /users
Admin-only route

## Run Project

Install dependencies:

go mod tidy

Run server:

go run main.go

Server runs on:

http://localhost:8080