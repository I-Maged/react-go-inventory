# Real-Time Inventory & Low-Stock Alerter

This document outlines the architecture and implementation plan for building a robust, real-time inventory management dashboard with a Go backend, React frontend, PostgreSQL database, and Docker containerization.

## Problem Description
A small business needs a dashboard to manage stock levels. It requires role-based authentication (Manager vs. Staff), relational data integrity (Items, Categories, Audit Logs), a responsive React UI, and a background Go routine to periodically check for low stock and flag items.

## User Review Required
> [!IMPORTANT]
> - **Framework Choices:** I propose using **Gin** for the Go backend framework and **GORM** for database interactions. Are you comfortable with this, or would you prefer Fiber/sqlc/sqlx?
> - **Tailwind CSS:** As per your request, Tailwind CSS will be used. Do you have any specific aesthetic preferences (e.g., specific color schemes like Dark Mode by default, Glassmorphism)?
> - **Low Stock Threshold:** What is the rule for "low stock"? Is it a global threshold (e.g., < 10 items) or a per-item threshold defined in the database? (I will assume a per-item threshold by default).

## Open Questions
> [!WARNING]
> 1. Should we seed initial data for Categories and a default Manager/Staff user? 
> 2. What frequency should the background goroutine use to check stock levels? (e.g., every 1 minute, 5 minutes?)

## Proposed Architecture & Changes

The project will be split into a `frontend` and `backend` directory, managed together by `docker-compose.yml`.

### Docker & DevOps
We will use Docker Compose to orchestrate three services:
1. `db`: PostgreSQL 15 database.
2. `backend`: Go API service.
3. `frontend`: Vite React application served via Nginx (or just running `npm run dev` in development).

#### [NEW] docker-compose.yml
#### [NEW] .env (example environment variables)

---

### Database Schema (PostgreSQL)
We will use an initialization script (`db/init.sql`) to set up tables.
- **Users**: ID, Username, PasswordHash, Role (`manager`, `staff`).
- **Categories**: ID, Name, Description.
- **Items**: ID, Name, CategoryID, Quantity, LowStockThreshold, IsLowStock (boolean flag updated by background job).
- **Audit_Logs**: ID, UserID, ItemID, Action (e.g., 'updated_quantity'), Timestamp.

#### [NEW] db/init.sql

---

### Backend (Go / Gin)
The Go backend will expose RESTful APIs, protected by JWT middleware.

#### [NEW] backend/Dockerfile
#### [NEW] backend/go.mod
#### [NEW] backend/main.go
Entry point, sets up the Gin router, DB connection, and starts the background goroutine.
#### [NEW] backend/config/database.go
PostgreSQL connection logic using GORM.
#### [NEW] backend/models/
`user.go`, `item.go`, `category.go`, `audit_log.go` - GORM structs.
#### [NEW] backend/controllers/
`auth.go` (login), `inventory.go` (CRUD for items/categories).
#### [NEW] backend/middleware/
`jwt.go` (verifies token, extracts role).
#### [NEW] backend/jobs/
`stock_checker.go` (goroutine ticker that periodically sets `IsLowStock = true` for items where `Quantity <= LowStockThreshold`).

---

### Frontend (React / Vite / TailwindCSS)
A mobile-first dashboard utilizing Context API for auth and Axios for data fetching.

#### [NEW] frontend/Dockerfile
#### [NEW] frontend/package.json & vite.config.ts
Generated via `npm create vite@latest frontend -- --template react-ts`.
#### [NEW] frontend/tailwind.config.js & src/index.css
Tailwind setup for modern, rich aesthetics.
#### [NEW] frontend/src/context/AuthContext.tsx
Manages JWT token and user role.
#### [NEW] frontend/src/App.tsx
Routing setup (Login, Dashboard, Protected Routes).
#### [NEW] frontend/src/pages/Login.tsx
Beautiful login screen.
#### [NEW] frontend/src/pages/Dashboard.tsx
Main inventory view with filtering, sorting, and low stock visual indicators (e.g., flashing red borders/badges).
#### [NEW] frontend/src/components/
`InventoryTable.tsx`, `EditItemModal.tsx`, `Navbar.tsx`.

## Verification Plan

### Automated Tests
- The Go backend will use standard library testing (`net/http/httptest`) for critical endpoints (Auth, Inventory).
- We can verify the Background Job flags items by setting a low quantity and waiting for the ticker to trigger.

### Manual Verification
1. Run `docker-compose up --build`.
2. Navigate to `http://localhost:5173`.
3. Login as `Manager`, add/edit an item quantity to be below threshold.
4. Verify the UI updates to show the "Low Stock" indicator after the background job runs.
5. Login as `Staff`, verify edit buttons are hidden or disabled.
6. Check `Audit_Logs` table in PostgreSQL to verify actions were recorded.
