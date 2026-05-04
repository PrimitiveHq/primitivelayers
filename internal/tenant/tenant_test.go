package tenant

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateAndGetTenant(t *testing.T) {
	mgr := NewManager()
	err := mgr.CreateTenant(&Tenant{ID: "acme", Name: "Acme Corp"})
	require.NoError(t, err)

	tenant, err := mgr.GetTenant("acme")
	require.NoError(t, err)
	assert.Equal(t, "Acme Corp", tenant.Name)
}

func TestDuplicateTenant(t *testing.T) {
	mgr := NewManager()
	err := mgr.CreateTenant(&Tenant{ID: "acme", Name: "Acme"})
	require.NoError(t, err)

	err = mgr.CreateTenant(&Tenant{ID: "acme", Name: "Acme 2"})
	assert.Error(t, err)
}

func TestCreateNamespace(t *testing.T) {
	mgr := NewManager()
	mgr.CreateTenant(&Tenant{ID: "acme", Name: "Acme"})

	err := mgr.CreateNamespace(&Namespace{
		ID: "production", TenantID: "acme", Name: "Production",
		Quotas: ResourceQuotas{MaxPrimitives: 100, StorageBytes: 1024 * 1024},
	})
	require.NoError(t, err)

	ns, err := mgr.GetNamespace("acme", "production")
	require.NoError(t, err)
	assert.Equal(t, 100, ns.Quotas.MaxPrimitives)
}

func TestCheckQuota(t *testing.T) {
	mgr := NewManager()
	mgr.CreateTenant(&Tenant{ID: "acme", Name: "Acme"})
	mgr.CreateNamespace(&Namespace{
		ID: "prod", TenantID: "acme",
		Quotas: ResourceQuotas{MaxPrimitives: 2},
	})

	assert.NoError(t, mgr.CheckQuota("acme", "prod"))

	mgr.IncrementUsage("acme", "prod", 2, 0)
	assert.Error(t, mgr.CheckQuota("acme", "prod"))
}

func TestCrossTenantSharing(t *testing.T) {
	mgr := NewManager()
	mgr.CreateTenant(&Tenant{ID: "acme", Name: "Acme"})
	mgr.CreateTenant(&Tenant{ID: "beta", Name: "Beta"})

	assert.False(t, mgr.CanAccess("beta", "acme", "shared", "read"))

	err := mgr.AddSharePolicy(SharePolicy{
		SourceTenant: "acme",
		TargetTenant: "beta",
		Permissions:  []string{"read", "use"},
	})
	require.NoError(t, err)

	assert.True(t, mgr.CanAccess("acme", "beta", "shared", "read"))
}

func TestParseAddress(t *testing.T) {
	addr, err := ParseAddress("acme/production/metric-card")
	require.NoError(t, err)
	assert.Equal(t, "acme", addr.TenantID)
	assert.Equal(t, "production", addr.Namespace)
	assert.Equal(t, "metric-card", addr.PrimitiveID)
	assert.Equal(t, "acme/production/metric-card", addr.String())
}

func TestParseAddressInvalid(t *testing.T) {
	_, err := ParseAddress("invalid")
	assert.Error(t, err)
}

func TestAuditLog(t *testing.T) {
	mgr := NewManager()
	mgr.CreateTenant(&Tenant{ID: "acme", Name: "Acme"})

	entries := mgr.GetAuditLog("acme", 10)
	assert.Len(t, entries, 1)
	assert.Equal(t, "tenant.created", entries[0].Action)
}

func TestSameTenantAccess(t *testing.T) {
	mgr := NewManager()
	assert.True(t, mgr.CanAccess("acme", "acme", "ns", "read"))
}
