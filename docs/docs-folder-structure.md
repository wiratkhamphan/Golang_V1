# 📚 Documentation Files Structure

## /docs Folder Contents

```
docs/
├── api_documentation.md      ✅ API endpoints documentation
├── README.md                 📝 Documentation overview
├── architecture.md           📝 System architecture
├── database_schema.md        📝 Database schema
├── deployment.md             📝 Deployment guide
├── development.md            📝 Development guide
└── troubleshooting.md        📝 Common issues & solutions
```

---

## 📄 README.md (Documentation Index)

```markdown
# Employee Management API - Documentation

Welcome to the Employee Management API documentation.

## 📚 Available Documentation

### For Developers
- [API Documentation](./api_documentation.md) - Complete API endpoint reference
- [Development Guide](./development.md) - Setup and development workflow
- [Architecture](./architecture.md) - System design and architecture
- [Database Schema](./database_schema.md) - Database structure and relationships

### For Operations
- [Deployment Guide](./deployment.md) - How to deploy the application
- [Troubleshooting](./troubleshooting.md) - Common issues and solutions

## 🚀 Quick Start

1. Read the [Development Guide](./development.md) for setup
2. Check [API Documentation](./api_documentation.md) for endpoints
3. See [Troubleshooting](./troubleshooting.md) if you encounter issues

## 📞 Support

For additional help, please contact the development team.
```

---

## 🏗️ architecture.md

```markdown
# System Architecture

## Overview

Employee Management API follows **Clean Architecture** principles with clear separation of concerns.

## Architecture Diagram

```
┌─────────────────────────────────────────────────┐
│                   HTTP Layer                     │
│              (Fiber Web Framework)               │
└─────────────────────────────────────────────────┘
                        │
┌─────────────────────────────────────────────────┐
│                 Controllers                      │
│        (HTTP Request/Response Handling)          │
└─────────────────────────────────────────────────┘
                        │
┌─────────────────────────────────────────────────┐
│                  Services                        │
│            (Business Logic Layer)                │
└─────────────────────────────────────────────────┘
                        │
┌─────────────────────────────────────────────────┐
│                Repositories                      │
│           (Data Access Layer)                    │
└─────────────────────────────────────────────────┘
                        │
┌─────────────────────────────────────────────────┐
│              Oracle Database 23ai                │
│            (db.freesql.com)                      │
└─────────────────────────────────────────────────┘
```

## Layer Responsibilities

### 1. Controllers Layer
- **Location:** `/controllers`
- **Purpose:** Handle HTTP requests and responses
- **Responsibilities:**
  - Parse request parameters
  - Validate input format
  - Call service layer
  - Format responses
  - Handle HTTP status codes

### 2. Services Layer
- **Location:** `/services`
- **Purpose:** Business logic implementation
- **Responsibilities:**
  - Business rules enforcement
  - Data validation
  - Transaction management
  - Orchestrate repository calls

### 3. Repositories Layer
- **Location:** `/repositories`
- **Purpose:** Database operations
- **Responsibilities:**
  - CRUD operations
  - Query execution
  - Data mapping
  - Connection management

### 4. Models Layer
- **Location:** `/models`
- **Purpose:** Data structures
- **Responsibilities:**
  - Define entity structures
  - Database mappings

### 5. DTOs Layer
- **Location:** `/dto`
- **Purpose:** Data transfer objects
- **Responsibilities:**
  - Request/Response objects
  - API contracts
  - Input validation schemas

## Data Flow

### Request Flow
```
1. HTTP Request → Routes
2. Routes → Controller
3. Controller → Validation
4. Controller → Service
5. Service → Business Logic
6. Service → Repository
7. Repository → Database
```

### Response Flow
```
1. Database → Repository
2. Repository → Service
3. Service → Controller
4. Controller → HTTP Response
```

## Design Patterns

### 1. Repository Pattern
- Abstracts data access logic
- Enables easy testing with mocks
- Centralizes database queries

### 2. Dependency Injection
```go
// Dependencies injected through constructors
empRepo := repositories.NewEmployeeRepository(db)
empService := services.NewEmployeeService(empRepo)
empController := controllers.NewEmployeeController(empService)
```

### 3. Interface-Based Design
```go
type EmployeeRepository interface {
    GetAll() ([]models.Employee, error)
    GetByID(id int) (*models.Employee, error)
    // ...
}
```

## Technology Stack

- **Language:** Go 1.21+
- **Web Framework:** Fiber v2
- **Database:** Oracle 23ai
- **Database Driver:** go-ora/v2
- **Configuration:** godotenv
- **Architecture:** Clean Architecture / Layered Architecture

## Scalability Considerations

1. **Connection Pooling**
   - Max 10 open connections
   - Max 3 idle connections
   - 5-minute connection lifetime

2. **Middleware**
   - Request logging
   - Error recovery
   - CORS support

3. **Error Handling**
   - Centralized error handling
   - Structured error responses
   - Detailed logging

## Security

- Environment-based configuration
- No hardcoded credentials
- Input validation at multiple layers
- SQL injection prevention (prepared statements)
```

