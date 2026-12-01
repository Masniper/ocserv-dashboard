package ocservuser

import (
	"errors"
	"testing"

	"github.com/mmtaee/ocserv-dashboard/backend/internal/authz"
	"github.com/mmtaee/ocserv-dashboard/backend/internal/models"
)

func TestConfigIsEmpty(t *testing.T) {
	empty := ""
	zero := 0
	off := false
	none := models.CSVStringList{}
	if !configIsEmpty(nil) || !configIsEmpty(&models.OcservUserConfig{}) {
		t.Fatal("nil and zero config must count as empty")
	}
	if !configIsEmpty(&models.OcservUserConfig{NBNS: &empty, SessionTimeout: &zero, RestrictToRoutes: &off, Route: &none}) {
		t.Fatal("blank values the UI sends must count as empty")
	}
	ip := "10.10.10.9"
	routes := models.CSVStringList{"0.0.0.0/0"}
	for name, cfg := range map[string]*models.OcservUserConfig{
		"static ip": {ExplicitIPv4: &ip},
		"route":     {Route: &routes},
	} {
		if configIsEmpty(cfg) {
			t.Fatalf("%s must count as a per-user override", name)
		}
	}
}

func TestRequireUpdateAllowed(t *testing.T) {
	restricted := authz.Principal{UserID: 7, Username: "staff", AllowedGroup: "team-a"}
	own, other := "team-a", "team-b"
	ip := "10.10.10.9"
	if err := requireUpdateAllowed(restricted, UpdateOcservUserData{Group: &own}); err != nil {
		t.Fatalf("moving into the own group should be allowed: %v", err)
	}
	if err := requireUpdateAllowed(restricted, UpdateOcservUserData{Group: &other}); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("moving to another group should be forbidden, got %v", err)
	}
	if err := requireUpdateAllowed(restricted, UpdateOcservUserData{Config: &models.OcservUserConfig{ExplicitIPv4: &ip}}); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("per-user config should be forbidden, got %v", err)
	}
	unrestricted := authz.Principal{UserID: 7, Username: "staff"}
	if err := requireUpdateAllowed(unrestricted, UpdateOcservUserData{Group: &other, Config: &models.OcservUserConfig{ExplicitIPv4: &ip}}); err != nil {
		t.Fatalf("staff without a group limit keeps today's behaviour: %v", err)
	}
}

func TestCreateUserRejectsForeignGroupBeforeAnyWrite(t *testing.T) {
	// zero Usecase: any repository/ocpasswd call would panic, so this also proves no write happens
	u := &Usecase{}
	restricted := authz.Principal{UserID: 7, Username: "staff", AllowedGroup: "team-a"}
	_, err := u.CreateUser(t.Context(), restricted, CreateOcservUserData{Group: "team-b", Username: "x", Password: "pw", TrafficType: models.Free})
	if !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("foreign group should be forbidden, got %v", err)
	}
	ip := "10.10.10.9"
	_, err = u.CreateUser(t.Context(), restricted, CreateOcservUserData{Group: "team-a", Username: "x", Password: "pw", TrafficType: models.Free, Config: &models.OcservUserConfig{ExplicitIPv4: &ip}})
	if !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("per-user config should be forbidden, got %v", err)
	}
}
