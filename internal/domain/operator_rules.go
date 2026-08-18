package domain

import "fmt"

func CanAssign(operator Operator, assignment Assignment) error {
	if err := operator.Validate(); err != nil {
		return err
	}
	if assignment.OperatorID != operator.ID {
		return fmt.Errorf("assignment operator mismatch: %w", ErrConflict)
	}
	if operator.Role != RoleFieldAgent && operator.Role != RoleSupervisor {
		return fmt.Errorf("operator cannot receive field assignment: %w", ErrConflict)
	}
	return assignment.Validate()
}

func CanReview(operator Operator, result ResultStatus) error {
	if !operator.Has(PermissionResultReview) {
		return fmt.Errorf("operator cannot review result: %w", ErrConflict)
	}
	if result != ResultPending {
		return fmt.Errorf("result is already reviewed: %w", ErrConflict)
	}
	return nil
}
