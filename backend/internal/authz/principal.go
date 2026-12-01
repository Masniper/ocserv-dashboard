package authz

import "errors"

var ErrForbidden = errors.New("permission denied")

type Principal struct {
	SessionID  uint
	UserID     uint
	Username   string
	Superadmin bool
	// AllowedGroup confines a staff account to one ocserv group; empty means no limit.
	AllowedGroup string
}

func (p Principal) RequireSuperadmin() error {
	if p.UserID == 0 || !p.Superadmin {
		return ErrForbidden
	}
	return nil
}

func (p Principal) RequireOwner(ownerID uint) error {
	if p.UserID != 0 && (p.Superadmin || p.UserID == ownerID) {
		return nil
	}
	return ErrForbidden
}

// GroupRestricted reports whether this principal may only manage one ocserv group.
func (p Principal) GroupRestricted() bool {
	return !p.Superadmin && p.AllowedGroup != ""
}

// RequireGroup allows any group for unrestricted principals and only AllowedGroup otherwise.
func (p Principal) RequireGroup(group string) error {
	if !p.GroupRestricted() || group == p.AllowedGroup {
		return nil
	}
	return ErrForbidden
}

// GroupFor resolves the group a new user gets: a restricted principal defaults to,
// and may only use, its AllowedGroup.
func (p Principal) GroupFor(requested string) (string, error) {
	if p.GroupRestricted() && requested == "" {
		return p.AllowedGroup, nil
	}
	if err := p.RequireGroup(requested); err != nil {
		return "", err
	}
	return requested, nil
}
