package authz

import (
	"errors"
	"testing"
)

func TestPrincipalOwnership(t *testing.T) {
	normal := Principal{UserID: 7, Username: "staff"}
	if err := normal.RequireOwner(7); err != nil {
		t.Fatalf("owner should be allowed: %v", err)
	}
	if err := normal.RequireOwner(8); !errors.Is(err, ErrForbidden) {
		t.Fatalf("another user's account should be forbidden, got %v", err)
	}
	superadmin := Principal{UserID: 1, Username: "admin", Superadmin: true}
	if err := superadmin.RequireOwner(8); err != nil {
		t.Fatalf("superadmin should be allowed: %v", err)
	}
}

func TestPrincipalSuperadmin(t *testing.T) {
	if err := (Principal{UserID: 7}).RequireSuperadmin(); !errors.Is(err, ErrForbidden) {
		t.Fatalf("normal user should be forbidden, got %v", err)
	}
	if err := (Principal{UserID: 1, Superadmin: true}).RequireSuperadmin(); err != nil {
		t.Fatalf("superadmin should be allowed: %v", err)
	}
}

func TestPrincipalGroupScope(t *testing.T) {
	unrestricted := Principal{UserID: 7, Username: "staff"}
	if err := unrestricted.RequireGroup("any"); err != nil {
		t.Fatalf("staff without a group limit should be allowed: %v", err)
	}
	restricted := Principal{UserID: 7, Username: "staff", AllowedGroup: "team-a"}
	if err := restricted.RequireGroup("team-a"); err != nil {
		t.Fatalf("own group should be allowed: %v", err)
	}
	if err := restricted.RequireGroup("team-b"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("another group should be forbidden, got %v", err)
	}
	if group, err := restricted.GroupFor(""); err != nil || group != "team-a" {
		t.Fatalf("empty group should default to the allowed one, got %q %v", group, err)
	}
	if _, err := restricted.GroupFor("defaults"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("defaults is not the allowed group, got %v", err)
	}
	// the limit never applies to a superadmin, even if the column is set
	super := Principal{UserID: 1, Superadmin: true, AllowedGroup: "team-a"}
	if err := super.RequireGroup("team-b"); err != nil || super.GroupRestricted() {
		t.Fatalf("superadmin must stay unrestricted: %v", err)
	}
}

func TestPrincipalGroupStaffSeesWholeGroup(t *testing.T) {
	super := Principal{UserID: 1, Superadmin: true}
	staff := Principal{UserID: 6, AllowedGroup: "team-a"}
	plain := Principal{UserID: 7}

	// restricted staff: any owner inside the group, nothing outside it
	if err := staff.RequireUserAccess(1, "team-a"); err != nil {
		t.Fatalf("staff should reach another owner's user in its group: %v", err)
	}
	if err := staff.RequireUserAccess(6, "team-b"); err == nil {
		t.Fatal("staff must not reach its own user once it is outside the group")
	}
	// unrestricted staff keep owner-based access
	if err := plain.RequireUserAccess(1, "team-a"); err == nil {
		t.Fatal("plain staff must not reach another owner's user")
	}
	if err := plain.RequireUserAccess(7, "team-a"); err != nil {
		t.Fatalf("plain staff should reach its own user: %v", err)
	}

	if super.GroupScope() != "" || plain.GroupScope() != "" || staff.GroupScope() != "team-a" {
		t.Fatal("wrong group scope")
	}
	if super.RequireScopedReports() != nil || staff.RequireScopedReports() != nil {
		t.Fatal("superadmin and group staff may read scoped reports")
	}
	if plain.RequireScopedReports() == nil || (Principal{}).RequireScopedReports() == nil {
		t.Fatal("unrestricted staff and anonymous must not read reports")
	}
}
