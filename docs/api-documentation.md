# 📚 Employee Management API Documentation

## 📖 Overview
RESTful API for managing employee data using Go, Fiber, and Oracle Database 23ai.

**Version:** 1.0  
**Base URL:** `http://localhost:3000`  
**Environment:** Development

---

## 🔗 Endpoints

### Base URLs
```
Production:  http://localhost:3000
Health:      http://localhost:3000/health
API v1:      http://localhost:3000/api/v1
```

---

## 🏥 Health Check

### Check API Status
**Endpoint:** `GET /health`

**Description:** Check if the API server is running and healthy.

**Response:**
```json
{
  "status": "ok",
  "environment": "development",
  "service": "Employee Management API"
}
```

**Example:**
```bash
curl http://localhost:3000/health
```

---

## 👥 Employee Endpoints

### 1. Get All Employees

**Endpoint:** `GET /api/v1/employees`

**Description:** Retrieve a list of all employees.

**Response:**
```json
{
  "success": true,
  "data": {
    "employees": [
      {
        "empno": 7369,
        "ename": "SMITH",
        "job": "CLERK",
        "deptno": 20,
        "sal": 800
      },
      {
        "empno": 7499,
        "ename": "ALLEN",
        "job": "SALESMAN",
        "deptno": 30,
        "sal": 1600
      }
    ],
    "count": 2
  }
}
```

**Status Codes:**
- `200 OK` - Success
- `500 Internal Server Error` - Database error

**Example:**
```bash
curl http://localhost:3000/api/v1/employees
```

---

### 2. Get Employee by ID

**Endpoint:** `GET /api/v1/employees/:id`

**Description:** Retrieve a single employee by their ID.

**Path Parameters:**
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| id | integer | Yes | Employee ID |

**Response (Success):**
```json
{
  "success": true,
  "data": {
    "employee": {
      "empno": 7369,
      "ename": "SMITH",
      "job": "CLERK",
      "deptno": 20,
      "sal": 800
    }
  }
}
```

**Response (Not Found):**
```json
{
  "success": false,
  "error": "Employee not found"
}
```

**Status Codes:**
- `200 OK` - Employee found
- `400 Bad Request` - Invalid ID format
- `404 Not Found` - Employee not found
- `500 Internal Server Error` - Database error

**Examples:**
```bash
# Get employee with ID 7369
curl http://localhost:3000/api/v1/employees/7369

# Invalid ID format
curl http://localhost:3000/api/v1/employees/abc
# Response: {"success": false, "error": "Invalid employee ID format"}
```

---

### 3. Create Employee

**Endpoint:** `POST /api/v1/employees`

**Description:** Create a new employee.

**Request Body:**
```json
{
  "ename": "JOHN DOE",
  "job": "MANAGER",
  "deptno": 10,
  "sal": 50000
}
```

**Request Fields:**
| Field | Type | Required | Constraints | Description |
|-------|------|----------|-------------|-------------|
| ename | string | Yes | Non-empty | Employee name |
| job | string | Yes | Non-empty | Job title |
| deptno | integer | Yes | > 0 | Department number |
| sal | number | Yes | > 0, <= 1,000,000 | Salary |

**Response (Success):**
```json
{
  "success": true,
  "message": "Employee created successfully",
  "data": {
    "empno": 8000,
    "ename": "JOHN DOE",
    "job": "MANAGER",
    "deptno": 10,
    "sal": 50000
  }
}
```

**Response (Validation Error):**
```json
{
  "success": false,
  "error": "employee name is required"
}
```

**Status Codes:**
- `201 Created` - Employee created successfully
- `400 Bad Request` - Validation error or invalid input
- `500 Internal Server Error` - Database error

**Examples:**
```bash
# Create new employee
curl -X POST http://localhost:3000/api/v1/employees \
  -H "Content-Type: application/json" \
  -d '{
    "ename": "JOHN DOE",
    "job": "MANAGER",
    "deptno": 10,
    "sal": 50000
  }'

# Invalid salary (too high)
curl -X POST http://localhost:3000/api/v1/employees \
  -H "Content-Type: application/json" \
  -d '{
    "ename": "JANE DOE",
    "job": "CEO",
    "deptno": 10,
    "sal": 2000000
  }'
# Response: {"success": false, "error": "salary exceeds maximum allowed (1,000,000)"}
```

