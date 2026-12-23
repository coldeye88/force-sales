CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE TABLE tenants (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), company_name VARCHAR(255) NOT NULL,
 slug VARCHAR(100) NOT NULL UNIQUE, subdomain VARCHAR(100) NOT NULL UNIQUE,
 db_host VARCHAR(255) NOT NULL, db_port INTEGER NOT NULL CHECK (db_port BETWEEN 1 AND 65535),
 db_name VARCHAR(100) NOT NULL UNIQUE, db_secret_ref VARCHAR(255) NOT NULL,
 status VARCHAR(30) NOT NULL CHECK (status IN ('PENDING','PROVISIONING','INITIALIZING','ACTIVE','SUSPENDED','FAILED','DEPROVISIONING')),
 schema_version VARCHAR(50) NOT NULL DEFAULT '', error_metadata JSONB,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE plans (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), name VARCHAR(100) NOT NULL UNIQUE,
 max_users INTEGER NOT NULL CHECK (max_users > 0), max_storage_mb BIGINT NOT NULL CHECK (max_storage_mb > 0),
 is_active BOOLEAN NOT NULL DEFAULT true, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE subscriptions (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), tenant_id UUID NOT NULL REFERENCES tenants(id),
 plan_id UUID NOT NULL REFERENCES plans(id), status VARCHAR(30) NOT NULL,
 starts_at TIMESTAMPTZ NOT NULL, expires_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE global_users (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), email VARCHAR(255) NOT NULL UNIQUE,
 password_hash TEXT NOT NULL, status VARCHAR(30) NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE tenant_memberships (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), global_user_id UUID NOT NULL REFERENCES global_users(id),
 tenant_id UUID NOT NULL REFERENCES tenants(id), tenant_user_id UUID,
 role VARCHAR(30) NOT NULL, status VARCHAR(30) NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(), UNIQUE(global_user_id, tenant_id)
);
CREATE TABLE provisioning_jobs (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), tenant_id UUID NOT NULL REFERENCES tenants(id),
 job_type VARCHAR(50) NOT NULL, status VARCHAR(30) NOT NULL, current_step VARCHAR(100),
 retry_count INTEGER NOT NULL DEFAULT 0 CHECK (retry_count >= 0), error_message TEXT,
 started_at TIMESTAMPTZ, completed_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX provisioning_jobs_pending_idx ON provisioning_jobs(status, created_at);
