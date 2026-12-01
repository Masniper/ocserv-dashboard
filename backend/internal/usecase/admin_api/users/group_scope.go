package ocservuser

import (
	"encoding/json"

	"github.com/mmtaee/ocserv-dashboard/backend/internal/authz"
	"github.com/mmtaee/ocserv-dashboard/backend/internal/models"
)

// requireConfigAllowed keeps group-restricted staff from setting per-user ocserv config:
// routes, no-routes, a static IP or DNS on a user would sidestep the group's settings.
func requireConfigAllowed(principal authz.Principal, config *models.OcservUserConfig) error {
	if !principal.GroupRestricted() || configIsEmpty(config) {
		return nil
	}
	return authz.ErrForbidden
}

func requireUpdateAllowed(principal authz.Principal, input UpdateOcservUserData) error {
	if input.Group != nil {
		if err := principal.RequireGroup(*input.Group); err != nil {
			return err
		}
	}
	return requireConfigAllowed(principal, input.Config)
}

// configIsEmpty treats nil, "", 0, false and empty lists as unset, which is what the
// admin UI sends when no per-user option is filled in.
func configIsEmpty(config *models.OcservUserConfig) bool {
	if config == nil {
		return true
	}
	raw, err := json.Marshal(config)
	if err != nil {
		return false
	}
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		return false
	}
	for _, value := range fields {
		switch v := value.(type) {
		case nil:
		case string:
			if v != "" {
				return false
			}
		case float64:
			if v != 0 {
				return false
			}
		case bool:
			if v {
				return false
			}
		case []any:
			if len(v) != 0 {
				return false
			}
		default:
			return false
		}
	}
	return true
}
