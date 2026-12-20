package repository

import (
	"backend/internal/register/model"
	"context"
	"database/sql"
)

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

func (r *Repository) NewCustomer(ctx context.Context, c model.Customer) (int64, error) {

	sqlStmt := `INSERT INTO customers (first_name, last_name,email,  phone_no,profile_base64, birth_date,occupation_id) 
			VALUES (?, ?, ?, ?, ?, ?, ?)`

	result, err := r.DB.ExecContext(ctx, sqlStmt, c.FirstName, c.LastName, c.Email, c.PhoneNo, c.ProfileBase64, c.BirthDate, c.OccuptionId)

	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func (r *Repository) FindCustomerExsit(ctx context.Context, email string) (int64, error) {

	sqlStmt := `SELECT COUNT(1) FROM customers WHERE  email = ? `

	var count int64

	err := r.DB.QueryRowContext(ctx, sqlStmt, email).Scan(&count)

	if err != nil {
		return 0, err
	}

	return count, nil
}
