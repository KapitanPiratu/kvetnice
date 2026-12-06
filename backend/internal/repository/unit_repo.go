package repository

import (
	"database/sql"
	"kvetnice/backend/internal/models"
)

type UnitRepository struct {
	db *sql.DB
}

func NewUnitRepository(db *sql.DB) *UnitRepository {
	return &UnitRepository{db: db}
}

func (r *UnitRepository) GetAll() ([]models.Unit, error) {
	query := "SELECT * FROM unit"

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	units := []models.Unit{}

	for rows.Next() {
		var u models.Unit
		err := rows.Scan(&u.ID, &u.Name, &u.BannerUrl, &u.DescriptionMD, &u.URLSlug)
		if err != nil {
			return nil, err
		}

		units = append(units, u)
	}

	return units, rows.Err()
}
