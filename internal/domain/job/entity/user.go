package entity

import (
	"time"
	"github.com/google/uuid"
)

type Role string

const (
	RoleAdmin  Role = "admin"
	RoleUser   Role = "user"
	RoleViewer Role = "viewer"
)

type User struct {
	id        uuid.UUID
	username  string
	email     string
	role      Role
	isActive  bool
	createdAt time.Time
	updatedAt time.Time
}

func NewUser(username, email string, role Role) *User {
	return &User{
		id:        uuid.New(),
		username:  username,
		email:     email,
		role:      role,
		isActive:  true,
		createdAt: time.Now(),
		updatedAt: time.Now(),
	}
}

func (u *User) ID() uuid.UUID {
	return u.id
}

func (u *User) Username() string {
	return u.username
}

func (u *User) Email() string {
	return u.email
}

func (u *User) Role() Role {
	return u.role
}

func (u *User) IsActive() bool {
	return u.isActive
}

func (u *User) CreatedAt() time.Time {
	return u.createdAt
}

func (u *User) UpdatedAt() time.Time {
	return u.updatedAt
}

func (u *User) CanCreateJob() bool {
	return u.role == RoleAdmin || u.role == RoleUser
}

func (u *User) CanEditJob(creatorID uuid.UUID) bool {
	return u.role == RoleAdmin || (u.role == RoleUser && u.id == creatorID)
}

func (u *User) CanDeleteJob(creatorID uuid.UUID) bool {
	return u.role == RoleAdmin || (u.role == RoleUser && u.id == creatorID)
}

func (u *User) CanViewJob(creatorID uuid.UUID) bool {
	return u.role == RoleAdmin || u.id == creatorID
}

func (u *User) UpdateRole(role Role) {
	u.role = role
	u.updatedAt = time.Now()
}

func (u *User) Deactivate() {
	u.isActive = false
	u.updatedAt = time.Now()
}

func (u *User) Activate() {
	u.isActive = true
	u.updatedAt = time.Now()
}

func ReconstructUser(
	id uuid.UUID,
	username  string,
	email     string,
	role      Role,
	isActive  bool,
	createdAt time.Time,
	updatedAt time.Time,
	) (*User, error) {
		return &User{
			id: id,
			username: username,
			email: email,
			role: role,
			isActive: isActive,
			createdAt: createdAt,
			updatedAt: updatedAt,
		},nil
	}