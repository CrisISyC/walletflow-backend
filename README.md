# 💰 WalletFlow Backend

> Modern REST API for personal finance management built with Go, PostgreSQL, and Clean Architecture

[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-336791?style=flat&logo=postgresql)](https://www.postgresql.org/)

## 🎯 About the Project

**WalletFlow** is a backend application for personal finance management that allows users to maintain detailed control of their income, expenses, and bank accounts.

### What Problem Does It Solve?

Many people struggle to:
- Keep an organized record of their expenses
- Control multiple bank accounts
- Understand where their money goes
- Plan budgets and savings goals

### The Solution

A modern REST API that enables:
- ✅ Secure user registration and authentication
- ✅ Multiple account management (bank, cash, credit cards)
- ✅ Transaction recording (income and expenses)
- ✅ Categorization and organization of financial movements
- ✅ Report generation and trend visualization

---

## 🚀 Current Project Status

### ✅ Implemented (Phase 1 - MVP)

**Authentication & Users**
- User registration and login system
- JWT authentication
- Password encryption with bcrypt
- Route protection middleware

**Infrastructure**
- Clean Architecture (layer separation)
- PostgreSQL with prepared statements
- Docker Compose for development
- Environment variables for configuration

### 🔄 In Development (Phase 2)

**Financial Management**
- Bank account CRUD
- Transaction recording (income/expenses)
- Customizable categories
- Inter-account transfers
- Multi-currency support

### 📅 Coming Soon (Phase 3+)

**Analytics & Reports**
- Dashboard with metrics
- Expense charts by category
- Monthly/annual reports
- Data export (CSV, PDF)

**Advanced Features**
- Budget system with alerts
- Savings goals
- Notifications
- React frontend

---

## 🏗️ Architecture

The project implements **Clean Architecture** to keep code organized, testable, and scalable:

```
┌─────────────────────────────────────────┐
│         Handlers (HTTP)                 │  ← Receives requests
├─────────────────────────────────────────┤
│         Services (Logic)                │  ← Processes business rules
├─────────────────────────────────────────┤
│         Repositories (Data)             │  ← Accesses database
├─────────────────────────────────────────┤
│         PostgreSQL                      │  ← Stores information
└─────────────────────────────────────────┘
```

**Advantages:**
- Easy to test code
- Changes in one layer don't affect others
- Easy to add new features
- Ready to scale

---

## 🛠️ Tech Stack

### Backend
- **Go 1.25+**: Main language (fast, concurrent, simple)
- **Gin**: Web framework (routing, middleware, validation)
- **PostgreSQL 16**: Relational database (ACID, reliable)
- **JWT**: Stateless authentication
- **bcrypt**: Password encryption

### DevOps
- **Docker Compose**: Development environment
- **godotenv**: Environment variable management

### Why These Technologies?

**Go**: Native performance, excellent for APIs, used by Google, Uber, Netflix  
**PostgreSQL**: Ideal for financial data (decimal precision, ACID transactions)  
**Clean Architecture**: Maintainable and scalable code long-term  
**JWT**: Industry standard for REST API authentication

---

## 🔒 Security

- ✅ Passwords encrypted with bcrypt (cost factor 10)
- ✅ JWT authentication with signed tokens
- ✅ Prepared statements (SQL injection prevention)
- ✅ Input validation on all endpoints
- ✅ Environment variables for secrets
- ✅ Authentication middleware for protected routes

---

## 📁 Project Structure

```
walletflow-backend/
├── cmd/api/              # Application entry point
├── internal/
│   ├── auth/            # Authentication (JWT, login)
│   ├── user/            # User management
│   ├── database/        # PostgreSQL connection
│   ├── middleware/      # Authentication middleware
│   └── router/          # Route configuration
├── docker-compose.yml   # Docker services
├── go.mod              # Dependencies
└── README.md           # This file
```

---


## 📚 Available Endpoints

### Public (no authentication)
- `GET /health` - Health check
- `POST /users` - Register user
- `POST /auth/login` - Login

### Protected (require JWT)
- `GET /protected/test` - Authentication test

### Usage Examples

> **Note**: Full API usage examples with curl commands will be available once the application is deployed and all endpoints are implemented.

**Coming soon**

---

## 🗺️ Roadmap

### ✅ Phase 1: Authentication (Completed)
- [x] User system
- [x] JWT login
- [x] Authentication middleware
- [x] Docker Compose

### 🔄 Phase 2: Financial Management (In Progress)
- [ ] Account CRUD
- [ ] Transaction CRUD
- [ ] Categories
- [ ] Inter-account transfers
- [ ] Multi-currency

### 📅 Phase 3: Analytics
- [ ] Dashboard with metrics
- [ ] Category reports
- [ ] Trend charts
- [ ] Data export

### 🚀 Phase 4: Production
- [ ] Unit and integration tests
- [ ] CI/CD with GitHub Actions
- [ ] Cloud deployment
- [ ] Swagger documentation

### 🎨 Phase 5: Frontend
- [ ] React application
- [ ] Interactive dashboard
- [ ] Charts with Chart.js
- [ ] Responsive design

---

## 🎯 Project Goal

**WalletFlow** is an actively developed project with the goal of becoming a **functional and scalable web application** for personal finance management.

### Product Vision

Create a complete platform that allows people to:
- Manage all their finances in one place
- Make informed decisions about their money
- Achieve their financial goals
- Have full control of their data (without sharing bank credentials)

### Development Plan

1. **Robust backend** (current): REST API with Go and PostgreSQL
2. **Modern frontend**: React application with interactive dashboard
3. **Deployment**: Cloud-deployed application, accessible to real users
4. **Scalability**: Architecture prepared to grow and add new features


This is a long-term project, built with best practices from the start to ensure it can scale and evolve over time.

---

## 👤 Author

**Cristian Camilo Barrera**
- GitHub: [@your-username](https://github.com/your-username)
- LinkedIn: [Your Profile](https://linkedin.com/in/your-profile)

---

⭐ If you find this project interesting, consider giving it a star on GitHub!