package research

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type repository struct {
	db *pgxpool.Pool
}

func newRepository(db *pgxpool.Pool) *repository {
	return &repository{db: db}
}

func (r *repository) insert(ctx context.Context, research Research) error {
	query := `
	insert into research (name, publication, abstract, short, url, doi, keywords, authors)
	values ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		research.Name,
		research.Publication,
		research.Abstract,
		research.Short,
		research.URL,
		research.DOI,
		research.Keywords,
		research.Authors,
	)
	return err
}

func (r *repository) retrive(ctx context.Context) ([]Research, error) {
	query := "SELECT * FROM research"

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	research := make([]Research, 0)
	for rows.Next() {
		var r Research
		if err := rows.Scan(
			&r.ID, &r.Name, &r.Publication, &r.Abstract, &r.Short, &r.URL, &r.DOI, &r.Keywords, &r.Authors,
		); err != nil {
			return nil, err
		}
		research = append(research, r)
	}

	return research, nil
}
