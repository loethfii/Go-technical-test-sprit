package dto

import (
	"fmt"
)

type RoomInput struct {
	Code        Field[string] `json:"code"`
	Name        Field[string] `json:"name"`
	Location    Field[string] `json:"location"`
	Capacity    Field[int]    `json:"capacity"`
	Description Field[string] `json:"description"`
	IsActive    Field[bool]   `json:"is_active"`
}

func (in *RoomInput) ActiveProvided() bool { return in.IsActive.Set }
func (in *RoomInput) Validate(create bool) error {
	if err := Required(in.Code, create, false, "code"); err != nil {
		return err
	}
	if err := Text(in.Code, 50, "code"); err != nil {
		return err
	}
	if err := Required(in.Name, create, false, "name"); err != nil {
		return err
	}
	if err := Text(in.Name, 150, "name"); err != nil {
		return err
	}
	if err := Required(in.Location, create, false, "location"); err != nil {
		return err
	}
	if err := Text(in.Location, 255, "location"); err != nil {
		return err
	}
	if err := Required(in.Capacity, create, false, "capacity"); err != nil {
		return err
	}
	if in.Capacity.Set && in.Capacity.Value <= 0 {
		return fmt.Errorf("capacity must be positive")
	}
	if err := Required(in.IsActive, create, true, "is_active"); err != nil {
		return err
	}
	return nil
}
