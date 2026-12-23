package auth

import "strings"

type Role string
type Action string

const (
	RoleSuperAdmin  Role = "SUPER_ADMIN"
	RoleTenantAdmin Role = "TENANT_ADMIN"
	RoleSalesRep    Role = "SALES_REP"
)

// Allowed evaluates role-level policy. Record ownership and tenant scoping must
// still be checked in the service/repository layer.
func Allowed(role Role, resource, action string, ownsRecord bool) bool {
	r, a := strings.ToLower(resource), strings.ToLower(action)
	switch role {
	case RoleSuperAdmin:
		return (r == "tenant" && (a == "view" || a == "suspend")) || r == "audit_log" || r == "dashboard"
	case RoleTenantAdmin:
		switch r {
		case "tenant":
			return a == "view"
		case "user":
			return a == "view" || a == "create" || a == "update" || a == "deactivate"
		case "lead", "account", "contact", "opportunity", "activity", "task", "audit_log":
			return a == "view" || a == "create" || a == "update" || a == "delete" || a == "manage"
		case "pipeline_stage":
			return a == "view" || a == "manage" || a == "create" || a == "update" || a == "delete"
		case "dashboard":
			return a == "view"
		}
	case RoleSalesRep:
		switch r {
		case "user":
			return a == "view" || a == "update" && ownsRecord
		case "lead":
			return a == "create" || ownsRecord && (a == "view" || a == "update" || a == "delete")
		case "account", "contact", "opportunity":
			return ownsRecord && (a == "view" || a == "create" || a == "update" || a == "delete")
		case "activity", "task":
			return ownsRecord && (a == "view" || a == "manage" || a == "create" || a == "update")
		case "dashboard":
			return a == "view"
		}
	}
	return false
}
