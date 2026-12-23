package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
)

// Permission is one thing a user may be allowed to do.
type Permission string

const (
	PermServerView    Permission = "server.view"    // list servers, see status and logs
	PermServerControl Permission = "server.control" // start and stop
	PermServerConsole Permission = "server.console" // send console commands
	PermServerCreate  Permission = "server.create"
	PermServerDelete  Permission = "server.delete"
	PermServerConfig  Permission = "server.config" // change game settings
	PermServerMods    Permission = "server.mods"   // upload and delete mod files
	PermUsersView     Permission = "users.view"
	PermUsersManage   Permission = "users.manage" // change roles
	PermAuditView     Permission = "audit.view"   // read the audit log
	PermHostView      Permission = "host.view"    // see the machine's CPU, memory and disk
)

// Role is a named set of permissions. Values match the GraphQL Role enum
// and are what's stored in the users table.
type Role string

const (
	RoleAdmiral  Role = "ADMIRAL"  // the owner: one per install, can't be demoted
	RoleCaptain  Role = "CAPTAIN"  // runs servers and manages users; can't create or delete servers
	RoleOperator Role = "OPERATOR" // runs servers and their consoles
	RoleCrew     Role = "CREW"     // starts and stops servers
	RoleVisitor  Role = "VISITOR"  // looks, doesn't touch
)

// rolePermissions is the whole permission model in one place. To change
// what a role can do, edit this map; every check reads from it.
var rolePermissions = map[Role][]Permission{
	RoleAdmiral: allPermissions,
	RoleCaptain: {
		PermServerView, PermServerControl, PermServerConsole, PermServerConfig, PermServerMods,
		PermUsersView, PermUsersManage, PermAuditView, PermHostView,
	},
	RoleOperator: {PermServerView, PermServerControl, PermServerConsole, PermUsersView, PermHostView},
	RoleCrew:     {PermServerView, PermServerControl},
	RoleVisitor:  {PermServerView},
}

// allPermissions is every permission, which only the Admiral has.
var allPermissions = []Permission{
	PermServerView, PermServerControl, PermServerConsole,
	PermServerCreate, PermServerDelete, PermServerConfig, PermServerMods, PermUsersView, PermUsersManage, PermAuditView, PermHostView,
}

var (
	// ErrForbidden means the user is logged in but their role doesn't allow
	// the action. It's wrapped with the permission that was missing.
	ErrForbidden = errors.New("permission denied")

	// ErrInvalidRole is returned for a role name that doesn't exist.
	ErrInvalidRole = errors.New("unknown role")

	// ErrOutranked means the target account's role, or the role being
	// given, is the same as or above the user's own.
	ErrOutranked = errors.New("you can only manage roles below your own")

	// ErrAdmiralAccount means the action would reset or delete the
	// Admiral's account, which only the machine's owner can do.
	ErrAdmiralAccount = errors.New("the Admiral's account can only be changed on the machine: leviathan user passphrase <name>")

	// ErrAdmiralRole means the change would add, remove or demote the
	// Admiral. Ownership moves only from the machine, with the CLI.
	ErrAdmiralRole = errors.New("the Admiral role can only be transferred with: leviathan user role <name> ADMIRAL")
)

// Roles returns every role, most powerful first.
func Roles() []Role {
	return []Role{RoleAdmiral, RoleCaptain, RoleOperator, RoleCrew, RoleVisitor}
}

// Valid reports whether r is a known role.
func (r Role) Valid() bool {
	_, ok := rolePermissions[r]
	return ok
}

// Permissions returns what r allows. Unknown roles allow nothing.
func (r Role) Permissions() []Permission {
	return slices.Clone(rolePermissions[r]) // a copy, so callers can't edit the map's slice
}

// rank is r's place in Roles(): 0 for the Admiral, higher is weaker.
// Unknown roles rank below everyone.
func (r Role) rank() int {
	if i := slices.Index(Roles(), r); i >= 0 {
		return i
	}

	return len(Roles())
}

// Outranks reports whether r is strictly more powerful than other. A user
// may only create, change or delete accounts their role outranks, so a
// Captain can't touch another Captain.
func (r Role) Outranks(other Role) bool {
	return r.rank() < other.rank()
}

// Can reports whether r includes p.
func (r Role) Can(p Permission) bool {
	return slices.Contains(rolePermissions[r], p)
}

// requirePermission returns the logged-in user if their role includes p.
// Every service method that reads or changes something starts with it.
func requirePermission(ctx context.Context, p Permission) (User, error) {
	u, err := requireUser(ctx)
	if err != nil {
		return User{}, err
	}
	if !u.Role.Can(p) {
		return User{}, fmt.Errorf("%w: needs %s", ErrForbidden, p)
	}
	return u, nil
}
