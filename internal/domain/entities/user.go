package entities

import "errors"

var (
	ErrNotFound             = errors.New("not found")
	ErrInvalidUserName      = errors.New("user name is required")
	ErrInvalidUserCoalition = errors.New("user coalition is required")
	ErrInvalidUserCampus    = errors.New("user campus is required")
)

type User struct {
	Id        string
	Name      string
	Coalition string
	Campus    string
}

func (u *User) Validate() error {
	if u.Name == "" {
		return ErrInvalidUserName
	}
	if u.Coalition == "" {
		return ErrInvalidUserCoalition
	}
	if u.Campus == "" {
		return ErrInvalidUserCampus
	}
	return nil
}
