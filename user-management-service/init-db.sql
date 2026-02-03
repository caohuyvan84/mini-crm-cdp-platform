-- Create databases for User Management Service
CREATE DATABASE mini_crm_users_dev;
CREATE DATABASE keycloak;

-- Create user for Keycloak if it doesn't exist
DO
$do$
BEGIN
   IF NOT EXISTS (
      SELECT FROM pg_catalog.pg_roles
      WHERE  rolname = 'keycloak') THEN

      CREATE ROLE keycloak LOGIN PASSWORD 'keycloak123';
   END IF;
END
$do$;

-- Grant privileges
GRANT ALL PRIVILEGES ON DATABASE keycloak TO keycloak;