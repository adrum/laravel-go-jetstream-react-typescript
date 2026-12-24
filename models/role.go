package models

import "slices"

// Role is a set of permissions that a team member may hold.
type Role struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

// Roles are the roles that team owners may give their members. Their
// permissions are also the abilities that API tokens may hold.
var Roles = []Role{
	{
		Key:         "admin",
		Name:        "Administrator",
		Description: "Administrator users can perform any action.",
		Permissions: []string{"create", "read", "update", "delete"},
	},
	{
		Key:         "editor",
		Name:        "Editor",
		Description: "Editor users have the ability to read, create, and update.",
		Permissions: []string{"read", "create", "update"},
	},
}

// @chisel-api
// DefaultTokenPermissions are checked when a user creates a new API token.
var DefaultTokenPermissions = []string{"read"}

// @end-chisel-api

// OwnerRole is the role of a team's owner, who may do everything.
var OwnerRole = Role{Key: "owner", Name: "Owner", Permissions: []string{"*"}}

// FindRole returns the role with the key, or nil if there is none.
func FindRole(key string) *Role {
	for _, role := range Roles {
		if role.Key == key {
			return &role
		}
	}

	return nil
}

// Permissions returns every role's permissions, sorted and without
// duplicates.
func Permissions() []string {
	var permissions []string
	for _, role := range Roles {
		permissions = append(permissions, role.Permissions...)
	}

	slices.Sort(permissions)

	return slices.Compact(permissions)
}

// ValidPermissions keeps the permissions that a role grants, in their order.
func ValidPermissions(permissions []string) []string {
	known := Permissions()
	valid := []string{}
	for _, permission := range permissions {
		if slices.Contains(known, permission) && !slices.Contains(valid, permission) {
			valid = append(valid, permission)
		}
	}

	return valid
}
