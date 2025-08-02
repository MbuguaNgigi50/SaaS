-- internal/database/migrations/002_create_tenants.down.sql
ALTER TABLE users DROP CONSTRAINT IF EXISTS fk_users_tenant_id;
DROP TABLE IF EXISTS tenants;