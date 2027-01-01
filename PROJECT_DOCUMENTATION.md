# 🛍️ NovaStore: Full-Stack E-Commerce Platform
### *Comprehensive Project Architecture, Technical Specifications & Implementation Guide*

---

## 📌 Executive Summary

**NovaStore** is a high-performance, full-stack, enterprise-grade e-commerce application designed to demonstrate robust backend architecture, scalable micro-caching patterns, distributed rate limiting, and an intuitive, modern user interface. 

The application is structured into two completely decoupled tiers:
1. **The Backend**: A high-throughput, low-latency RESTful API engineered in **Go (Golang)** with **Fiber v3**, backed by **MySQL 8.0** for ACID relational data persistence and **Redis 7.2** for sub-millisecond caching, session token lifecycles, and distributed rate limiting.
2. **The Frontend**: A modern single-page application (SPA) built with **React 19**, **TypeScript**, **Tailwind CSS v4**, and **Vite**, delivering dedicated role-based interfaces for Customers, Sellers, and Administrators.

---

> ### 💡 Developer Note: Backend Engineering & Frontend "Vibe Coding"
> 
> * **Backend Focus**: The author's primary technical mastery and focus is in **Backend Engineering, Systems Architecture, Concurrency, and Database Optimization**. The Go backend was carefully crafted from scratch with clean layered architecture, dependency injection, custom middleware, versioned SQL migrations, and load-tested up to 1,000 concurrent virtual users.
> * **Frontend "Vibe Coded"**: The frontend was deliberately **"vibe coded"** — built through rapid, AI-assisted development cycles and intuitive aesthetic design to produce a sleek, fully functional, and visually striking client that connects directly to the backend. It serves as an interactive real-world showcase for the API, complete with authentication, cart synchronization, checkout pipelines, seller inventory management, and administrative control centers.

---

## 📑 Table of Contents

