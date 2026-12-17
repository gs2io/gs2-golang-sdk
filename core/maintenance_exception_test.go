package core

import "testing"

// A maintenance is a 426 too: it is told apart by its detail and keeps the errors of the upgrade required exception.
func TestNewUpgradeRequiredExceptionTellsMaintenanceApart(t *testing.T) {
	message := func(v string) *string { return &v }
	maintenance := NewUpgradeRequiredException([]RequestError{{Message: message("version.maintenance.gacha.error.maintenance")}}, nil)
	m, ok := maintenance.(MaintenanceException)
	if !ok {
		t.Fatalf("a maintenance is %T", maintenance)
	}
	if len(m.UpgradeRequiredException.Errors) != 1 {
		t.Errorf("the errors were lost: %+v", m)
	}
	outdated := NewUpgradeRequiredException([]RequestError{{Message: message("version.versionProof.app.error.outdated")}}, nil)
	if _, ok := outdated.(UpgradeRequiredException); !ok {
		t.Errorf("an outdated version is %T", outdated)
	}
}
