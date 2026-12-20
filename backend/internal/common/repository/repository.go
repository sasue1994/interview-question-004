package repository

import (
	"backend/internal/common/model"
	"context"
	"database/sql"
)

type CommonRepository struct {
	DB *sql.DB
}

func NewCommonRepository(db *sql.DB) *CommonRepository {
	return &CommonRepository{DB: db}
}

func (r *CommonRepository) FindCommonCode(ctx context.Context, group string) ([]model.CommonResponse, error) {

	sqlStmt := `SELECT id, groupCode, code,  IFNULL(description_th, ''), IFNULL(description_en, '') FROM CommonCode WHERE groupCode = ?`

	rows, err := r.DB.QueryContext(ctx, sqlStmt, group)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	result := make([]model.CommonResponse, 0)

	for rows.Next() {

		var data model.CommonResponse

		err = rows.Scan(
			&data.ID,
			&data.Group,
			&data.Code,
			&data.DescriptionTh,
			&data.DescriptionEng,
		)

		if err != nil {
			return nil, err
		}

		result = append(result, data)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
