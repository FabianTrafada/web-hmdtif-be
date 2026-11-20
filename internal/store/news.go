package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type News struct {
	ID          uuid.UUID  `json:"id"`
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Excerpt     string     `json:"excerpt"`
	Body        string     `json:"body,omitempty"`
	ImageURL    string     `json:"image_url"`
	Category    string     `json:"category"`
	IsFeatured  bool       `json:"is_featured"`
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"published_at"`
	AuthorID    *uuid.UUID `json:"author_id"`
	ClickCount  int64      `json:"click_count"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// newsListColumns sengaja tanpa body: list tidak perlu ikut mengangkut isi
// berita penuh.
const newsListColumns = `id, slug, title, excerpt, image_url, category, is_featured,
	status, published_at, author_id, click_count, created_at, updated_at`

const newsColumns = newsListColumns + `, body`

type NewsFilter struct {
	Category string
	Q        string
	Offset   int
	Limit    int
}

func scanNews(row pgx.Row, withBody bool) (*News, error) {
	n := &News{}
	dest := []any{&n.ID, &n.Slug, &n.Title, &n.Excerpt, &n.ImageURL, &n.Category,
		&n.IsFeatured, &n.Status, &n.PublishedAt, &n.AuthorID, &n.ClickCount,
		&n.CreatedAt, &n.UpdatedAt}
	if withBody {
		dest = append(dest, &n.Body)
	}
	if err := row.Scan(dest...); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return n, nil
}

func ListNews(ctx context.Context, db *pgxpool.Pool, f NewsFilter) ([]News, int64, error) {
	where := []string{"status = 'published'"}
	args := []any{}

	if f.Category != "" {
		args = append(args, f.Category)
		where = append(where, fmt.Sprintf("category = $%d", len(args)))
	}
	if f.Q != "" {
		args = append(args, "%"+f.Q+"%")
		where = append(where, fmt.Sprintf("title ILIKE $%d", len(args)))
	}
	cond := strings.Join(where, " AND ")

	var total int64
	if err := db.QueryRow(ctx, "SELECT count(*) FROM news WHERE "+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, f.Limit, f.Offset)
	rows, err := db.Query(ctx, `SELECT `+newsListColumns+` FROM news WHERE `+cond+
		fmt.Sprintf(" ORDER BY published_at DESC NULLS LAST, created_at DESC LIMIT $%d OFFSET $%d",
			len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]News, 0, f.Limit)
	for rows.Next() {
		n, err := scanNews(rows, false)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *n)
	}
	return items, total, rows.Err()
}

func GetNewsBySlug(ctx context.Context, db *pgxpool.Pool, slug string) (*News, error) {
	return scanNews(db.QueryRow(ctx,
		`SELECT `+newsColumns+` FROM news WHERE slug = $1 AND status = 'published'`, slug), true)
}

func CreateNews(ctx context.Context, db *pgxpool.Pool, n *News) error {
	base := slugify(n.Title)
	for attempt := 1; attempt <= 20; attempt++ {
		n.Slug = slugCandidate(base, attempt)
		err := db.QueryRow(ctx, `
			INSERT INTO news (slug, title, excerpt, body, image_url, category, is_featured, status, published_at, author_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8,
			        COALESCE($9, CASE WHEN $8 = 'published' THEN now() END), $10)
			RETURNING id, published_at, created_at, updated_at`,
			n.Slug, n.Title, n.Excerpt, n.Body, n.ImageURL, n.Category, n.IsFeatured,
			n.Status, n.PublishedAt, n.AuthorID).
			Scan(&n.ID, &n.PublishedAt, &n.CreatedAt, &n.UpdatedAt)
		if isUniqueViolation(err) {
			continue
		}
		return err
	}
	return errors.New("gagal membuat slug unik")
}

// NewsPatch berisi field yang boleh diubah. Nil berarti tidak disentuh.
type NewsPatch struct {
	Title       *string
	Excerpt     *string
	Body        *string
	ImageURL    *string
	Category    *string
	IsFeatured  *bool
	Status      *string
	PublishedAt *time.Time
}

func UpdateNews(ctx context.Context, db *pgxpool.Pool, id uuid.UUID, p NewsPatch) (*News, error) {
	var base string
	if p.Title != nil {
		base = slugify(*p.Title)
	}
	for attempt := 1; attempt <= 20; attempt++ {
		sets := []string{}
		args := []any{}
		add := func(expr string, v any) {
			args = append(args, v)
			sets = append(sets, fmt.Sprintf(expr, len(args)))
		}

		if p.Title != nil {
			add("title = $%d", *p.Title)
			add("slug = $%d", slugCandidate(base, attempt))
		}
		if p.Excerpt != nil {
			add("excerpt = $%d", *p.Excerpt)
		}
		if p.Body != nil {
			add("body = $%d", *p.Body)
		}
		if p.ImageURL != nil {
			add("image_url = $%d", *p.ImageURL)
		}
		if p.Category != nil {
			add("category = $%d", *p.Category)
		}
		if p.IsFeatured != nil {
			add("is_featured = $%d", *p.IsFeatured)
		}
		if p.Status != nil {
			add("status = $%d", *p.Status)
		}
		switch {
		case p.PublishedAt != nil:
			add("published_at = $%d", *p.PublishedAt)
		case p.Status != nil && *p.Status == "published":
			sets = append(sets, "published_at = COALESCE(published_at, now())")
		}

		if len(sets) == 0 {
			return nil, errors.New("tidak ada perubahan")
		}

		args = append(args, id)
		n, err := scanNews(db.QueryRow(ctx,
			`UPDATE news SET `+strings.Join(sets, ", ")+
				fmt.Sprintf(" WHERE id = $%d RETURNING ", len(args))+newsColumns, args...), true)
		if isUniqueViolation(err) {
			continue
		}
		return n, err
	}
	return nil, errors.New("gagal membuat slug unik")
}

func DeleteNews(ctx context.Context, db *pgxpool.Pool, id uuid.UUID) error {
	tag, err := db.Exec(ctx, `DELETE FROM news WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// slugify: lowercase, non-alfanumerik jadi satu '-', duplikat dipotong.
func slugify(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
			continue
		}
		if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "berita"
	}
	return out
}

func slugCandidate(base string, attempt int) string {
	if attempt <= 1 {
		return base
	}
	return fmt.Sprintf("%s-%d", base, attempt)
}
