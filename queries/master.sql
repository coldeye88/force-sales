-- name: GetTenantByID :one
SELECT id, company_name, slug, subdomain, db_host, db_port, db_name, db_secret_ref, status, schema_version
FROM tenants WHERE id = $1;

-- name: GetTenantBySubdomain :one
SELECT id, company_name, slug, subdomain, db_host, db_port, db_name, db_secret_ref, status, schema_version
FROM tenants WHERE subdomain = $1;

-- name: CreateProvisioningJob :one
INSERT INTO provisioning_jobs (tenant_id, job_type, status, current_step)
VALUES ($1, $2, 'PENDING', $3) RETURNING *;

-- name: ListPendingProvisioningJobs :many
SELECT * FROM provisioning_jobs WHERE status = 'PENDING' ORDER BY created_at LIMIT $1;