---

### 4. Update Employee Salary

**Endpoint:** `PUT /api/v1/employees/salary`

**Description:** Update an employee's salary.

**Request Body:**
```json
{
  "id": 7369,
  "new_salary": 1200
}
```

**Request Fields:**
| Field | Type | Required | Constraints | Description |
|-------|------|----------|-------------|-------------|
| id | integer | Yes | > 0 | Employee ID |
| new_salary | number | Yes | > 0, <= 1,000,000 | New salary amount |

**Response (Success):**
```json
{
  "success": true,
  "message": "Salary updated successfully",
  "data": {
    "id": 7369,
    "salary": 1200
  }
}
```

**Response (Not Found):**
```json
{
  "success": false,
  "error": "Employee not found"
}
```

**Response (Validation Error):**
```json
{
  "success": false,
  "error": "invalid salary: must be greater than 0"
}
```

**Status Codes:**
- `200 OK` - Salary updated successfully
- `400 Bad Request` - Validation error or invalid input
- `404 Not Found` - Employee not found
- `500 Internal Server Error` - Database error

**Examples:**
```bash
# Update salary
curl -X PUT http://localhost:3000/api/v1/employees/salary \
  -H "Content-Type: application/json" \
  -d '{
    "id": 7369,
    "new_salary": 1200
  }'

# Invalid ID
curl -X PUT http://localhost:3000/api/v1/employees/salary \
  -H "Content-Type: application/json" \
  -d '{
    "id": -1,
    "new_salary": 1200
  }'
# Response: {"success": false, "error": "invalid ID: must be greater than 0"}

# Salary too high
curl -X PUT http://localhost:3000/api/v1/employees/salary \
  -H "Content-Type: application/json" \
  -d '{
    "id": 7369,
    "new_salary": 2000000
  }'
# Response: {"success": false, "error": "salary exceeds maximum allowed (1,000,000)"}
```

---

### 5. Delete Employee

**Endpoint:** `DELETE /api/v1/employees/:id`

**Description:** Delete an employee by ID.

**Path Parameters:**
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| id | integer | Yes | Employee ID to delete |

**Response (Success):**
```json
{
  "success": true,
  "message": "Employee deleted successfully"
}
```

**Response (Not Found):**
```json
{
  "success": false,
  "error": "Employee not found"
}
```

**Status Codes:**
- `200 OK` - Employee deleted successfully
- `400 Bad Request` - Invalid ID format
- `404 Not Found` - Employee not found
- `500 Internal Server Error` - Database error

**Examples:**
```bash
# Delete employee
curl -X DELETE http://localhost:3000/api/v1/employees/7369

# Delete non-existent employee
curl -X DELETE http://localhost:3000/api/v1/employees/99999
# Response: {"success": false, "error": "Employee not found"}
```

---

## 📋 Response Format

All API responses follow a consistent format:

### Success Response
```json
{
  "success": true,
  "data": { ... },
  "message": "Optional success message"
}
```

### Error Response
```json
{
  "success": false,
  "error": "Error message describing what went wrong"
}
```

---

## ⚠️ Error Codes

| Status Code | Description |
|-------------|-------------|
| 200 | OK - Request successful |
| 201 | Created - Resource created successfully |
| 400 | Bad Request - Invalid input or validation error |
| 404 | Not Found - Resource not found |
| 500 | Internal Server Error - Server or database error |

---

## 🔒 Validation Rules

### Employee ID
- Must be a positive integer (> 0)
- Cannot be empty or null

### Employee Name
- Required field
- Cannot be empty string

### Job Title
- Required field
- Cannot be empty string

### Department Number
- Must be a positive integer (> 0)
- Required field

### Salary
- Must be greater than 0
- Cannot exceed 1,000,000
- Required field

---

## 🧪 Testing Examples

### Using cURL

