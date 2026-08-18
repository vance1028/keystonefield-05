package domain

type Permission string

const (
	PermissionPlanWrite        Permission = "plan:write"
	PermissionSampleCollect    Permission = "sample:collect"
	PermissionResultSubmit     Permission = "result:submit"
	PermissionResultReview     Permission = "result:review"
	PermissionDispositionClose Permission = "disposition:close"
)

func (o Operator) Permissions() []Permission {
	switch o.Role {
	case RoleFieldAgent:
		return []Permission{PermissionSampleCollect}
	case RoleLabAnalyst:
		return []Permission{PermissionResultSubmit}
	case RoleReviewer:
		return []Permission{PermissionResultReview}
	case RoleSupervisor:
		return []Permission{PermissionPlanWrite, PermissionSampleCollect, PermissionResultSubmit, PermissionResultReview, PermissionDispositionClose}
	default:
		return nil
	}
}

func (o Operator) Has(permission Permission) bool {
	for _, item := range o.Permissions() {
		if item == permission {
			return true
		}
	}
	return false
}
