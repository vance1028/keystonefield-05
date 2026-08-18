package domain

import (
	"fmt"
	"strings"
)

type OperatorRole string

const (
	RoleFieldAgent OperatorRole = "field_agent"
	RoleLabAnalyst OperatorRole = "lab_analyst"
	RoleReviewer   OperatorRole = "reviewer"
	RoleSupervisor OperatorRole = "supervisor"
)

type Operator struct {
	ID   string
	Name string
	Role OperatorRole
}

func (o Operator) Validate() error {
	if strings.TrimSpace(o.ID) == "" || strings.TrimSpace(o.Name) == "" {
		return fmt.Errorf("operator identity is required: %w", ErrConflict)
	}
	switch o.Role {
	case RoleFieldAgent, RoleLabAnalyst, RoleReviewer, RoleSupervisor:
		return nil
	default:
		return fmt.Errorf("unknown operator role: %w", ErrConflict)
	}
}

func (o Operator) Can(action string) bool {
	switch action {
	case "collect", "handoff":
		return o.Role == RoleFieldAgent || o.Role == RoleSupervisor
	case "submit_result":
		return o.Role == RoleLabAnalyst || o.Role == RoleSupervisor
	case "review_result":
		return o.Role == RoleReviewer || o.Role == RoleSupervisor
	case "close_plan", "dispose":
		return o.Role == RoleSupervisor
	default:
		return false
	}
}
