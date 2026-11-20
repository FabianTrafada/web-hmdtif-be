package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Aspirasi struct {
	ID          uuid.UUID  `json:"id"`
	Body        string     `json:"body"`
	IsAnonymous bool       `json:"is_anonymous"`
	Category    string     `json:"category"`
	Status      string     `json:"status"`
	Response    string     `json:"response"`
	AssignedTo  string     `json:"assigned_to"`
	EscalatedAt *time.Time `json:"escalated_at"`
	SenatNote   string     `json:"senat_note"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	ClosedAt    *time.Time `json:"closed_at"`
}

const aspirasiColumns = `id, body, is_anonymous, category, status, response, assigned_to,
	escalated_at, senat_note, created_at, updated_at, closed_at`

func scanAspirasi(row pgx.Row) (*Aspirasi, error) {
	a := &Aspirasi{}
	err := row.Scan(&a.ID, &a.Body, &a.IsAnonymous, &a.Category, &a.Status, &a.Response,
		&a.AssignedTo, &a.EscalatedAt, &a.SenatNote, &a.CreatedAt, &a.UpdatedAt, &a.ClosedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return a, nil
}

func CreateAspirasi(ctx context.Context, db *pgxpool.Pool, a *Aspirasi) error {
	return db.QueryRow(ctx, `
		INSERT INTO aspirasi (body, is_anonymous, category)
		VALUES ($1, $2, $3)
		RETURNING `+aspirasiColumns,
		a.Body, a.IsAnonymous, a.Category).
		Scan(&a.ID, &a.Body, &a.IsAnonymous, &a.Category, &a.Status, &a.Response,
			&a.AssignedTo, &a.EscalatedAt, &a.SenatNote, &a.CreatedAt, &a.UpdatedAt, &a.ClosedAt)
}

func ListAspirasi(ctx context.Context, db *pgxpool.Pool, status string, offset, limit int) ([]Aspirasi, int64, error) {
	where := ""
	args := []any{}
	if status != "" {
		args = append(args, status)
		where = " WHERE status = $1"
	}

	var total int64
	if err := db.QueryRow(ctx, "SELECT count(*) FROM aspirasi"+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, limit, offset)
	rows, err := db.Query(ctx, `SELECT `+aspirasiColumns+` FROM aspirasi`+where+
		fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]Aspirasi, 0, limit)
	for rows.Next() {
		a, err := scanAspirasi(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *a)
	}
	return items, total, rows.Err()
}

// AspirasiPatch berisi field yang boleh diubah. Nil berarti tidak disentuh.
type AspirasiPatch struct {
	Status     *string
	Response   *string
	AssignedTo *string
	SenatNote  *string
}

func UpdateAspirasi(ctx context.Context, db *pgxpool.Pool, id uuid.UUID, p AspirasiPatch) (*Aspirasi, error) {
	sets := []string{}
	args := []any{}
	add := func(expr string, v any) {
		args = append(args, v)
		sets = append(sets, fmt.Sprintf(expr, len(args)))
	}

	if p.Status != nil {
		add("status = $%d", *p.Status)
		if *p.Status == "selesai" || *p.Status == "ditolak" {
			sets = append(sets, "closed_at = now()")
		}
	}
	if p.Response != nil {
		add("response = $%d", *p.Response)
	}
	if p.AssignedTo != nil {
		add("assigned_to = $%d", *p.AssignedTo)
	}
	if p.SenatNote != nil {
		add("senat_note = $%d", *p.SenatNote)
	}

	if len(sets) == 0 {
		return nil, errors.New("tidak ada perubahan")
	}

	args = append(args, id)
	return scanAspirasi(db.QueryRow(ctx,
		`UPDATE aspirasi SET `+strings.Join(sets, ", ")+
			fmt.Sprintf(" WHERE id = $%d RETURNING ", len(args))+aspirasiColumns, args...))
}
