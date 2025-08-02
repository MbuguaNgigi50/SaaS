// internal/repositories/tenants.go
package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/MbuguaNgigi50/Teampulse2.0/internal/models"
	"github.com/google/uuid"
)

// TenantRepository defines the contract for interacting with the tenants table.
type TenantRepository interface {
	Create(ctx context.Context, tenant *models.Tenant) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Tenant, error)
	// Add other methods like GetByDomain, Update, etc. as needed.
}

// tenantRepository is a concrete implementation of TenantRepository.
type tenantRepository struct {
	db *sql.DB
}

// NewTenantRepository creates a new instance of TenantRepository.
func NewTenantRepository(db *sql.DB) TenantRepository {
	return &tenantRepository{db: db}
}

// Create inserts a new tenant into the database.
func (r *tenantRepository) Create(ctx context.Context, tenant *models.Tenant) error {
	query := `
        INSERT INTO tenants (id, name, domain, settings, is_active, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7)
        RETURNING id, created_at, updated_at`

	if tenant.Name == "" {
		return fmt.Errorf("tenant name cannot be empty")
	}

	// Set defaults if not already set by the application logic
	if tenant.ID == uuid.Nil {
		tenant.ID = uuid.New()
	}
	now := time.Now()
	tenant.CreatedAt = now
	tenant.UpdatedAt = now

	// Marshal the settings map into JSONB for the database
	settingsJSON, err := json.Marshal(tenant.Settings)
	if err != nil {
		return fmt.Errorf("failed to marshal settings to JSON: %w", err)
	}

	// Handle the optional domain field using sql.NullString
	var domain sql.NullString
	if tenant.Domain != "" {
		domain.String = tenant.Domain
		domain.Valid = true
	}

	err = r.db.QueryRowContext(ctx, query,
		tenant.ID, tenant.Name, domain, settingsJSON, tenant.IsActive, tenant.CreatedAt, tenant.UpdatedAt,
	).Scan(&tenant.ID, &tenant.CreatedAt, &tenant.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create tenant: %w", err)
	}

	return nil
}

// GetByID retrieves a tenant from the database by its ID.
func (r *tenantRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Tenant, error) {
	query := `
        SELECT id, name, domain, settings, is_active, created_at, updated_at, deleted_at
        FROM tenants WHERE id = $1 AND deleted_at IS NULL`

	tenant := &models.Tenant{}
	var domain sql.NullString
	var settingsJSON []byte
	var deletedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&tenant.ID, &tenant.Name, &domain, &settingsJSON, &tenant.IsActive,
		&tenant.CreatedAt, &tenant.UpdatedAt, &deletedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("tenant not found")
		}
		return nil, fmt.Errorf("failed to get tenant: %w", err)
	}

	// Unmarshal the JSONB settings into a map
	if len(settingsJSON) > 0 {
		err = json.Unmarshal(settingsJSON, &tenant.Settings)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal settings JSON: %w", err)
		}
	}

	// Set optional fields if they are valid
	if domain.Valid {
		tenant.Domain = domain.String
	}
	if deletedAt.Valid {
		tenant.DeletedAt = &deletedAt.Time
	}

	return tenant, nil
}
