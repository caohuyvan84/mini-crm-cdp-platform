-- Initial database schema for User Management Service
-- This migration creates the core tables for users, roles, permissions, and audit logs

-- Create Users table
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(100) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    is_active BOOLEAN DEFAULT true,
    last_login_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    keycloak_id VARCHAR(255) UNIQUE,
    external_provider_ids JSONB DEFAULT '{}'::jsonb
);

-- Create Roles table
CREATE TABLE IF NOT EXISTS roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) UNIQUE NOT NULL,
    display_name VARCHAR(200),
    description VARCHAR(500),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    keycloak_role_id VARCHAR(255) UNIQUE
);

-- Create Permissions table
CREATE TABLE IF NOT EXISTS permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    resource VARCHAR(100) NOT NULL,
    action VARCHAR(50) NOT NULL,
    description VARCHAR(500),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(resource, action)
);

-- Create UserRoles junction table
CREATE TABLE IF NOT EXISTS user_roles (
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    role_id UUID REFERENCES roles(id) ON DELETE CASCADE,
    assigned_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    assigned_by UUID,
    PRIMARY KEY (user_id, role_id)
);

-- Create RolePermissions junction table
CREATE TABLE IF NOT EXISTS role_permissions (
    role_id UUID REFERENCES roles(id) ON DELETE CASCADE,
    permission_id UUID REFERENCES permissions(id) ON DELETE CASCADE,
    granted_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    granted_by UUID,
    PRIMARY KEY (role_id, permission_id)
);

-- Create AuditLogs table
CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE RESTRICT,
    action VARCHAR(100) NOT NULL,
    resource_type VARCHAR(100) NOT NULL,
    resource_id VARCHAR(255),
    ip_address VARCHAR(45),
    user_agent VARCHAR(500),
    old_values TEXT,
    new_values TEXT,
    session_id VARCHAR(255),
    request_id VARCHAR(255),
    timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    metadata TEXT
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_keycloak_id ON users(keycloak_id);
CREATE INDEX IF NOT EXISTS idx_users_is_active ON users(is_active);

CREATE INDEX IF NOT EXISTS idx_roles_name ON roles(name);
CREATE INDEX IF NOT EXISTS idx_roles_keycloak_role_id ON roles(keycloak_role_id);
CREATE INDEX IF NOT EXISTS idx_roles_is_active ON roles(is_active);

CREATE INDEX IF NOT EXISTS idx_permissions_resource ON permissions(resource);
CREATE INDEX IF NOT EXISTS idx_permissions_action ON permissions(action);
CREATE INDEX IF NOT EXISTS idx_permissions_resource_action ON permissions(resource, action);

CREATE INDEX IF NOT EXISTS idx_user_roles_user_id ON user_roles(user_id);
CREATE INDEX IF NOT EXISTS idx_user_roles_role_id ON user_roles(role_id);

CREATE INDEX IF NOT EXISTS idx_role_permissions_role_id ON role_permissions(role_id);
CREATE INDEX IF NOT EXISTS idx_role_permissions_permission_id ON role_permissions(permission_id);

CREATE INDEX IF NOT EXISTS idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_resource_type ON audit_logs(resource_type);
CREATE INDEX IF NOT EXISTS idx_audit_logs_resource_id ON audit_logs(resource_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_timestamp ON audit_logs(timestamp);
CREATE INDEX IF NOT EXISTS idx_audit_logs_request_id ON audit_logs(request_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_action ON audit_logs(action);

-- Insert default permissions
INSERT INTO permissions (id, resource, action, description) VALUES
    (gen_random_uuid(), 'User', 'Create', 'Create new users'),
    (gen_random_uuid(), 'User', 'Read', 'View user information'),
    (gen_random_uuid(), 'User', 'Update', 'Update user information'),
    (gen_random_uuid(), 'User', 'Delete', 'Delete users'),
    (gen_random_uuid(), 'Role', 'Create', 'Create new roles'),
    (gen_random_uuid(), 'Role', 'Read', 'View role information'),
    (gen_random_uuid(), 'Role', 'Update', 'Update role information'),
    (gen_random_uuid(), 'Role', 'Delete', 'Delete roles'),
    (gen_random_uuid(), 'Permission', 'Read', 'View permissions'),
    (gen_random_uuid(), 'Permission', 'Assign', 'Assign permissions to roles'),
    (gen_random_uuid(), 'Object', 'Create', 'Create object instances'),
    (gen_random_uuid(), 'Object', 'Read', 'View object instances'),
    (gen_random_uuid(), 'Object', 'Update', 'Update object instances'),
    (gen_random_uuid(), 'Object', 'Delete', 'Delete object instances'),
    (gen_random_uuid(), 'System', 'Admin', 'System administration access')
ON CONFLICT (resource, action) DO NOTHING;

-- Insert default roles
INSERT INTO roles (id, name, display_name, description) VALUES
    (gen_random_uuid(), 'Administrator', 'System Administrator', 'Full system access'),
    (gen_random_uuid(), 'User', 'Standard User', 'Basic user access'),
    (gen_random_uuid(), 'Manager', 'Manager', 'Management level access')
ON CONFLICT (name) DO NOTHING;

-- Assign permissions to Administrator role
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'Administrator'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Assign basic permissions to User role
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'User' 
  AND p.action = 'Read' 
  AND p.resource IN ('User', 'Object')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Assign management permissions to Manager role
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'Manager' 
  AND p.resource IN ('User', 'Object')
ON CONFLICT (role_id, permission_id) DO NOTHING;