package models

type Employee struct {
	ID     int     `json:"empno" db:"empno"`
	Ename  string  `json:"ename" db:"ename"`
	Job    string  `json:"job" db:"job"`
	DeptNo int     `json:"deptno" db:"deptno"`
	Sal    float64 `json:"sal" db:"sal"`
}
