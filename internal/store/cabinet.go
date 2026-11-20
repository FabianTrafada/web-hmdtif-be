package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Struct Model Data ───────────────────────────────────────────────────────

type Department struct {
	ID          uuid.UUID `json:"id"`
	Slug        string    `json:"slug"`
	Name        string    `json:"name"`
	Badge       string    `json:"badge"`
	Description string    `json:"description"`
	IconURL     string    `json:"icon_url"`
	SortOrder   int       `json:"sort_order"`
}

type Staff struct {
	ID           uuid.UUID `json:"id"`
	DepartmentID uuid.UUID `json:"department_id"`
	Name         string    `json:"name"`
	Initials     string    `json:"initials"`
	Position     string    `json:"position"`
	BatchYear    *string   `json:"batch_year"`
	Instagram    *string   `json:"instagram"`
	Linkedin     *string   `json:"linkedin"`
	PhotoURL     *string   `json:"photo_url"`
	SortOrder    int       `json:"sort_order"`
}

type FokusKerja struct {
	ID        uuid.UUID `json:"id"`
	BidangID  uuid.UUID `json:"bidang_id"`
	IconURL   *string   `json:"icon_url"`
	Text      string    `json:"text"`
	SortOrder int       `json:"sort_order"`
}

type Bidang struct {
	ID           uuid.UUID    `json:"id"`
	DepartmentID uuid.UUID    `json:"department_id"`
	Title        string       `json:"title"`
	SortOrder    int          `json:"sort_order"`
	FokusKerja   []FokusKerja `json:"fokus_kerja,omitempty"`
}

type ProgramKerja struct {
	ID           uuid.UUID  `json:"id"`
	DepartmentID uuid.UUID  `json:"department_id"`
	BidangID     *uuid.UUID `json:"bidang_id"`
	Name         string     `json:"name"`
	SortOrder    int        `json:"sort_order"`
}

// CabinetDepartment merepresentasikan struktur bersarang untuk GET /api/cabinet.
type CabinetDepartment struct {
	Department
	Staff        []Staff        `json:"staff"`
	Bidang       []Bidang       `json:"bidang"`
	ProgramKerja []ProgramKerja `json:"program_kerja"`
}

// ─── Struct Input Tulis (POST & PATCH) ───────────────────────────────────────

type UpdateDepartmentInput struct {
	Slug        *string `json:"slug,omitempty"`
	Name        *string `json:"name,omitempty"`
	Badge       *string `json:"badge,omitempty"`
	Description *string `json:"description,omitempty"`
	IconURL     *string `json:"icon_url,omitempty"`
	SortOrder   *int    `json:"sort_order,omitempty"`
}

type CreateStaffInput struct {
	DepartmentID uuid.UUID `json:"department_id"`
	Name         string    `json:"name"`
	Initials     string    `json:"initials"`
	Position     string    `json:"position"`
	BatchYear    *string   `json:"batch_year,omitempty"`
	Instagram    *string   `json:"instagram,omitempty"`
	Linkedin     *string   `json:"linkedin,omitempty"`
	PhotoURL     *string   `json:"photo_url,omitempty"`
	SortOrder    int       `json:"sort_order"`
}

type UpdateStaffInput struct {
	DepartmentID *uuid.UUID `json:"department_id,omitempty"`
	Name         *string    `json:"name,omitempty"`
	Initials     *string    `json:"initials,omitempty"`
	Position     *string    `json:"position,omitempty"`
	BatchYear    *string    `json:"batch_year,omitempty"`
	Instagram    *string    `json:"instagram,omitempty"`
	Linkedin     *string    `json:"linkedin,omitempty"`
	PhotoURL     *string    `json:"photo_url,omitempty"`
	SortOrder    *int       `json:"sort_order,omitempty"`
}

type CreateBidangInput struct {
	DepartmentID uuid.UUID `json:"department_id"`
	Title        string    `json:"title"`
	SortOrder    int       `json:"sort_order"`
}

