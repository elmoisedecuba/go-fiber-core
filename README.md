# Go Fiber Backend
![Not AI Generated Project](https://img.shields.io/badge/Not%20AI%20Generated-100%25%20Human%20Made-2EA44F?style=for-the-badge&logo=checkmarx&logoColor=red)
[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Fiber](https://img.shields.io/badge/Fiber-v3.8.0-00ACD7?style=for-the-badge&logo=go&logoColor=white)](https://gofiber.io/)
[![Prisma](https://img.shields.io/badge/Prisma-ORM-2D3748?style=for-the-badge&logo=prisma&logoColor=white)](https://prisma-client-go.vercel.app/)
[![License](https://img.shields.io/badge/License-MIT-yellow.svg?style=for-the-badge)](LICENSE)

A lightweight REST API backend built with **Go Fiber v3** and **Prisma ORM**, featuring token-based authentication and a modular controller structure.

---

## 📑 Table of Contents

- [Prerequisites](#-prerequisites)
- [Installation](#-installation)
- [Database Configuration](#-database-configuration)
- [Usage](#-usage)
- [Project Structure](#-project-structure)
- [API Routes](#-api-routes)
- [Modifying the Schema](#-modifying-the-schema)
- [Disclaimer](#-disclaimer)
- [License](#-license)

---

## 📋 Prerequisites

Before running this project, make sure you have:

- **Go** `1.26+` installed — [Download](https://go.dev/dl/)
  > ⚠️ Fiber v3 requires Go 1.26 or higher.
- A supported **database** (SQLite, PostgreSQL, MySQL, etc.) configured in `schema.prisma`
- *(Optional)* [Fiber CLI](https://docs.gofiber.io/cli/) for development tooling

---

## 🚀 Installation

Initialize the Go module and install the dependencies:

```bash
go mod init main
```

```bash
go mod tidy
```

> 💡 This project uses **Fiber v3**, imported as `github.com/gofiber/fiber/v3`.
> If you're migrating from Fiber v2, the official CLI can help:
>
> ```bash
> go install github.com/gofiber/cli/fiber@latest
> fiber migrate --to v3
> ```

---

## 🗄️ Database Configuration

Generate the Prisma client and push the schema to your database:

```bash
go run github.com/steebchen/prisma-client-go db push
```

> 💡 Make sure your `.env` file contains the correct `DATABASE_URL` before running this command.

---

## ▶️ Usage

Start the server with:

```bash
go run main.go
```

On successful startup you should see:

```text
 ┌───────────────────────────────────────────────────┐
 │                      GoBack                       │
 │                   Fiber v3.8.0                    │
 │                http://127.0.0.1:80                │
 │        (bound on host 0.0.0.0 and port 80)        │
 │                                                   │
 │ Handlers ............. 8  Processes ........... 1 │
 │ Prefork ....... Disabled  PID ............. 15744 │
 └───────────────────────────────────────────────────┘
```

---

## 📁 Project Structure

```text
.
├── main.go              # Application entry point (Fiber v3, CORS, logger)
├── schema.prisma        # Prisma schema (SQLite default; MongoDB optional)
├── go.mod / go.sum
├── .env                 # PORT, PROD, and optional MONGODB_PROD
│
├── common/
│   └── env.go           # Loads .env only when PROD != "true"
│
├── router/
│   └── router.go        # Defines / and /account route groups
│
├── controllers/
│   ├── main.go          # GET /            → test / health-check route
│   ├── register.go      # POST /account/register
│   ├── login.go         # POST /account/login
│   ├── home.go          # GET  /account/home
│   └── logout.go        # POST /account/logout
│
├── models/
│   └── account.go       # Account struct with JSON/BSON tags
│
├── validators/
│   ├── validators.go    # Email, password, names, username, token rules
│   └── atempts.go       # Increments failed login attempts
│
├── utils/
│   └── utils.go         # Username generation, hashing, token helpers
│
└── db/
    └── .gitignore       # Prisma client is generated (not committed)
```

---

## 🌐 API Routes

### Main Routes

| Method | Endpoint            | Description             |
| ------ | ------------------- | ----------------------- |
| `GET`  | `http://localhost/` | API health / test route |

### Account Routes

| Method | Endpoint                            | Description                         |
| ------ | ----------------------------------- | ----------------------------------- |
| `GET`  | `http://localhost/account/home`     | Get authenticated user info (token) |
| `POST` | `http://localhost/account/login`    | Login with username or email        |
| `POST` | `http://localhost/account/logout`   | Logout and invalidate token         |
| `POST` | `http://localhost/account/register` | Register a new user                 |

> ⚠️ HTTP methods above are suggestions. Adjust them to match your actual route definitions.

---

## 🛠️ Modifying the Schema

If you need to add or change fields:

1. Edit `schema.prisma`
2. Update the related controller logic (e.g., `controllers/register.go`)
3. Push the changes to the database:

```bash
go run github.com/steebchen/prisma-client-go db push
```

---

## ⚠️ Disclaimer

> 🛑 **This project is for experimental and educational use only.**
> It is **not recommended for production environments**. Use at your own risk.

---

## 📄 License

This project is licensed under the **MIT License** — see the [LICENSE](LICENSE) file for details.