---

## 💾 database_schema.md

```markdown
# Database Schema

## Oracle Database 23ai

**Service:** 23ai_34ui2 @ db.freesql.com

## Tables

### EMP (Employee)

**Description:** Stores employee information

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| EMPNO | NUMBER(4) | PRIMARY KEY | Employee number (ID) |
| ENAME | VARCHAR2(10) | NOT NULL | Employee name |
| JOB | VARCHAR2(9) | | Job title |
| DEPTNO | NUMBER(2) | FOREIGN KEY | Department number |
| SAL | NUMBER(7,2) | | Salary amount |

**SQL:**
```sql
CREATE TABLE emp (
    empno NUMBER(4) PRIMARY KEY,
    ename VARCHAR2(10) NOT NULL,
    job VARCHAR2(9),
    deptno NUMBER(2),
    sal NUMBER(7,2)
);
```

### DEPT (Department)

**Description:** Stores department information

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| DEPTNO | NUMBER(2) | PRIMARY KEY | Department number |
| DNAME | VARCHAR2(14) | | Department name |
| LOC | VARCHAR2(13) | | Location |

**SQL:**
```sql
CREATE TABLE dept (
    deptno NUMBER(2) PRIMARY KEY,
    dname VARCHAR2(14),
    loc VARCHAR2(13)
);
```

## Relationships

```
DEPT (1) ──────< (N) EMP
  │                  │
  └─ DEPTNO ────── DEPTNO
```

- One department can have many employees
- Each employee belongs to one department

## Sample Data

### Departments
```sql
INSERT INTO dept VALUES (10, 'ACCOUNTING', 'NEW YORK');
INSERT INTO dept VALUES (20, 'RESEARCH', 'DALLAS');
INSERT INTO dept VALUES (30, 'SALES', 'CHICAGO');
INSERT INTO dept VALUES (40, 'OPERATIONS', 'BOSTON');
```

### Employees
```sql
INSERT INTO emp VALUES (7369, 'SMITH', 'CLERK', 20, 800);
INSERT INTO emp VALUES (7499, 'ALLEN', 'SALESMAN', 30, 1600);
INSERT INTO emp VALUES (7521, 'WARD', 'SALESMAN', 30, 1250);
```

## Indexes

```sql
-- Primary key indexes are created automatically
CREATE INDEX idx_emp_deptno ON emp(deptno);
CREATE INDEX idx_emp_job ON emp(job);
```

## Constraints

### Business Rules
- Salary must be positive
- Salary cannot exceed 1,000,000
- Employee number must be unique
- Employee name is required

### Database Constraints
```sql
ALTER TABLE emp ADD CONSTRAINT chk_sal_positive 
    CHECK (sal > 0);

ALTER TABLE emp ADD CONSTRAINT fk_emp_dept 
    FOREIGN KEY (deptno) REFERENCES dept(deptno);
```

## Queries

### Common Queries

```sql
-- Get all employees with department info
SELECT e.empno, e.ename, e.job, e.sal, d.dname, d.loc
FROM emp e
JOIN dept d ON e.deptno = d.deptno
ORDER BY e.empno;

-- Get employees by department
SELECT * FROM emp WHERE deptno = 20;

-- Get average salary by department
SELECT d.dname, AVG(e.sal) as avg_salary
FROM emp e
JOIN dept d ON e.deptno = d.deptno
GROUP BY d.dname;

