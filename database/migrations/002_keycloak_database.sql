-- Create Keycloak database and user
-- This script creates the necessary database and user for Keycloak

-- Create keycloak user if it doesn't exist
DO $
BEGIN
    IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'keycloak') THEN
        CREATE USER keycloak WITH PASSWORD 'keycloak_password_change_me';
    END IF;
END
$;

-- Create keycloak database if it doesn't exist
SELECT 'CREATE DATABASE keycloak OWNER keycloak ENCODING ''UTF8'' LC_COLLATE ''en_US.utf8'' LC_CTYPE ''en_US.utf8'''
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'keycloak')\gexec

-- Grant necessary privileges
GRANT ALL PRIVILEGES ON DATABASE keycloak TO keycloak;

-- Note: Additional schema privileges will be granted when connecting to the keycloak database
-- This is handled by Keycloak itself during startup