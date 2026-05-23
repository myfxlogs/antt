package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

var (
	ErrIndicatorPackageNotFound = errors.New("indicator package not found")
	ErrIndicatorPackageNotDraft = errors.New("only draft packages can be modified")
)

// IndicatorPackage is the persisted model for user-defined indicator packages (P2-P5).
type IndicatorPackage struct {
	ID            uuid.UUID  `db:"id"            json:"id"`
	UserID        uuid.UUID  `db:"user_id"       json:"userId"`
	Name          string     `db:"name"          json:"name"`
	Version       string     `db:"version"       json:"version"`
	DSLJSON       []byte     `db:"dsl_json"      json:"dslJson"`
	OutputKeys    []string   `db:"output_keys"   json:"outputKeys"`
	Status        string     `db:"status"        json:"status"`       // draft | active | archived
	ReviewStatus  string     `db:"review_status" json:"reviewStatus"` // pending | approved | rejected
	Visibility    string     `db:"visibility"    json:"visibility"`   // private | public
	LicenseType   string     `db:"license_type"  json:"licenseType"`  // free | one_time | subscription
	Price         *float64   `db:"price"         json:"price"`
	RatingSummary *string    `db:"rating_summary" json:"ratingSummary"`
	CloneCount    int        `db:"clone_count"   json:"cloneCount"`
	Description   string     `db:"description"   json:"description"`
	CreatedBy     uuid.UUID  `db:"created_by"    json:"createdBy"`
	CreatedAt     time.Time  `db:"created_at"    json:"createdAt"`
	UpdatedAt     time.Time  `db:"updated_at"    json:"updatedAt"`
	ActivatedAt   *time.Time `db:"activated_at"  json:"activatedAt"`
}

// IndicatorPackageRepository manages the indicator_packages table.
type IndicatorPackageRepository struct {
	db *sqlx.DB
}

func NewIndicatorPackageRepository(db *sqlx.DB) *IndicatorPackageRepository {
	return &IndicatorPackageRepository{db: db}
}

