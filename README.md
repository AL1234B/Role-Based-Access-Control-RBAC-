# RBAC Project – Role Based Access Control (Config Driven)

This project demonstrates a Role Based Access Control (RBAC) system using: React + Vite (Frontend), Golang (Backend) and MySQL (Database).

All permissions are config-driven, stored as JSON in the database, and dynamically enforced by the backend.  
No permissions are hardcoded in frontend or backend.

---

## Tech Stack
- Frontend: React + Vite
- Backend: Go (net/http)
- Database: MySQL
- Authentication: Username & Password
- Authorization: Role Based Access Control (Admin, User, Manager)

---
Backend Setup:
cd rbac-backend
go mod tidy
go run .

Backend run on: http://localhost:8080


Frontend Setup:
cd rbac-frontend
npm install
npm run dev

Frontend run on: http://localhost:5173


Database Setup
create database:
CREATE DATABASE rbac_db;


Login Credentials:

ADMIN
username: admin
password: admin123

Permissions:
View all tables
View all fields
Edit employees, projects, and orders


MANAGER
username: manager1
password: manager123

Permissions:
Employees: salary not allowed to view
Projects: budget visible
Orders: amount not allowed to view
Edit: not allowed


USER(VIEWER)
username: user1
password: user123

Permissions:
Employees: name, email (salary hidden)
Projects: title, status (budget hidden)
Orders: no access (403 Forbidden)
Edit: not allowed


Backend dynamically:
Validates table access
Filters allowed fields
Builds SQL queries based on permissions
Returns 403 Forbidden for unauthorized access
Frontend automatically adapts to backend responses.