1. [High-Level System Architecture](#1-high-level-system-architecture)
2. [Technology Stack](#2-technology-stack)
3. [User Roles & Permissions Matrix](#3-user-roles--permissions-matrix)
4. [Backend Architecture & Engineering Deep-Dive](#4-backend-architecture--engineering-deep-dive)
   - [Layered Clean Architecture](#layered-clean-architecture)
   - [Authentication & Dual-Token Security](#authentication--dual-token-security)
   - [Distributed Redis Rate Limiter](#distributed-redis-rate-limiter)
   - [Caching Strategy & Latency Optimization](#caching-strategy--latency-optimization)
   - [Database Migrations & Transactional Integrity](#database-migrations--transactional-integrity)
   - [Load Testing & k6 Benchmarks](#load-testing--k6-benchmarks)
5. [Frontend Architecture & UI Features](#5-frontend-architecture--ui-features)
   - [Component & Feature Architecture](#component--feature-architecture)
   - [State Management & Contexts](#state-management--contexts)
   - [Routing & Role-Based Route Guards](#routing--role-based-route-guards)
   - [API Integration & Axios Interceptors](#api-integration--axios-interceptors)
   - [Design System & Theme](#design-system--theme)
6. [Database Schema & Data Model](#6-database-schema--data-model)
7. [API Endpoint Catalog](#7-api-endpoint-catalog)
8. [Installation & Getting Started Guide](#8-installation--getting-started-guide)
   - [Option A: Running with Docker Compose](#option-a-running-with-docker-compose-recommended)
   - [Option B: Running Locally from Source](#option-b-running-locally-from-source)
9. [Pre-configured Test Accounts](#9-pre-configured-test-accounts)
10. [Repository Directory Structure](#10-repository-directory-structure)

---

## 1. High-Level System Architecture

The system follows a modern decoupled client-server architecture:

```
┌────────────────────────────────────────────────────────────────────────┐
│                        CLIENT LAYER (SPA)                              │
│                                                                        │
│   React 19 + TypeScript + Vite + Tailwind CSS v4                       │
│   • Guest / Customer Storefront (Catalog, Cart, Orders)               │
│   • Seller Studio (Product CRUD, Inventory Management)                │
│   • Admin Control Center (Category Management, Order Status Dispatch)  │
└───────────────────────────────────┬────────────────────────────────────┘
                                    │ HTTP / REST (Vite Reverse Proxy)
                                    ▼
┌────────────────────────────────────────────────────────────────────────┐
│                         API GATEWAY & ROUTING                          │
│                                                                        │
│   Go Fiber v3 Web Framework (:3030/api/v1)                             │
│   ├── Panic Recovery & Access Logger Middleware                        │
│   ├── Secure CORS Middleware with Dynamic Origin Allowlist             │
│   ├── Redis Distributed Rate Limiter (Sliding Window per IP)          │
│   ├── JWT Auth & Role-Based Access Control (RBAC Middleware)           │
│   └── Swagger OpenAPI Interactive Docs (/swagger/*)                   │
└───────────────────┬────────────────────────────────┬───────────────────┘
                    │                                │
                    ▼                                ▼
┌─────────────────────────────────────┐  ┌───────────────────────────────┐
│       BUSINESS LOGIC & STORAGE      │  │      REDIS 7.2 IN-MEMORY      │
│                                     │  │                               │
│  Layered Go Architecture:           │  │  • Read-Through Cache         │
│  • Handlers (HTTP serialization)    │  │    (Products, Users)          │
│  • Services (Domain Logic & Rules)  │  │  • Active Refresh Token Store │
│  • Repositories (GORM ORM Queries)  │  │  • Rate Limiting Counters     │
└───────────────────┬─────────────────┘  └───────────────────────────────┘
                    │
                    ▼
┌────────────────────────────────────────────────────────────────────────┐
│                     PRIMARY PERSISTENCE STORE                          │
│                                                                        │
│   MySQL 8.0 Relational Database                                        │
│   • Users, Categories, Products, Carts, Cart Items, Orders, OrderItems │
│   • Declarative SQL Migrations via Goose                               │
└────────────────────────────────────────────────────────────────────────┘
```

---

## 2. Technology Stack

### Backend
| Component | Technology | Version | Purpose |
| :--- | :--- | :--- | :--- |
| **Language** | Go (Golang) | 1.23+ | High-performance compiled backend with lightweight goroutine concurrency |
| **HTTP Framework** | Fiber v3 | v3.0.0-beta.3 | Ultra-fast Express-inspired web framework running atop `fasthttp` |
| **ORM** | GORM | v1.25.11 | Idiomatic Go ORM for relational mapping, association preloading, and transactions |
| **Primary Database**| MySQL | 8.0 | Relational ACID-compliant database with foreign key cascades and indexes |
| **Cache & Key-Store**| Redis | 7.2 | In-memory key-value cache, session invalidation store, and rate limiter |
| **DB Migrations** | Goose | v3.22.0 | Automated, version-controlled declarative SQL migrations |
| **Authentication** | JWT & Bcrypt | `golang-jwt/jwt/v5`, `x/crypto` | Secure password hashing and stateless token authentication |
| **API Docs** | Swaggo / Swagger | v1.34.4 | OpenAPI auto-generated interactive documentation |
| **Load Testing** | k6 | Latest | Stress and performance testing simulating up to 1,000 concurrent VUs |
| **Containerization**| Docker & Docker Compose | 3.8 Spec | Isolated multi-container deployment orchestration |

### Frontend
| Component | Technology | Version | Purpose |
| :--- | :--- | :--- | :--- |
| **Library** | React | 19.2 | Component-driven declarative UI |
| **Language** | TypeScript | 6.0+ | Strict type safety aligned with Go DTOs |
| **Bundler / Dev Server** | Vite | 8.3 | Instant HMR development server and optimized rollup production build |
| **Styling** | Tailwind CSS | v4.3 | Utility-first, zero-runtime modern CSS engine |
| **Routing** | React Router | v7.18 | Client-side routing with nested layouts and route-level authorization guards |
| **HTTP Client** | Axios | 1.20 | Promise-based HTTP client with request/response interceptors |
| **Icons** | Lucide React | 1.59 | Clean, consistent SVG icon system |
| **Linter** | Oxlint | 1.81 | High-performance Rust-based JavaScript/TypeScript linter |

---

## 3. User Roles & Permissions Matrix

The system enforces strict **Role-Based Access Control (RBAC)** across both the Go backend (via `middleware.RequireRole`) and the React frontend (via `RoleProtectedRoute`):

| Feature / Action | Guest (Unauthenticated) | Customer (`USER`) | Seller (`SELLER`) | Admin (`ADMIN`) |
| :--- | :---: | :---: | :---: | :---: |
| **Browse Catalog & Categories** | ✅ | ✅ | ✅ | ✅ |
| **View Product Details** | ✅ | ✅ | ✅ | ✅ |
| **Manage Personal Cart** | ❌ *(Prompts Login)* | ✅ | ✅ | ✅ |
| **Checkout & Place Orders** | ❌ | ✅ | ✅ | ✅ |
| **View Personal Order History** | ❌ | ✅ | ✅ | ✅ |
| **Cancel Personal Pending Orders**| ❌ | ✅ | ✅ | ✅ |
| **Create & Edit Products** | ❌ | ❌ | ✅ | ❌ |
| **Delete Products** | ❌ | ❌ | ✅ *(Own products)* | ✅ *(Any product)* |
| **Manage Product Stock** | ❌ | ❌ | ✅ | ❌ |
| **Create / Edit / Delete Categories** | ❌ | ❌ | ❌ | ✅ |
| **Update Order Status (Dispatch)** | ❌ | ❌ | ❌ | ✅ |
| **Access Seller Dashboard (`/seller`)** | ❌ | ❌ | ✅ | ✅ |
| **Access Admin Dashboard (`/admin`)** | ❌ | ❌ | ❌ | ✅ |

---

## 4. Backend Architecture & Engineering Deep-Dive

### Layered Clean Architecture
The Go backend implements the standard **Clean / Hexagonal Layered Pattern**, ensuring loose coupling, single responsibility, and ease of unit testing:

1. **Transport Layer (`internal/routes`, `internal/*/handler.go`)**:
   - Handles incoming HTTP requests using Fiber v3 contexts (`fiber.Ctx`).
   - Validates JSON payload structures into Data Transfer Objects (DTOs).
   - Translates domain errors into consistent HTTP status codes (`400`, `401`, `403`, `404`, `500`).
2. **Service Layer (`internal/*/service.go`)**:
   - Encapsulates pure business logic (e.g., verifying stock availability prior to order placement, computing order totals, enforcing user permissions).
   - Coordinates multi-step operations between repositories and caching layers.
3. **Repository Layer (`internal/*/repo.go`)**:
   - Interfaces directly with the MySQL database through GORM.
   - Manages query generation, transactions, joins, and eager loading of associations.
4. **Cache Layer (`internal/*/cache.go`)**:
   - Interacts with Redis to store serialized JSON strings with defined TTLs.
   - Implements cache invalidation hooks triggered upon database write operations.

### Authentication & Dual-Token Security
* **Password Hashing**: Uses `bcrypt` with standard adaptive work factors to hash passwords prior to persistence.
* **Access Tokens**: Short-lived JWTs containing user claims (`sub`, `email`, `role`, `exp`), verified on protected endpoints by `middleware.AuthRequired`.
* **Refresh Tokens**: Cryptographically generated tokens with extended expiry. Each issued refresh token is registered in Redis keyed by user ID. 
* **Revocation / Logout**: On logout or password change, refresh tokens are revoked in Redis, instantly invalidating subsequent refresh requests.

### Distributed Redis Rate Limiter
To prevent brute-force attacks and resource exhaustion on sensitive endpoints, custom Redis-backed sliding/fixed-window rate limiting middleware is applied:
* `POST /api/v1/auth/register`: Maximum **3 attempts per minute** per client IP.
* `POST /api/v1/auth/login`: Maximum **5 attempts per minute** per client IP.
* `POST /api/v1/auth/refresh`: Maximum **10 attempts per minute** per client IP.

When the quota is exceeded, the server immediately rejects the request with HTTP `429 Too Many Requests` without touching MySQL.

### Caching Strategy & Latency Optimization
* **Product Catalog Caching**: Frequent read queries (`GET /api/v1/products`) are cached in Redis. Cache keys are tagged with query parameters (e.g., page, category, limit).
* **Cache Eviction**: Whenever a seller creates, edits, or deletes a product, the relevant Redis cache keys are automatically invalidated to ensure strict eventual consistency.
* **Sub-millisecond Latency**: Cached catalog reads bypass MySQL completely, returning responses in < 2ms.

### Database Migrations & Transactional Integrity
* **Tooling**: Uses **Goose** for idempotent SQL migrations located in `Backend/migration/`.
* **Execution**: Automated execution upon server boot (`database.RunMigrations(db)`).
* **Order Transactions**: Checkout procedures are wrapped in atomic database transactions (`tx.Begin()`, `tx.Commit()`, `tx.Rollback()`) to guarantee that cart clearing, order creation, and stock decrements succeed or fail together.

### Load Testing & k6 Benchmarks
The backend includes a dedicated stress testing suite (`Backend/test.js`) executed with **k6**:
* **Traffic Profile**: Ramped progressively across 8 stages: 50 ➔ 100 ➔ 250 ➔ 500 ➔ 750 ➔ **1,000 concurrent Virtual Users (VUs)**.
* **Testing Coverage**: Simultaneous user authentication, catalog browsing, category filtering, cart operations, and product creations.
* **Performance SLAs Met**:
  - `failed_requests`: < 5% under maximum 1,000 VU load.
  - `server_errors`: < 1% under peak concurrency.
  - 95th Percentile Latency (`p(95)`): Sub-second (< 1,000ms) for high-read endpoints.

---

## 5. Frontend Architecture & UI Features

### "Vibe Coded" Philosophy & Execution
The frontend was rapidly crafted using an AI-augmented "vibe coding" approach:
* **Goal**: Deliver a polished, functional, modern frontend quickly without getting bogged down in boilerplate, allowing the backend's real-world power to shine.
* **Visual Identity**: Sleek dark-charcoal aesthetic (`#09090b`, `#121216`) accented with vibrant cyber-purple highlights (`#8b5cf6`, `#a855f7`), translucent glassmorphic navigation bars, interactive hover states, and smooth skeleton loaders.
* **Hardware Imagery System**: Smart category-aware fallback imagery (`imageFallback.ts`) guaranteeing that products always render with high-definition technology visuals (laptops, mechanical keyboards, flagship smartphones, GPUs) even if user-submitted image URLs are empty.

### Component & Feature Architecture
```
frontend/src/
├── app/                  # Application Router configuration (React Router v7)
├── components/
│   ├── layout/           # Shell Layout, Header, Footer, ProtectedRoute guards
│   └── ui/               # Reusable primitives: Button, Card, Input, Badge, Skeletons
├── features/             # Domain logic modules:
│   ├── auth/             # AuthContext, JWT decoder, login/register API calls
│   ├── cart/             # CartContext, persistent server cart synchronization
│   ├── categories/       # Category state & CRUD APIs
│   ├── orders/           # Checkout pipeline, order history & cancellation APIs
│   └── products/         # Product catalog queries, search, filter & mutation APIs
├── lib/                  # Utilities: Axios client, environment config, currency formatters
└── pages/                # Top-level screen components
```

### State Management & Contexts
* **`AuthContext`**: Manages current user state, role extraction from JWT claims, login, register, logout, and automatic authorization token persistence in `localStorage`.
* **`CartContext`**: Coordinates persistent shopping cart state with the backend. Syncs items, computes totals, handles quantity increments/decrements, and cleans up upon checkout.

### Routing & Role-Based Route Guards
* **`ProtectedRoute`**: Intercepts unauthenticated users attempting to access customer actions (`/checkout`, `/orders`) and redirects them to login.
* **`RoleProtectedRoute`**: Checks the user's role against required roles:
  - `/seller`: Requires `SELLER` or `ADMIN` role.
  - `/admin`: Strictly requires `ADMIN` role.
  - Unauthorized attempts redirect cleanly to `/home` with contextual notifications.

### API Integration & Axios Interceptors
The configured Axios client (`src/lib/apiClient.ts`) includes:
* **Request Interceptor**: Automatically attaches `Authorization: Bearer <token>` to all outgoing requests when a session token is present.
* **Seamless Silent Token Refresh**: Catches `401 Unauthorized` responses on expired access tokens, temporarily pauses parallel in-flight requests, calls `/api/v1/auth/refresh` with the user's refresh token, updates both tokens, and retries the failed requests automatically without user interruption.
* **Graceful Revocation Handler**: If a refresh token is expired or revoked on the server (Redis), the client clears credentials and dispatches an event to redirect cleanly.

---

## 6. Database Schema & Data Model

The relational database consists of 6 core tables linked via foreign key constraints:

```
┌──────────────────┐               ┌──────────────────┐
│      users       │               │    categories    │
├──────────────────┤               ├──────────────────┤
│ id (PK, UUID)    │◄──────┐       │ id (PK, UUID)    │◄──────┐
│ name             │       │       │ name (Unique)    │       │
│ email (Unique)   │       │       │ created_at       │       │
│ password_hash    │       │       │ updated_at       │       │
│ role (ENUM)      │       │       └──────────────────┘       │
│ created_at       │       │                                  │
│ updated_at       │       │                                  │
└─────────┬────────┘       │                                  │
          │ 1              │ 1                                │ 1
          │                │                                  │
          │ N              │ N                                │ N
┌─────────▼────────┐       │       ┌──────────────────────────┴─┐
│      orders      │       │       │          products          │
├──────────────────┤       │       ├────────────────────────────┤
│ id (PK, UUID)    │       │       │ id (PK, UUID)              │
│ user_id (FK)     ├───────┘       │ name                       │
│ status (ENUM)    │               │ description                │
│ total_price      │               │ price                      │
│ created_at       │               │ stock                      │
│ updated_at       │               │ category_id (FK)           │
└─────────┬────────┘               │ seller_id (FK)             ├─┐
          │ 1                      │ created_at                 │ │
          │                        │ updated_at                 │ │
          │ N                      └──────────────┬─────────────┘ │
┌─────────▼────────┐                              │ 1             │
│   order_items    │                              │               │
├──────────────────┤                              │               │
│ id (PK, UUID)    │                              │               │
│ order_id (FK)    │                              │               │
│ product_id (FK)  ├──────────────────────────────┤               │
│ quantity         │                              │               │
│ price            │                              │               │
└──────────────────┘                              │               │
                                                  │               │
┌──────────────────┐                              │               │
│      carts       │                              │               │
├──────────────────┤                              │               │
│ id (PK, UUID)    │                              │               │
│ user_id (FK, UQ) ├──────────────────────────────┼───────────────┘
│ created_at       │                              │
│ updated_at       │                              │
└─────────┬────────┘                              │
          │ 1                                     │
          │                                       │
          │ N                                     │ N
┌─────────▼────────┐                              │
│    cart_items    │                              │
├──────────────────┤                              │
│ id (PK, UUID)    │                              │
│ cart_id (FK)     │                              │
│ product_id (FK)  ├──────────────────────────────┘
│ quantity         │
│ created_at       │
│ updated_at       │
└──────────────────┘
```

---

## 7. API Endpoint Catalog

All routes are mounted under the prefix: **`/api/v1`**

### 1. Authentication (`/auth`)
| Method | Endpoint | Auth Required | Rate Limit | Description |
| :--- | :--- | :---: | :---: | :--- |
| `POST` | `/auth/register` | None | 3 / min | Register a new user account (`USER`, `SELLER`, `ADMIN`) |
| `POST` | `/auth/login` | None | 5 / min | Authenticate credentials & receive Access + Refresh tokens |
| `POST` | `/auth/refresh` | None | 10 / min | Issue a new Access Token using an active Refresh Token |
| `POST` | `/auth/logout` | None | None | Invalidate active Refresh Token in Redis |

### 2. Categories (`/categories`)
| Method | Endpoint | Auth Required | Role Required | Description |
| :--- | :--- | :---: | :---: | :--- |
| `GET` | `/categories` | No | Any | List all product categories |
| `POST` | `/categories` | Yes | `ADMIN` | Create a new product category |
| `PATCH` | `/categories/:id` | Yes | `ADMIN` | Update an existing category name |
| `DELETE` | `/categories/:id` | Yes | `ADMIN` | Delete a category |

### 3. Products (`/products`)
| Method | Endpoint | Auth Required | Role Required | Description |
| :--- | :--- | :---: | :---: | :--- |
| `GET` | `/products` | No | Any | Paginated product listing with caching & search |
| `POST` | `/products` | Yes | `SELLER` | Create a new product item |
| `PATCH` | `/products/:id` | Yes | `SELLER` | Update an existing product (stock, price, details) |
| `DELETE` | `/products/:id` | Yes | `SELLER`, `ADMIN` | Delete a product and invalidate cache |

### 4. Shopping Cart (`/cart`)
| Method | Endpoint | Auth Required | Role Required | Description |
| :--- | :--- | :---: | :---: | :--- |
| `GET` | `/cart` | Yes | `USER`, `SELLER`, `ADMIN` | Retrieve user's current shopping cart and items |
| `POST` | `/cart/items` | Yes | `USER`, `SELLER`, `ADMIN` | Add an item to the cart or increase quantity |
| `PATCH` | `/cart/items/:id` | Yes | `USER`, `SELLER`, `ADMIN` | Update quantity of a specific cart item |
| `DELETE` | `/cart/items/:id` | Yes | `USER`, `SELLER`, `ADMIN` | Remove an item from the cart |
| `DELETE` | `/cart` | Yes | `USER`, `SELLER`, `ADMIN` | Clear all items from the cart |

### 5. Orders (`/orders`)
| Method | Endpoint | Auth Required | Role Required | Description |
| :--- | :--- | :---: | :---: | :--- |
| `POST` | `/orders/checkout` | Yes | `USER`, `SELLER`, `ADMIN` | Atomic checkout: converts cart items into order |
| `GET` | `/orders` | Yes | `USER`, `SELLER`, `ADMIN` | Get authenticated user's order history |
| `GET` | `/orders/:id` | Yes | `USER`, `SELLER`, `ADMIN` | Get details and items of a specific order |
| `PATCH` | `/orders/:id/cancel` | Yes | `USER`, `SELLER`, `ADMIN` | Cancel a pending order |

### 6. Admin Order Management (`/admin/orders`)
| Method | Endpoint | Auth Required | Role Required | Description |
| :--- | :--- | :---: | :---: | :--- |
| `PATCH` | `/admin/orders/:id/status`| Yes | `ADMIN` | Update order state (`CONFIRMED`, `SHIPPED`, etc.) |

---

## 8. Installation & Getting Started Guide

### Prerequisites
* **Docker & Docker Compose** (Recommended: Docker Desktop)
* *Or for direct host execution*:
  - **Node.js**: v18+ (v20+ recommended)
  - **Go**: v1.22+ (v1.23+ recommended)
  - **MySQL Server**: 8.0+ running on port `3306`
  - **Redis Server**: 7.0+ running on port `6379`

---

### Quick Start with Make (Recommended)

From the project root:
```bash
make run
```
This automatically launches both the **Go Backend API** and the **Vite React Frontend** in their own dedicated development windows, streaming logs in real time.

---

### Option A: Running with Docker Compose (Recommended)
This bootstraps the Go API, MySQL 8.0 database, and Redis cache in isolated containers with automatic Goose database migrations:

1. **Launch the backend infrastructure**:
   ```bash
   cd Backend
   docker compose up -d --build
   ```

2. **Verify running containers**:
   ```bash
   docker compose ps
   ```

3. **Start the Frontend development server**:
   In a separate terminal:
   ```bash
   cd frontend
   npm install
   npm run dev
   ```

4. **Access the application**:
   - **Frontend UI**: Open [http://localhost:5173](http://localhost:5173)
   - **Backend API**: Listening on [http://localhost:3030](http://localhost:3030)
   - **Interactive Swagger Docs**: [http://localhost:3030/swagger/](http://localhost:3030/swagger/)

---

### Option B: Running Locally from Source

#### 1. Setup Backend:
1. Ensure local MySQL and Redis are running.
2. In `Backend/.env`, configure your database credentials:
   ```env
   REDIS_ADDR=localhost:6379
   REDIS_PASSWORD=your_redis_password
   JWT_SECRET=your_jwt_secret
   MYSQL_DSN=root:your_mysql_password@tcp(localhost:3306)/ecomerce?charset=utf8mb4&parseTime=True&loc=Local
   ```
3. Run the Go backend (database migrations run automatically on startup):
   ```bash
   cd Backend
   go mod download
   go run cmd/main.go
   ```

#### 2. Setup Frontend:
1. Open a new terminal:
   ```bash
   cd frontend
   npm install
   npm run dev
   ```
2. Open [http://localhost:5173](http://localhost:5173) in your browser.

---

## 9. Pre-configured Test Accounts

The landing sign-in page (`http://localhost:5173/`) features **1-click autofill buttons** for instant evaluation of all roles:

| Role | Email Address | Password | Accessible Views & Permissions |
| :--- | :--- | :--- | :--- |
| **Administrator** | `admin@novastore.com` | `admin12345` | **Admin Control Center** (`/admin`), Category CRUD, Order status dispatching, Product deletion |
| **Seller** | `seller@novastore.com` | `seller12345` | **Seller Studio & Inventory** (`/seller`), Product creation/editing/stock updates |
| **Customer** | *(Register any new user)* | *(Your password)* | Catalog shopping, persistent cart, checkout, order tracking and cancellation |
| **Guest** | *(Click "Browse the Products")* | N/A | Read-only catalog browsing without requiring authentication |

---

## 10. Repository Directory Structure

```text
Ecom API/
├── Makefile                      # One-command runner (make run, make backend, make frontend)
├── PROJECT_DOCUMENTATION.md      # <── This complete project description file
├── Backend/                      # High-Performance Go RESTful API
│   ├── cmd/
│   │   └── main.go               # Entry point, dependency injection & Fiber setup
│   ├── docs/                     # Swagger OpenAPI specifications
│   │   ├── docs.go
│   │   ├── swagger.json
│   │   └── swagger.yaml
│   ├── internal/                 # Clean Architecture domain packages
│   │   ├── auth/                 # JWT tokens, password hashing & claims validation
│   │   ├── cart/                 # Cart handlers, services, repositories & DTOs
│   │   ├── categories/           # Category management domain logic
│   │   ├── database/             # GORM connection & Goose migration runner
│   │   ├── middleware/           # AuthRequired, RequireRole, and Redis RateLimiter
│   │   ├── models/               # Domain GORM entity structs & enums
│   │   ├── order/                # Checkout transactions & order status handlers
│   │   ├── product/              # Product catalog service & Redis caching
│   │   ├── redis/                # Redis connection pool initialization
│   │   ├── routes/               # Centralized HTTP routing definition
│   │   └── user/                 # User registration, authentication & refresh store
│   ├── migration/                # Version-controlled idempotent SQL migration files
│   ├── Dockerfile                # Multi-stage production Docker build
│   ├── docker-compose.yml        # Orchestration (API + MySQL + Redis)
│   ├── test.js                   # Comprehensive k6 load & benchmark test suite
│   ├── go.mod                    # Go module dependencies
│   └── .env                      # Backend environment variables
│
└── frontend/                     # React 19 Single Page Application (Vibe Coded)
    ├── public/                   # Static assets & icons
    ├── src/
    │   ├── app/
    │   │   └── router.tsx        # React Router v7 routes & role guards
    │   ├── components/
    │   │   ├── layout/           # Header, Footer, ProtectedRoute, Shell
    │   │   └── ui/               # Button, Card, Input, Badge, Skeletons
    │   ├── features/
    │   │   ├── auth/             # AuthContext & login/register state
    │   │   ├── cart/             # CartContext & server cart sync
    │   │   ├── categories/       # Category data hooks
    │   │   ├── orders/           # Order placement & history hooks
    │   │   └── products/         # Product catalog queries & mutations
    │   ├── lib/
    │   │   ├── apiClient.ts      # Axios instance with Bearer token interceptor
    │   │   ├── config.ts         # Environment settings
    │   │   ├── imageFallback.ts  # Fallback tech hardware imagery
    │   │   └── utils.ts          # Utility functions
    │   ├── pages/                # Screen views (Home, Products, Dashboards, etc.)
    │   └── types/                # Strict TypeScript interfaces matching backend DTOs
    ├── package.json              # Frontend dependencies and npm scripts
    ├── vite.config.ts            # Vite bundler configuration & backend proxy
    └── .env                      # Frontend environment configuration
```

---

*Authored by [@moncef-an](https://github.com/moncef-an)*

