package research

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Register(mux *http.ServeMux, db *pgxpool.Pool) {
	repo := newRepository(db)
	svc := newService(repo)
	h := newHandler(svc)

	h.Routes(mux)
}