type UpdateBidangInput struct {
	DepartmentID *uuid.UUID `json:"department_id,omitempty"`
	Title        *string    `json:"title,omitempty"`
	SortOrder    *int       `json:"sort_order,omitempty"`
}

type CreateFokusKerjaInput struct {
	BidangID  uuid.UUID `json:"bidang_id"`
	IconURL   *string   `json:"icon_url,omitempty"`
	Text      string    `json:"text"`
	SortOrder int       `json:"sort_order"`
}

type UpdateFokusKerjaInput struct {
	BidangID  *uuid.UUID `json:"bidang_id,omitempty"`
	IconURL   *string    `json:"icon_url,omitempty"`
	Text      *string    `json:"text,omitempty"`
	SortOrder *int       `json:"sort_order,omitempty"`
}

type CreateProgramKerjaInput struct {
	DepartmentID uuid.UUID  `json:"department_id"`
	BidangID     *uuid.UUID `json:"bidang_id,omitempty"`
	Name         string     `json:"name"`
	SortOrder    int        `json:"sort_order"`
}

type UpdateProgramKerjaInput struct {
	DepartmentID *uuid.UUID `json:"department_id,omitempty"`
	BidangID     *uuid.UUID `json:"bidang_id,omitempty"`
	Name         *string    `json:"name,omitempty"`
	SortOrder    *int       `json:"sort_order,omitempty"`
}

// ─── 1. JALUR BACA (5 QUERY TERPISAH) ────────────────────────────────────────

// ListDepartments mengambil daftar datar departemen untuk GET /api/departments.
func ListDepartments(ctx context.Context, pool *pgxpool.Pool) ([]Department, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, slug, name, badge, description, icon_url, sort_order
		FROM departments
		ORDER BY sort_order ASC, name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	depts := make([]Department, 0)
	for rows.Next() {
		var d Department
		if err := rows.Scan(&d.ID, &d.Slug, &d.Name, &d.Badge, &d.Description, &d.IconURL, &d.SortOrder); err != nil {
			return nil, err
		}
		depts = append(depts, d)
	}
	return depts, rows.Err()
}