```bash
# 1. Health Check
curl http://localhost:3000/health

# 2. Get all employees
curl http://localhost:3000/api/v1/employees

# 3. Get specific employee
curl http://localhost:3000/api/v1/employees/7369

# 4. Create employee
curl -X POST http://localhost:3000/api/v1/employees \
  -H "Content-Type: application/json" \
  -d '{
    "ename": "TEST USER",
    "job": "ANALYST",
    "deptno": 20,
    "sal": 45000
  }'

# 5. Update salary
curl -X PUT http://localhost:3000/api/v1/employees/salary \
  -H "Content-Type: application/json" \
  -d '{
    "id": 7369,
    "new_salary": 1500
  }'

# 6. Delete employee
curl -X DELETE http://localhost:3000/api/v1/employees/8000
```

### Using Postman

1. **Import Collection:**
   - Create new collection "Employee Management API"
   - Set base URL: `http://localhost:3000`

2. **Configure Requests:**
   - Set Content-Type header to `application/json` for POST/PUT requests
   - Add request body in raw JSON format

3. **Environment Variables:**
   ```json
   {
     "base_url": "http://localhost:3000",
     "api_version": "v1"
   }
   ```

### Using HTTPie

```bash
# Get all employees
http GET http://localhost:3000/api/v1/employees

# Create employee
http POST http://localhost:3000/api/v1/employees \
  ename="JANE SMITH" \
  job="DEVELOPER" \
  deptno:=10 \
  sal:=60000

# Update salary
http PUT http://localhost:3000/api/v1/employees/salary \
  id:=7369 \
  new_salary:=1800
```

---

## 📊 Sample Data

### Departments (Reference)
```
DEPTNO | DNAME      | LOC
-------|------------|----------
10     | ACCOUNTING | NEW YORK
20     | RESEARCH   | DALLAS
30     | SALES      | CHICAGO
40     | OPERATIONS | BOSTON
```

### Sample Employees
```json
[
  {
    "empno": 7369,
    "ename": "SMITH",
    "job": "CLERK",
    "deptno": 20,
    "sal": 800
  },
  {
    "empno": 7499,
    "ename": "ALLEN",
    "job": "SALESMAN",
    "deptno": 30,
    "sal": 1600
  },
  {
    "empno": 7521,
    "ename": "WARD",
    "job": "SALESMAN",
    "deptno": 30,
    "sal": 1250
  }
]
```

---

## 🔧 Configuration

### Environment Variables
```bash
DB_USERNAME=WIRAT0KHAMPHAN_SCHEMA_LM1DV
DB_PASSWORD=KOXUARRM9RL4VMBYY3QR5SKQWM4$tB
DB_HOST=db.freesql.com
DB_PORT=1521
DB_SERVICE=23ai_34ui2
DB_CONNECTION=oracle
SERVER_PORT=3000
APP_ENV=development
LOG_LEVEL=info
```

### Server Configuration
- **Host:** localhost
- **Port:** 3000
- **CORS:** Enabled (allows all origins)
- **Max Request Size:** Default Fiber limit

---

## 📝 Logging

The API logs all requests with the following information:
```
[METHOD] PATH - STATUS_CODE - DURATION - IP_ADDRESS
```

Example:
```
[GET] /api/v1/employees - 200 - 45.2ms - IP: 127.0.0.1
[PUT] /api/v1/employees/salary - 200 - 23.1ms - IP: 127.0.0.1
[ERROR] Repository.GetByID failed: sql: no rows in result set
```

---

## 🚀 Getting Started

1. **Install dependencies:**
   ```bash
   go mod tidy
   ```

2. **Configure environment:**
   - Copy `.env.example` to `.env`
   - Update database credentials

3. **Run the server:**
   ```bash
   go run main.go
   ```

4. **Verify it's running:**
   ```bash
   curl http://localhost:3000/health
   ```

---

## 📞 Support

For issues or questions:
- Check logs for detailed error messages
- Verify database connection
- Ensure all required fields are provided
- Validate input data format

---

## 📄 License

MIT License - See LICENSE file for details

---

**Last Updated:** December 2024  
**API Version:** 1.0  
**Database:** Oracle 23ai on FreeSQLDatabase