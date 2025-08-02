-- scripts/init.sql
-- This script runs when the PostgreSQL container starts for the first time
-- It creates the database user and database

-- Create the teampulse (if not exists)
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'teampulse') THEN
        CREATE USER teampulse WITH PASSWORD '${POSTGRES_PASSWORD}';
    END IF;
END
$$;

-- Create the database (if not exists)
SELECT 'CREATE DATABASE teampulsedb OWNER teampulse'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'teampulsedb')\gexec

-- Grant privileges
GRANT ALL PRIVILEGES ON DATABASE teampulsedb TO teampulse;

-- Connect to the new database and grant schema privileges
\c teampulsedb

-- Grant privileges on the public schema
GRANT ALL ON SCHEMA public TO teampulse;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO teampulse;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO teampulse;

-- Ensure future tables/sequences also get permissions
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO teampulse;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON SEQUENCES TO teampulse;