// GetCabinet mengambil data seluruh kabinet memakai 5 query terpisah lalu menyusunnya di Go.
func GetCabinet(ctx context.Context, pool *pgxpool.Pool) ([]CabinetDepartment, error) {
	// Query 1: departments
	depts, err := ListDepartments(ctx, pool)
	if err != nil {
		return nil, fmt.Errorf("query departments: %w", err)
	}

	result := make([]CabinetDepartment, len(depts))
	deptIdx := make(map[uuid.UUID]int, len(depts))
	for i, d := range depts {
		result[i] = CabinetDepartment{
			Department:   d,
			Staff:        make([]Staff, 0),
			Bidang:       make([]Bidang, 0),
			ProgramKerja: make([]ProgramKerja, 0),
		}
		deptIdx[d.ID] = i
	}

	// Query 2: staff
	staffRows, err := pool.Query(ctx, `
		SELECT id, department_id, name, initials, position, batch_year, instagram, linkedin, photo_url, sort_order
		FROM staff
		ORDER BY sort_order ASC, name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("query staff: %w", err)
	}
	defer staffRows.Close()

	for staffRows.Next() {
		var s Staff
		if err := staffRows.Scan(
			&s.ID, &s.DepartmentID, &s.Name, &s.Initials, &s.Position,
			&s.BatchYear, &s.Instagram, &s.Linkedin, &s.PhotoURL, &s.SortOrder,
		); err != nil {
			return nil, err
		}
		if idx, ok := deptIdx[s.DepartmentID]; ok {
			result[idx].Staff = append(result[idx].Staff, s)
		}
	}
	if err := staffRows.Err(); err != nil {
		return nil, err
	}

	// Query 3: bidang
	bidangRows, err := pool.Query(ctx, `
		SELECT id, department_id, title, sort_order
		FROM bidang
		ORDER BY sort_order ASC, title ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("query bidang: %w", err)
	}
	defer bidangRows.Close()

	type bidangPos struct {
		deptIndex   int
		bidangIndex int
	}
	bidangLookup := make(map[uuid.UUID]bidangPos)

	for bidangRows.Next() {
		var b Bidang
		if err := bidangRows.Scan(&b.ID, &b.DepartmentID, &b.Title, &b.SortOrder); err != nil {
			return nil, err
		}
		b.FokusKerja = make([]FokusKerja, 0)
		if idx, ok := deptIdx[b.DepartmentID]; ok {
			bIdx := len(result[idx].Bidang)
			result[idx].Bidang = append(result[idx].Bidang, b)
			bidangLookup[b.ID] = bidangPos{deptIndex: idx, bidangIndex: bIdx}
		}
	}
	if err := bidangRows.Err(); err != nil {
		return nil, err
	}

	// Query 4: fokus_kerja
	fokusRows, err := pool.Query(ctx, `
		SELECT id, bidang_id, icon_url, text, sort_order
		FROM fokus_kerja
		ORDER BY sort_order ASC, id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("query fokus_kerja: %w", err)
	}
	defer fokusRows.Close()

	for fokusRows.Next() {
		var f FokusKerja
		if err := fokusRows.Scan(&f.ID, &f.BidangID, &f.IconURL, &f.Text, &f.SortOrder); err != nil {
			return nil, err
		}
		if pos, ok := bidangLookup[f.BidangID]; ok {
			result[pos.deptIndex].Bidang[pos.bidangIndex].FokusKerja = append(
				result[pos.deptIndex].Bidang[pos.bidangIndex].FokusKerja,
				f,
			)
		}
	}
	if err := fokusRows.Err(); err != nil {
		return nil, err
	}

	// Query 5: program_kerja
	prokerRows, err := pool.Query(ctx, `
		SELECT id, department_id, bidang_id, name, sort_order
		FROM program_kerja
		ORDER BY sort_order ASC, name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("query program_kerja: %w", err)
	}
	defer prokerRows.Close()

	for prokerRows.Next() {
		var p ProgramKerja
		if err := prokerRows.Scan(&p.ID, &p.DepartmentID, &p.BidangID, &p.Name, &p.SortOrder); err != nil {
			return nil, err
		}
		if idx, ok := deptIdx[p.DepartmentID]; ok {
			result[idx].ProgramKerja = append(result[idx].ProgramKerja, p)
		}
	}
	if err := prokerRows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

// ─── 2. JALUR TULIS: DEPARTMENTS (PATCH & DELETE) ───────────────────────────

func UpdateDepartment(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID, in UpdateDepartmentInput) (Department, error) {
	sets := []string{"updated_at = now()"}
	args := []any{}
	n := 1

	if in.Slug != nil {
		sets = append(sets, fmt.Sprintf("slug = $%d", n))
		args = append(args, *in.Slug)
		n++
	}
	if in.Name != nil {
		sets = append(sets, fmt.Sprintf("name = $%d", n))
		args = append(args, *in.Name)
		n++
	}
	if in.Badge != nil {
		sets = append(sets, fmt.Sprintf("badge = $%d", n))
		args = append(args, *in.Badge)
		n++
	}
	if in.Description != nil {
		sets = append(sets, fmt.Sprintf("description = $%d", n))
		args = append(args, *in.Description)
		n++
	}
	if in.IconURL != nil {
		sets = append(sets, fmt.Sprintf("icon_url = $%d", n))
		args = append(args, *in.IconURL)
		n++
	}
	if in.SortOrder != nil {
		sets = append(sets, fmt.Sprintf("sort_order = $%d", n))
		args = append(args, *in.SortOrder)
		n++
	}

	args = append(args, id)
	query := fmt.Sprintf(`
		UPDATE departments
		SET %s
		WHERE id = $%d
		RETURNING id, slug, name, badge, description, icon_url, sort_order
	`, strings.Join(sets, ", "), n)

	var d Department
	err := pool.QueryRow(ctx, query, args...).Scan(
		&d.ID, &d.Slug, &d.Name, &d.Badge, &d.Description, &d.IconURL, &d.SortOrder,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Department{}, ErrNotFound
	}
	return d, err
}

func DeleteDepartment(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID) error {
	tag, err := pool.Exec(ctx, `DELETE FROM departments WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ─── 3. JALUR TULIS: STAFF (POST, PATCH, DELETE) ─────────────────────────────

func GetStaffDepartmentID(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID) (uuid.UUID, error) {
	var deptID uuid.UUID
	err := pool.QueryRow(ctx, `SELECT department_id FROM staff WHERE id = $1`, id).Scan(&deptID)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrNotFound
	}
	return deptID, err
}

func CreateStaff(ctx context.Context, pool *pgxpool.Pool, in CreateStaffInput) (Staff, error) {
	var s Staff
	err := pool.QueryRow(ctx, `
		INSERT INTO staff (department_id, name, initials, position, batch_year, instagram, linkedin, photo_url, sort_order)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, department_id, name, initials, position, batch_year, instagram, linkedin, photo_url, sort_order
	`, in.DepartmentID, in.Name, in.Initials, in.Position, in.BatchYear, in.Instagram, in.Linkedin, in.PhotoURL, in.SortOrder).Scan(
		&s.ID, &s.DepartmentID, &s.Name, &s.Initials, &s.Position,
		&s.BatchYear, &s.Instagram, &s.Linkedin, &s.PhotoURL, &s.SortOrder,
	)
	return s, err
}

func UpdateStaff(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID, in UpdateStaffInput) (Staff, error) {
	sets := []string{"updated_at = now()"}
	args := []any{}
	n := 1

	if in.DepartmentID != nil {
		sets = append(sets, fmt.Sprintf("department_id = $%d", n))
		args = append(args, *in.DepartmentID)
		n++
	}
	if in.Name != nil {
		sets = append(sets, fmt.Sprintf("name = $%d", n))
		args = append(args, *in.Name)
		n++
	}
	if in.Initials != nil {
		sets = append(sets, fmt.Sprintf("initials = $%d", n))
		args = append(args, *in.Initials)
		n++
	}
	if in.Position != nil {
		sets = append(sets, fmt.Sprintf("position = $%d", n))
		args = append(args, *in.Position)
		n++
	}
	if in.BatchYear != nil {
		sets = append(sets, fmt.Sprintf("batch_year = $%d", n))
		args = append(args, *in.BatchYear)
		n++
	}
	if in.Instagram != nil {
		sets = append(sets, fmt.Sprintf("instagram = $%d", n))
		args = append(args, *in.Instagram)
		n++
	}
	if in.Linkedin != nil {
		sets = append(sets, fmt.Sprintf("linkedin = $%d", n))
		args = append(args, *in.Linkedin)
		n++
	}
	if in.PhotoURL != nil {
		sets = append(sets, fmt.Sprintf("photo_url = $%d", n))
		args = append(args, *in.PhotoURL)
		n++
	}
	if in.SortOrder != nil {
		sets = append(sets, fmt.Sprintf("sort_order = $%d", n))
		args = append(args, *in.SortOrder)
		n++
	}

	args = append(args, id)
	query := fmt.Sprintf(`
		UPDATE staff
		SET %s
		WHERE id = $%d
		RETURNING id, department_id, name, initials, position, batch_year, instagram, linkedin, photo_url, sort_order
	`, strings.Join(sets, ", "), n)

	var s Staff
	err := pool.QueryRow(ctx, query, args...).Scan(
		&s.ID, &s.DepartmentID, &s.Name, &s.Initials, &s.Position,
		&s.BatchYear, &s.Instagram, &s.Linkedin, &s.PhotoURL, &s.SortOrder,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Staff{}, ErrNotFound
	}
	return s, err
}

func DeleteStaff(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID) error {
	tag, err := pool.Exec(ctx, `DELETE FROM staff WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ─── 4. JALUR TULIS: BIDANG (POST, PATCH, DELETE) ────────────────────────────

func GetBidangDepartmentID(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID) (uuid.UUID, error) {
	var deptID uuid.UUID
	err := pool.QueryRow(ctx, `SELECT department_id FROM bidang WHERE id = $1`, id).Scan(&deptID)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrNotFound
	}
	return deptID, err
}

func CreateBidang(ctx context.Context, pool *pgxpool.Pool, in CreateBidangInput) (Bidang, error) {
	var b Bidang
	err := pool.QueryRow(ctx, `
		INSERT INTO bidang (department_id, title, sort_order)
		VALUES ($1, $2, $3)
		RETURNING id, department_id, title, sort_order
	`, in.DepartmentID, in.Title, in.SortOrder).Scan(&b.ID, &b.DepartmentID, &b.Title, &b.SortOrder)
	return b, err
}

func UpdateBidang(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID, in UpdateBidangInput) (Bidang, error) {
	sets := []string{"updated_at = now()"}
	args := []any{}
	n := 1

	if in.DepartmentID != nil {
		sets = append(sets, fmt.Sprintf("department_id = $%d", n))
		args = append(args, *in.DepartmentID)
		n++
	}
	if in.Title != nil {
		sets = append(sets, fmt.Sprintf("title = $%d", n))
		args = append(args, *in.Title)
		n++
	}
	if in.SortOrder != nil {
		sets = append(sets, fmt.Sprintf("sort_order = $%d", n))
		args = append(args, *in.SortOrder)
		n++
	}

	args = append(args, id)
	query := fmt.Sprintf(`
		UPDATE bidang
		SET %s
		WHERE id = $%d
		RETURNING id, department_id, title, sort_order
	`, strings.Join(sets, ", "), n)

	var b Bidang
	err := pool.QueryRow(ctx, query, args...).Scan(&b.ID, &b.DepartmentID, &b.Title, &b.SortOrder)
	if errors.Is(err, pgx.ErrNoRows) {
		return Bidang{}, ErrNotFound
	}
	return b, err
}

func DeleteBidang(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID) error {
	tag, err := pool.Exec(ctx, `DELETE FROM bidang WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ─── 5. JALUR TULIS: FOKUS KERJA (POST, PATCH, DELETE) ───────────────────────

func GetFokusKerjaDepartmentID(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID) (uuid.UUID, error) {
	var deptID uuid.UUID
	err := pool.QueryRow(ctx, `
		SELECT b.department_id
		FROM fokus_kerja fk
		JOIN bidang b ON b.id = fk.bidang_id
		WHERE fk.id = $1
	`, id).Scan(&deptID)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrNotFound
	}
	return deptID, err
}

func CreateFokusKerja(ctx context.Context, pool *pgxpool.Pool, in CreateFokusKerjaInput) (FokusKerja, error) {
	var f FokusKerja
	err := pool.QueryRow(ctx, `
		INSERT INTO fokus_kerja (bidang_id, icon_url, text, sort_order)
		VALUES ($1, $2, $3, $4)
		RETURNING id, bidang_id, icon_url, text, sort_order
	`, in.BidangID, in.IconURL, in.Text, in.SortOrder).Scan(&f.ID, &f.BidangID, &f.IconURL, &f.Text, &f.SortOrder)
	return f, err
}

func UpdateFokusKerja(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID, in UpdateFokusKerjaInput) (FokusKerja, error) {
	sets := []string{"updated_at = now()"}
	args := []any{}
	n := 1

	if in.BidangID != nil {
		sets = append(sets, fmt.Sprintf("bidang_id = $%d", n))
		args = append(args, *in.BidangID)
		n++
	}
	if in.IconURL != nil {
		sets = append(sets, fmt.Sprintf("icon_url = $%d", n))
		args = append(args, *in.IconURL)
		n++
	}
	if in.Text != nil {
		sets = append(sets, fmt.Sprintf("text = $%d", n))
		args = append(args, *in.Text)
		n++
	}
	if in.SortOrder != nil {
		sets = append(sets, fmt.Sprintf("sort_order = $%d", n))
		args = append(args, *in.SortOrder)
		n++
	}

	args = append(args, id)
	query := fmt.Sprintf(`
		UPDATE fokus_kerja
		SET %s
		WHERE id = $%d
		RETURNING id, bidang_id, icon_url, text, sort_order
	`, strings.Join(sets, ", "), n)

	var f FokusKerja
	err := pool.QueryRow(ctx, query, args...).Scan(&f.ID, &f.BidangID, &f.IconURL, &f.Text, &f.SortOrder)
	if errors.Is(err, pgx.ErrNoRows) {
		return FokusKerja{}, ErrNotFound
	}
	return f, err
}

func DeleteFokusKerja(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID) error {
	tag, err := pool.Exec(ctx, `DELETE FROM fokus_kerja WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ─── 6. JALUR TULIS: PROGRAM KERJA (POST, PATCH, DELETE) ─────────────────────

func GetProgramKerjaDepartmentID(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID) (uuid.UUID, error) {
	var deptID uuid.UUID
	err := pool.QueryRow(ctx, `SELECT department_id FROM program_kerja WHERE id = $1`, id).Scan(&deptID)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrNotFound
	}
	return deptID, err
}

func CreateProgramKerja(ctx context.Context, pool *pgxpool.Pool, in CreateProgramKerjaInput) (ProgramKerja, error) {
	var p ProgramKerja
	err := pool.QueryRow(ctx, `
		INSERT INTO program_kerja (department_id, bidang_id, name, sort_order)
		VALUES ($1, $2, $3, $4)
		RETURNING id, department_id, bidang_id, name, sort_order
	`, in.DepartmentID, in.BidangID, in.Name, in.SortOrder).Scan(
		&p.ID, &p.DepartmentID, &p.BidangID, &p.Name, &p.SortOrder,
	)
	return p, err
}

func UpdateProgramKerja(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID, in UpdateProgramKerjaInput) (ProgramKerja, error) {
	sets := []string{"updated_at = now()"}
	args := []any{}
	n := 1

	if in.DepartmentID != nil {
		sets = append(sets, fmt.Sprintf("department_id = $%d", n))
		args = append(args, *in.DepartmentID)
		n++
	}
	if in.BidangID != nil {
		sets = append(sets, fmt.Sprintf("bidang_id = $%d", n))
		args = append(args, *in.BidangID)
		n++
	}
	if in.Name != nil {
		sets = append(sets, fmt.Sprintf("name = $%d", n))
		args = append(args, *in.Name)
		n++
	}
	if in.SortOrder != nil {
		sets = append(sets, fmt.Sprintf("sort_order = $%d", n))
		args = append(args, *in.SortOrder)
		n++
	}

	args = append(args, id)
	query := fmt.Sprintf(`
		UPDATE program_kerja
		SET %s
		WHERE id = $%d
		RETURNING id, department_id, bidang_id, name, sort_order
	`, strings.Join(sets, ", "), n)

	var p ProgramKerja
	err := pool.QueryRow(ctx, query, args...).Scan(
		&p.ID, &p.DepartmentID, &p.BidangID, &p.Name, &p.SortOrder,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return ProgramKerja{}, ErrNotFound
	}
	return p, err
}

func DeleteProgramKerja(ctx context.Context, pool *pgxpool.Pool, id uuid.UUID) error {
	tag, err := pool.Exec(ctx, `DELETE FROM program_kerja WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