-- Get highest paid employees
SELECT * FROM emp
ORDER BY sal DESC
FETCH FIRST 5 ROWS ONLY;
```

## Migration History

| Version | Date | Description |
|---------|------|-------------|
| 001 | 2024-12 | Initial schema creation |
| 002 | 2024-12 | Sample data insertion |
```

---

## 🚀 deployment.md

```markdown
# Deployment Guide

## Prerequisites

- Go 1.21 or higher
- Oracle Database 23ai access
- Network access to db.freesql.com

## Local Development Deployment

### 1. Clone Repository
```bash
git clone <repository-url>
cd employee-management-api
```

### 2. Install Dependencies
```bash
go mod download
```

### 3. Configure Environment
```bash
# Copy .env.example to .env
cp .env.example .env

# Edit .env with your credentials
nano .env
```

### 4. Run Migrations
```bash
# Connect to Oracle database and run:
sqlplus username/password@db.freesql.com:1521/23ai_34ui2

# Execute migration files
@migrations/001_initial_schema.sql
@migrations/EMP_AND_DEPT.sql
```

### 5. Start Application
```bash
go run main.go
```

### 6. Verify Deployment
```bash
curl http://localhost:3000/health
```

## Production Deployment

### Building for Production

```bash
# Build binary
go build -o bin/emp-api main.go

# Run binary
./bin/emp-api
```

### Using Docker

**Dockerfile:**
```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o emp-api main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/emp-api .
COPY .env .env

EXPOSE 3000
CMD ["./emp-api"]
```

**Build and Run:**
```bash
# Build image
docker build -t emp-api:latest .

# Run container
docker run -p 3000:3000 --env-file .env emp-api:latest
```

### Using Docker Compose

**docker-compose.yml:**
```yaml
version: '3.8'

services:
  api:
    build: .
    ports:
      - "3000:3000"
    env_file:
      - .env
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:3000/health"]
      interval: 30s
      timeout: 10s
      retries: 3
```

**Run:**
```bash
docker-compose up -d
```

## Environment Variables

### Required
```bash
DB_USERNAME=your_username
DB_PASSWORD=your_password
DB_HOST=db.freesql.com
DB_PORT=1521
DB_SERVICE=23ai_34ui2
```

### Optional
```bash
SERVER_PORT=3000
APP_ENV=production
LOG_LEVEL=info
```

## Monitoring

### Health Check
```bash
curl http://localhost:3000/health
```

### Logs
```bash
# View application logs
tail -f logs/app.log

# Docker logs
docker logs -f <container-id>
```

## Scaling

### Horizontal Scaling
- Deploy multiple instances behind a load balancer
- Ensure database connection pool is properly configured
- Use environment-specific configuration

### Load Balancer Configuration
```nginx
upstream emp_api {
    server api1.example.com:3000;
    server api2.example.com:3000;
    server api3.example.com:3000;
}

server {
    listen 80;
    location / {
        proxy_pass http://emp_api;
    }
}
```

## Rollback Procedure

1. Stop current version
2. Deploy previous stable version
3. Verify health check
4. Monitor logs

## Security Checklist

- [ ] Environment variables configured
- [ ] No credentials in source code
- [ ] HTTPS enabled (production)
- [ ] CORS properly configured
- [ ] Input validation enabled
- [ ] Logging sensitive data disabled
```

---

## 💻 development.md

```markdown
# Development Guide

## Getting Started

### Prerequisites
- Go 1.21+
- Git
- Oracle Database access
- Code editor (VS Code recommended)

### Initial Setup

1. **Install Go:**
```bash
# macOS
brew install go

# Linux
sudo apt-get install golang

