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

// GroupScope is the only group whose data this principal may see; "" means every group.
func (p Principal) GroupScope() string {
	if p.GroupRestricted() {
		return p.AllowedGroup
	}
	return ""
}

// RequireUserAccess: group-restricted staff manage every user of their group whoever
// created it; other staff only the users they own.
func (p Principal) RequireUserAccess(ownerID uint, group string) error {
	if p.GroupRestricted() {
		return p.RequireGroup(group)
	}
	return p.RequireOwner(ownerID)
}

// RequireScopedReports allows the superadmin (all data) and group-restricted staff
// (their group's data) to read dashboard and report figures.
func (p Principal) RequireScopedReports() error {
	if p.UserID != 0 && (p.Superadmin || p.GroupRestricted()) {
		return nil
	}
	return ErrForbidden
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
