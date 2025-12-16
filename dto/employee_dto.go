package dto

type EmployeeResponse struct {
	ID     int     `json:"empno"`
	Name   string  `json:"ename"`
	Job    string  `json:"job"`
	Dept   int     `json:"deptno"`
	Salary float64 `json:"sal"`
}

type UpdateSalaryRequest struct {
	ID        int     `json:"id" validate:"required,gt=0"`
	NewSalary float64 `json:"new_salary" validate:"required,gt=0"`
}

type CreateEmployeeRequest struct {
	Name   string  `json:"ename" validate:"required"`
	Job    string  `json:"job" validate:"required"`
	DeptNo int     `json:"deptno" validate:"required,gt=0"`
	Salary float64 `json:"sal" validate:"required,gt=0"`
}

type EmployeeListResponse struct {
	Employees []EmployeeResponse `json:"employees"`
	Count     int                `json:"count"`
}