# Windows
# Download from https://golang.org/dl/
```

2. **Clone Repository:**
```bash
git clone <repository-url>
cd employee-management-api
```

3. **Install Dependencies:**
```bash
go mod download
```

4. **Setup Environment:**
```bash
cp .env.example .env
# Edit .env with your credentials
```

5. **Run Database Migrations:**
```bash
# Execute SQL files in migrations/ folder
```

6. **Run Application:**
```bash
go run main.go
```

## Project Structure

```
├── config/          # Configuration management
├── controllers/     # HTTP handlers
├── database/        # DB connection
├── docs/           # Documentation
├── dto/            # Data transfer objects
├── middleware/     # Custom middleware
├── migrations/     # Database migrations
├── models/         # Data models
├── repositories/   # Data access layer
├── routes/         # Route definitions
├── services/       # Business logic
├── tests/          # Test files
└── utils/          # Helper functions
```

## Development Workflow

### 1. Create Feature Branch
```bash
git checkout -b feature/your-feature-name
```

### 2. Write Code
- Follow Go conventions
- Add tests for new features
- Update documentation

### 3. Run Tests
```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific package
go test ./services
```

### 4. Format Code
```bash
# Format all files
go fmt ./...

# Check for issues
go vet ./...
```

### 5. Commit Changes
```bash
git add .
git commit -m "feat: add new feature"
git push origin feature/your-feature-name
```

## Coding Standards

### Go Conventions
- Use `gofmt` for formatting
- Follow effective Go guidelines
- Use meaningful variable names
- Write comments for exported functions

### Example:
```go
// GetEmployeeByID retrieves an employee by their ID
func (s *employeeService) GetEmployeeByID(id int) (*models.Employee, error) {
    if id <= 0 {
        return nil, errors.New("invalid employee ID")
    }
    return s.repo.GetByID(id)
}
```

## Testing

### Unit Tests
```go
// services/emp_service_test.go
func TestGetEmployeeByID(t *testing.T) {
    mockRepo := &MockEmployeeRepository{}
    service := NewEmployeeService(mockRepo)
    
    emp, err := service.GetEmployeeByID(1)
    assert.NoError(t, err)
    assert.NotNil(t, emp)
}
```

### Integration Tests
```go
// tests/integration/emp_api_test.go
func TestGetEmployeesAPI(t *testing.T) {
    app := setupTestApp()
    req := httptest.NewRequest("GET", "/api/v1/employees", nil)
    resp, _ := app.Test(req)
    assert.Equal(t, 200, resp.StatusCode)
}
```

## Debugging

### VS Code Launch Configuration
```json
{
    "version": "0.2.0",
    "configurations": [
        {
            "name": "Launch",
            "type": "go",
            "request": "launch",
            "mode": "auto",
            "program": "${workspaceFolder}/main.go"
        }
    ]
}
```

### Logging
```go
log.Printf("[INFO] Message here")
log.Printf("[ERROR] Error: %v", err)
log.Printf("[WARN] Warning message")
```

## Common Commands

```bash
# Run application
go run main.go

# Build binary
go build -o bin/app main.go

# Run tests
go test ./...

# Update dependencies
go mod tidy

# View dependencies
go list -m all

# Format code
go fmt ./...

# Check for issues
go vet ./...
```

## Troubleshooting

### Database Connection Issues
```bash
# Test connection
go run test_connection.go

# Check environment variables
echo $DB_USERNAME
```

### Port Already in Use
```bash
# Kill process on port 3000
lsof -ti:3000 | xargs kill -9
```

## Resources

- [Go Documentation](https://golang.org/doc/)
- [Fiber Documentation](https://docs.gofiber.io/)
- [Oracle Go Driver](https://github.com/sijms/go-ora)
```

---

## 🔧 troubleshooting.md

```markdown
# Troubleshooting Guide

## Common Issues and Solutions

### 1. Database Connection Failed

**Error:**
```
failed to connect to database: connection refused
```

**Solutions:**
- ✅ Verify database credentials in `.env`
- ✅ Check network connectivity to db.freesql.com
- ✅ Ensure Oracle service is running
- ✅ Verify port 1521 is accessible

**Test Connection:**
```bash
# Using sqlplus
sqlplus username/password@db.freesql.com:1521/23ai_34ui2

# Using telnet
telnet db.freesql.com 1521
```

---

### 2. Port Already in Use

**Error:**
```
bind: address already in use
```

**Solutions:**
```bash
# Find process using port 3000
lsof -ti:3000

# Kill the process
lsof -ti:3000 | xargs kill -9

# Or change SERVER_PORT in .env
SERVER_PORT=3001
```

---

### 3. Module Not Found

**Error:**
```
cannot find module providing package
```

**Solutions:**
```bash
# Download dependencies
go mod download

# Tidy up modules
go mod tidy