// Create inserts a new indicator package row.
func (r *IndicatorPackageRepository) Create(ctx context.Context, pkg *IndicatorPackage) error {
	if pkg.ID == uuid.Nil {
		pkg.ID = uuid.New()
	}
	if pkg.DSLJSON == nil {
		pkg.DSLJSON = []byte(`{"version":"v1","outputs":{}}`)
	}
	if pkg.OutputKeys == nil {
		pkg.OutputKeys = []string{}
	}
	now := time.Now().UTC()
	if pkg.CreatedAt.IsZero() {
		pkg.CreatedAt = now
	}
	if pkg.UpdatedAt.IsZero() {
		pkg.UpdatedAt = now
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO indicator_packages (id, user_id, name, version, dsl_json, output_keys, status, review_status, visibility, license_type, price, rating_summary, description, created_by, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
	`, pkg.ID, pkg.UserID, pkg.Name, pkg.Version, pkg.DSLJSON, pq.Array(pkg.OutputKeys), pkg.Status, pkg.ReviewStatus, pkg.Visibility, pkg.LicenseType, pkg.Price, pkg.RatingSummary, pkg.Description, pkg.CreatedBy, pkg.CreatedAt, pkg.UpdatedAt)
	return err
}

// Get returns a single package by ID scoped to the owner userID.
func (r *IndicatorPackageRepository) Get(ctx context.Context, userID uuid.UUID, packageID uuid.UUID) (*IndicatorPackage, error) {
	var pkg IndicatorPackage
	err := r.db.GetContext(ctx, &pkg, `SELECT * FROM indicator_packages WHERE id = $1 AND user_id = $2`, packageID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrIndicatorPackageNotFound
	}
	return &pkg, err
}

// GetPublic returns a public package by ID, regardless of owner.
func (r *IndicatorPackageRepository) GetPublic(ctx context.Context, packageID uuid.UUID) (*IndicatorPackage, error) {
	var pkg IndicatorPackage
	err := r.db.GetContext(ctx, &pkg, `SELECT * FROM indicator_packages WHERE id = $1 AND visibility = 'public'`, packageID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrIndicatorPackageNotFound
	}
	return &pkg, err
}

// List returns packages owned by userID. If includePublic is true, also includes
// public packages from other users.
func (r *IndicatorPackageRepository) List(ctx context.Context, userID uuid.UUID, includePublic bool, limit, offset int) ([]IndicatorPackage, error) {
	query := `SELECT * FROM indicator_packages WHERE (user_id = $1`
	args := []interface{}{userID}
	argIdx := 2
	if includePublic {
		query += ` OR (visibility = 'public' AND user_id != $1)`
	}
	query += `) ORDER BY created_at DESC`
	if limit > 0 {
		query += ` LIMIT $` + strconv.Itoa(argIdx)
		args = append(args, limit)
		argIdx++
	}
	if offset > 0 {
		query += ` OFFSET $` + strconv.Itoa(argIdx)
		args = append(args, offset)
		argIdx++
	}
	var rows []IndicatorPackage
	err := r.db.SelectContext(ctx, &rows, query, args...)
	return rows, err
}

// UpdateDSL updates the DSL JSON and output keys of a draft package.
func (r *IndicatorPackageRepository) UpdateDSL(ctx context.Context, packageID, userID uuid.UUID, dslJSON []byte, outputKeys []string, version string) (*IndicatorPackage, error) {
	pkg, err := r.Get(ctx, userID, packageID)
	if err != nil {
		return nil, err
	}
	if pkg.Status != "draft" {
		return nil, ErrIndicatorPackageNotDraft
	}
	pkg.DSLJSON = dslJSON
	pkg.OutputKeys = outputKeys
	pkg.Version = version
	pkg.UpdatedAt = time.Now().UTC()
	_, err = r.db.ExecContext(ctx, `
		UPDATE indicator_packages SET dsl_json = $1, output_keys = $2, version = $3, updated_at = $4 WHERE id = $5 AND user_id = $6
	`, dslJSON, pq.Array(outputKeys), version, pkg.UpdatedAt, packageID, userID)
	if err != nil {
		return nil, err
	}
	return pkg, nil
}

// SubmitForReview transitions a draft package to pending review.
func (r *IndicatorPackageRepository) SubmitForReview(ctx context.Context, packageID, userID uuid.UUID) (*IndicatorPackage, error) {
	pkg, err := r.Get(ctx, userID, packageID)
	if err != nil {
		return nil, err
	}
	pkg.ReviewStatus = "pending"
	pkg.UpdatedAt = time.Now().UTC()
	_, err = r.db.ExecContext(ctx, `
		UPDATE indicator_packages SET review_status = 'pending', updated_at = $1 WHERE id = $2 AND user_id = $3
	`, pkg.UpdatedAt, packageID, userID)
	if err != nil {
		return nil, err
	}
	return pkg, nil
}

// Review sets the review status on a package (admin operation).
func (r *IndicatorPackageRepository) Review(ctx context.Context, packageID uuid.UUID, reviewStatus string, ratingSummary *string) (*IndicatorPackage, error) {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx, `
		UPDATE indicator_packages SET review_status = $1, rating_summary = $2, updated_at = $3 WHERE id = $4 AND review_status = 'pending'
	`, reviewStatus, ratingSummary, now, packageID)
	if err != nil {
		return nil, err
	}
	var pkg IndicatorPackage
	err = r.db.GetContext(ctx, &pkg, `SELECT * FROM indicator_packages WHERE id = $1`, packageID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrIndicatorPackageNotFound
	}
	return &pkg, err
}

// Clone creates a copy of a public package in the caller's workspace.
func (r *IndicatorPackageRepository) Clone(ctx context.Context, sourceID, targetUserID uuid.UUID, newName string) (*IndicatorPackage, error) {
	src, err := r.GetPublic(ctx, sourceID)
	if err != nil {
		return nil, err
	}
	clone := &IndicatorPackage{
		ID:           uuid.New(),
		UserID:       targetUserID,
		Name:         newName,
		Version:      "clone-" + time.Now().Format("20060102-150405"),
		DSLJSON:      cloneDSLJSON(src.DSLJSON),
		OutputKeys:   cloneStringSlice(src.OutputKeys),
		Status:       "draft",
		ReviewStatus: "pending",
		Visibility:   "private",
		LicenseType:  "free",
		Description:  "Cloned from " + src.Name,
		CreatedBy:    targetUserID,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
	if err := r.Create(ctx, clone); err != nil {
		return nil, err
	}
	// Increment clone count on source
	_, _ = r.db.ExecContext(ctx, `UPDATE indicator_packages SET clone_count = clone_count + 1 WHERE id = $1`, sourceID)
	return clone, nil
}

// Archive marks a non-active package as archived.
func (r *IndicatorPackageRepository) Archive(ctx context.Context, packageID, userID uuid.UUID) (*IndicatorPackage, error) {
	pkg, err := r.Get(ctx, userID, packageID)
	if err != nil {
		return nil, err
	}
	if pkg.Status == "active" {
		return nil, errors.New("cannot archive active package; deactivate first")
	}
	pkg.Status = "archived"
	pkg.UpdatedAt = time.Now().UTC()
	_, err = r.db.ExecContext(ctx, `UPDATE indicator_packages SET status = 'archived', updated_at = $1 WHERE id = $2`, pkg.UpdatedAt, packageID)
	if err != nil {
		return nil, err
	}
	return pkg, nil
}

// Activate sets a package to active status.
func (r *IndicatorPackageRepository) Activate(ctx context.Context, packageID, userID uuid.UUID) (*IndicatorPackage, error) {
	pkg, err := r.Get(ctx, userID, packageID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	pkg.Status = "active"
	pkg.ActivatedAt = &now
	pkg.UpdatedAt = now
	_, err = r.db.ExecContext(ctx, `UPDATE indicator_packages SET status = 'active', activated_at = $1, updated_at = $2 WHERE id = $3`, now, now, packageID)
	if err != nil {
		return nil, err
	}
	return pkg, nil
}

func cloneDSLJSON(src []byte) []byte {
	dst := make([]byte, len(src))
	copy(dst, src)
	return dst
}

func cloneStringSlice(src []string) []string {
	if src == nil {
		return []string{}
	}
	dst := make([]string, len(src))
	copy(dst, src)
	return dst
}

// UnmarshalDSL parses DSL JSON bytes into a dsl.DSLRoot struct.
// The dsl package is imported by the caller (connect layer).
func UnmarshalDSL(data []byte) (map[string]interface{}, error) {
	var root map[string]interface{}
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, err
	}
	return root, nil
}
