package dto

import (
	"fmt"
	"user-management-go/ent/user"
)

type UserInput struct {
	FullName Field[string]    `json:"full_name"`
	Email    Field[string]    `json:"email"`
	Password Field[string]    `json:"password"`
	Role     Field[user.Role] `json:"role"`
	IsActive Field[bool]      `json:"is_active"`
}

func (in *UserInput) ActiveProvided() bool { return in.IsActive.Set }
func (in *UserInput) Validate(create bool) error {
	if err := Required(in.FullName, create, false, "full_name"); err != nil {
		return err
	}
	if err := Text(in.FullName, 150, "full_name"); err != nil {
		return err
	}
	if err := Required(in.Email, create, false, "email"); err != nil {
		return err
	}
	if err := Text(in.Email, 254, "email"); err != nil {
		return err
	}
	if err := Required(in.Password, create, false, "password"); err != nil {
		return err
	}
	if err := Text(in.Password, 72, "password"); err != nil {
		return err
	}
	if in.Password.Set {
		if err := ValidatePassword(in.Password.Value); err != nil {
			return err
		}
	}
	if err := Required(in.Role, create, true, "role"); err != nil {
		return err
	}
	if in.Role.Set {
		if err := user.RoleValidator(in.Role.Value); err != nil {
			return fmt.Errorf("invalid role")
		}
	}
	if err := Required(in.IsActive, create, true, "is_active"); err != nil {
		return err
	}
	return nil
}