# Update specific package
go get github.com/gofiber/fiber/v2@latest
```

---

### 4. SQL Syntax Error

**Error:**
```
ORA-00942: table or view does not exist
```

**Solutions:**
- ✅ Run migration scripts
- ✅ Verify table names (case-sensitive)
- ✅ Check schema ownership
- ✅ Confirm you're connected to correct database

```bash
# Check if table exists
SELECT * FROM user_tables WHERE table_name = 'EMP';
```

---

### 5. Invalid Employee ID Format

**Error:**
```json
{
  "success": false,
  "error": "Invalid employee ID format"
}
```

**Solutions:**
- ✅ Ensure ID is a number: `/employees/7369` not `/employees/abc`
- ✅ Check API endpoint URL
- ✅ Verify request method

---

### 6. Validation Errors

**Error:**
```json
{
  "success": false,
  "error": "salary must be greater than 0"
}
```

**Common Validation Issues:**
- Salary ≤ 0
- Salary > 1,000,000
- Empty employee name
- Invalid department number
- Negative or zero ID

**Solution:** Check request body matches validation rules

---

### 7. CORS Issues

**Error (Browser):**
```
Access to fetch blocked by CORS policy
```

**Solutions:**
- ✅ CORS is enabled in the application
- ✅ Check if making request from correct origin
- ✅ Verify Content-Type header

---

### 8. Environment Variables Not Loaded

**Error:**
```
DB_PASSWORD is required
```

**Solutions:**
```bash
# Verify .env file exists
ls -la .env

# Check file contents
cat .env

# Ensure file is in project root
pwd
ls -la

# Try loading explicitly
export $(cat .env | xargs)
```

---

### 9. High Memory Usage

**Symptoms:**
- Slow API responses
- Application crashes

**Solutions:**
```go
// Check connection pool settings in database/oracle.go
db.SetMaxOpenConns(10)    // Reduce if needed
db.SetMaxIdleConns(3)     // Reduce if needed
```

---

### 10. Logs Not Showing

**Solutions:**
```bash
# Check LOG_LEVEL in .env
LOG_LEVEL=info  # or debug

# Ensure logging middleware is active
# Check middleware/logger.go is imported
```

---

## Debugging Steps

### 1. Check Health Endpoint
```bash
curl http://localhost:3000/health
```

### 2. Check Logs
```bash
# Application logs
tail -f logs/app.log

# Or standard output
go run main.go
```

### 3. Test Database Connection
```bash
# Create test file: test_db.go
package main

import (
    "golang/config"
    "golang/database"
    "log"
)

func main() {
    config.LoadConfig()
    db, err := database.InitDB()
    if err != nil {
        log.Fatal(err)
    }
    log.Println("✅ Database connected!")
    db.Close()
}
```

### 4. Verify Environment
```bash
# Check Go version
go version

# Check environment variables
env | grep DB_

# Check dependencies
go list -m all
```

---

## Getting Help

### Debug Checklist
- [ ] Check application logs
- [ ] Verify .env configuration
- [ ] Test database connection
- [ ] Confirm port availability
- [ ] Validate request format
- [ ] Check API documentation

### Useful Commands
```bash
# View all environment variables
printenv

# Test specific endpoint
curl -v http://localhost:3000/api/v1/employees

# Check application process
ps aux | grep emp-api

# View network connections
netstat -an | grep 3000
```

---

## Error Code Reference

| Status Code | Meaning | Common Cause |
|-------------|---------|--------------|
| 400 | Bad Request | Invalid input/validation error |
| 404 | Not Found | Resource doesn't exist |
| 500 | Internal Error | Database/server error |

---

## Contact Support

If issues persist:
1. Gather error logs
2. Document reproduction steps
3. Check similar issues in documentation
4. Contact development team
```

---

## 📋 Summary

All documentation files created:

1. ✅ **README.md** - Documentation index
2. ✅ **api_documentation.md** - Complete API reference  
3. ✅ **architecture.md** - System design
4. ✅ **database_schema.md** - Database structure
5. ✅ **deployment.md** - Deployment guide
6. ✅ **development.md** - Development workflow
7. ✅ **troubleshooting.md** - Problem solving

ต้องการไฟล์เอกสารอื่นเพิ่มเติมไหมครับ? 📚