package repositories

import (
	"database/sql"
	"golang/models"
	"log"
	"time"
)

type EmployeeRepository interface {
	GetAll() ([]models.Employee, error)
	GetByID(id int) (*models.Employee, error)
	UpdateSalary(id int, salary float64) error
	Create(emp *models.Employee) error
	Delete(id int) error
}

type employeeRepository struct {
	db *sql.DB
}

func NewEmployeeRepository(db *sql.DB) EmployeeRepository {
	return &employeeRepository{db: db}
}

func (r *employeeRepository) GetAll() ([]models.Employee, error) {
	start := time.Now()

	rows, err := r.db.Query(`
		SELECT empno, ename, job, deptno, sal 
		FROM emp 
		ORDER BY empno
	`)
	if err != nil {
		log.Printf("[ERROR] Repository.GetAll failed: %v", err)
		return nil, err
	}
	defer rows.Close()

	var employees []models.Employee
	for rows.Next() {
		var emp models.Employee
		if err := rows.Scan(&emp.ID, &emp.Ename, &emp.Job, &emp.DeptNo, &emp.Sal); err != nil {
			log.Printf("[ERROR] Scan failed: %v", err)
			continue
		}
		employees = append(employees, emp)
	}

	if err := rows.Err(); err != nil {
		log.Printf("[ERROR] Rows iteration error: %v", err)
		return nil, err
	}

	log.Printf("[INFO] Repository.GetAll: %d records in %v", len(employees), time.Since(start))
	return employees, nil
}

func (r *employeeRepository) GetByID(id int) (*models.Employee, error) {
	start := time.Now()

	var emp models.Employee
	err := r.db.QueryRow(`
		SELECT empno, ename, job, deptno, sal
		FROM emp
		WHERE empno = :1
	`, id).Scan(&emp.ID, &emp.Ename, &emp.Job, &emp.DeptNo, &emp.Sal)

	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("[WARN] Repository.GetByID: employee %d not found", id)
		} else {
			log.Printf("[ERROR] Repository.GetByID failed: %v", err)
		}
		return nil, err
	}

	log.Printf("[INFO] Repository.GetByID: found employee %d in %v", id, time.Since(start))
	return &emp, nil
}

func (r *employeeRepository) UpdateSalary(id int, salary float64) error {
	start := time.Now()

	result, err := r.db.Exec(`
		UPDATE emp 
		SET sal = :1 
		WHERE empno = :2
	`, salary, id)

	if err != nil {
		log.Printf("[ERROR] Repository.UpdateSalary failed: %v", err)
		return err
	}

	rowsAff, err := result.RowsAffected()
	if err != nil {
		log.Printf("[ERROR] Failed to get rows affected: %v", err)
		return err
	}

	if rowsAff == 0 {
		log.Printf("[WARN] Repository.UpdateSalary: employee %d not found", id)
		return sql.ErrNoRows
	}

	log.Printf("[INFO] Repository.UpdateSalary: updated employee %d in %v", id, time.Since(start))
	return nil
}

func (r *employeeRepository) Create(emp *models.Employee) error {
	start := time.Now()

	result, err := r.db.Exec(`
		INSERT INTO emp (empno, ename, job, deptno, sal)
		VALUES (:1, :2, :3, :4, :5)
	`, emp.ID, emp.Ename, emp.Job, emp.DeptNo, emp.Sal)

	if err != nil {
		log.Printf("[ERROR] Repository.Create failed: %v", err)
		return err
	}

	rowsAff, _ := result.RowsAffected()
	log.Printf("[INFO] Repository.Create: created employee %d, rows affected: %d in %v",
		emp.ID, rowsAff, time.Since(start))

	return nil
}

func (r *employeeRepository) Delete(id int) error {
	start := time.Now()

	result, err := r.db.Exec(`DELETE FROM emp WHERE empno = :1`, id)
	if err != nil {
		log.Printf("[ERROR] Repository.Delete failed: %v", err)
		return err
	}

	rowsAff, err := result.RowsAffected()
	if err != nil {
		log.Printf("[ERROR] Failed to get rows affected: %v", err)
		return err
	}

	if rowsAff == 0 {
		log.Printf("[WARN] Repository.Delete: employee %d not found", id)
		return sql.ErrNoRows
	}

	log.Printf("[INFO] Repository.Delete: deleted employee %d in %v", id, time.Since(start))
	return nil
}
