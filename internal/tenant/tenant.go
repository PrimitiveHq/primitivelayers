// Package tenant implements multi-tenant namespace isolation with resource
// quotas, ABAC policy integration, cross-tenant sharing, and audit logging.
package tenant

import (
	"fmt"
	"sync"
	"time"
)

// Tenant represents an isolated tenant in the system.
type Tenant struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Namespaces  []string          `json:"namespaces"`
	Quotas      ResourceQuotas    `json:"quotas"`
	CreatedAt   time.Time         `json:"created_at"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// Namespace represents a logical grouping within a tenant.
type Namespace struct {
	ID       string         `json:"id"`
	TenantID string         `json:"tenant_id"`
	Name     string         `json:"name"`
	Quotas   ResourceQuotas `json:"quotas"`
	Usage    ResourceUsage  `json:"usage"`
}

// ResourceQuotas defines limits for a tenant or namespace.
type ResourceQuotas struct {
	MaxPrimitives    int   `json:"max_primitives"`
	MaxCompositions  int   `json:"max_compositions"`
	StorageBytes     int64 `json:"storage_bytes"`
}

// ResourceUsage tracks current resource consumption.
type ResourceUsage struct {
	Primitives    int   `json:"primitives"`
	Compositions  int   `json:"compositions"`
	StorageBytes  int64 `json:"storage_bytes"`
}

// Address represents a fully qualified tenant/namespace/primitive-id address.
type Address struct {
	TenantID    string `json:"tenant_id"`
	Namespace   string `json:"namespace"`
	PrimitiveID string `json:"primitive_id"`
}

// String returns the canonical string form: tenant/namespace/primitive-id.
func (a Address) String() string {
	return fmt.Sprintf("%s/%s/%s", a.TenantID, a.Namespace, a.PrimitiveID)
}

// ParseAddress parses "tenant/namespace/primitive" into an Address.
func ParseAddress(s string) (Address, error) {
	var addr Address
	parts := splitAddress(s)
	if len(parts) != 3 {
		return addr, fmt.Errorf("invalid address %q: expected tenant/namespace/primitive", s)
	}
	addr.TenantID = parts[0]
	addr.Namespace = parts[1]
	addr.PrimitiveID = parts[2]
	return addr, nil
}

func splitAddress(s string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '/' {
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	parts = append(parts, s[start:])
	return parts
}

// SharePolicy defines cross-tenant sharing rules.
type SharePolicy struct {
	SourceTenant string   `json:"source_tenant"`
	TargetTenant string   `json:"target_tenant"`
	Namespace    string   `json:"namespace"`
	Permissions  []string `json:"permissions"` // "read", "use", "fork"
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

// AuditEntry records a tenant-scoped action for audit logging.
type AuditEntry struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	Namespace  string    `json:"namespace,omitempty"`
	Action     string    `json:"action"`
	Resource   string    `json:"resource"`
	Actor      string    `json:"actor"`
	Timestamp  time.Time `json:"timestamp"`
	Details    map[string]interface{} `json:"details,omitempty"`
}

// Manager manages tenants, namespaces, quotas, sharing, and audit logging.
type Manager struct {
	mu        sync.RWMutex
	tenants   map[string]*Tenant
	namespaces map[string]*Namespace // key: tenantID/namespace
	shares    []SharePolicy
	audit     []AuditEntry
	maxAudit  int
}

// NewManager creates a new tenant manager.
func NewManager() *Manager {
	return &Manager{
		tenants:    make(map[string]*Tenant),
		namespaces: make(map[string]*Namespace),
		maxAudit:   10000,
	}
}

// CreateTenant registers a new tenant.
func (m *Manager) CreateTenant(t *Tenant) error {
	if t.ID == "" {
		return fmt.Errorf("tenant ID is required")
	}
	if t.Name == "" {
		return fmt.Errorf("tenant name is required")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.tenants[t.ID]; exists {
		return fmt.Errorf("tenant %q already exists", t.ID)
	}

	t.CreatedAt = time.Now().UTC()
	m.tenants[t.ID] = t

	m.logAudit(t.ID, "", "tenant.created", t.ID, "system", nil)
	return nil
}

// GetTenant retrieves a tenant by ID.
func (m *Manager) GetTenant(id string) (*Tenant, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	t, ok := m.tenants[id]
	if !ok {
		return nil, fmt.Errorf("tenant %q not found", id)
	}
	return t, nil
}

// ListTenants returns all tenants.
func (m *Manager) ListTenants() []*Tenant {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]*Tenant, 0, len(m.tenants))
	for _, t := range m.tenants {
		result = append(result, t)
	}
	return result
}

// CreateNamespace creates a namespace within a tenant.
func (m *Manager) CreateNamespace(ns *Namespace) error {
	if ns.TenantID == "" || ns.ID == "" {
		return fmt.Errorf("tenant_id and namespace id are required")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.tenants[ns.TenantID]; !ok {
		return fmt.Errorf("tenant %q not found", ns.TenantID)
	}

	key := ns.TenantID + "/" + ns.ID
	if _, exists := m.namespaces[key]; exists {
		return fmt.Errorf("namespace %q already exists in tenant %q", ns.ID, ns.TenantID)
	}

	m.namespaces[key] = ns
	m.tenants[ns.TenantID].Namespaces = append(m.tenants[ns.TenantID].Namespaces, ns.ID)

	m.logAudit(ns.TenantID, ns.ID, "namespace.created", ns.ID, "system", nil)
	return nil
}

// GetNamespace retrieves a namespace.
func (m *Manager) GetNamespace(tenantID, nsID string) (*Namespace, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	key := tenantID + "/" + nsID
	ns, ok := m.namespaces[key]
	if !ok {
		return nil, fmt.Errorf("namespace %q not found in tenant %q", nsID, tenantID)
	}
	return ns, nil
}

// CheckQuota validates that registering a new primitive doesn't exceed quotas.
func (m *Manager) CheckQuota(tenantID, nsID string) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	key := tenantID + "/" + nsID
	ns, ok := m.namespaces[key]
	if !ok {
		return fmt.Errorf("namespace %q not found in tenant %q", nsID, tenantID)
	}

	if ns.Quotas.MaxPrimitives > 0 && ns.Usage.Primitives >= ns.Quotas.MaxPrimitives {
		return fmt.Errorf("namespace %q in tenant %q has reached max primitives quota (%d)", nsID, tenantID, ns.Quotas.MaxPrimitives)
	}
	if ns.Quotas.StorageBytes > 0 && ns.Usage.StorageBytes >= ns.Quotas.StorageBytes {
		return fmt.Errorf("namespace %q in tenant %q has reached storage quota", nsID, tenantID)
	}

	return nil
}

// IncrementUsage increments resource usage for a namespace.
func (m *Manager) IncrementUsage(tenantID, nsID string, primitives int, bytes int64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := tenantID + "/" + nsID
	if ns, ok := m.namespaces[key]; ok {
		ns.Usage.Primitives += primitives
		ns.Usage.StorageBytes += bytes
	}
}

// AddSharePolicy creates a cross-tenant sharing policy.
func (m *Manager) AddSharePolicy(policy SharePolicy) error {
	if policy.SourceTenant == "" || policy.TargetTenant == "" {
		return fmt.Errorf("source and target tenant IDs are required")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.tenants[policy.SourceTenant]; !ok {
		return fmt.Errorf("source tenant %q not found", policy.SourceTenant)
	}
	if _, ok := m.tenants[policy.TargetTenant]; !ok {
		return fmt.Errorf("target tenant %q not found", policy.TargetTenant)
	}

	policy.CreatedAt = time.Now().UTC()
	m.shares = append(m.shares, policy)

	m.logAudit(policy.SourceTenant, policy.Namespace, "share.created",
		fmt.Sprintf("%s->%s", policy.SourceTenant, policy.TargetTenant), "system",
		map[string]interface{}{"permissions": policy.Permissions})

	return nil
}

// CanAccess checks if a tenant has access to a resource in another tenant.
func (m *Manager) CanAccess(sourceTenant, targetTenant, namespace, permission string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if sourceTenant == targetTenant {
		return true
	}

	now := time.Now()
	for _, share := range m.shares {
		if share.SourceTenant != sourceTenant && share.TargetTenant != targetTenant {
			continue
		}
		if share.Namespace != "" && share.Namespace != namespace {
			continue
		}
		if share.ExpiresAt != nil && now.After(*share.ExpiresAt) {
			continue
		}
		for _, p := range share.Permissions {
			if p == permission {
				return true
			}
		}
	}

	return false
}

// GetAuditLog returns recent audit entries for a tenant.
func (m *Manager) GetAuditLog(tenantID string, limit int) []AuditEntry {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var entries []AuditEntry
	for i := len(m.audit) - 1; i >= 0 && len(entries) < limit; i-- {
		if m.audit[i].TenantID == tenantID || tenantID == "" {
			entries = append(entries, m.audit[i])
		}
	}
	return entries
}

func (m *Manager) logAudit(tenantID, namespace, action, resource, actor string, details map[string]interface{}) {
	entry := AuditEntry{
		ID:        fmt.Sprintf("audit_%d", len(m.audit)+1),
		TenantID:  tenantID,
		Namespace: namespace,
		Action:    action,
		Resource:  resource,
		Actor:     actor,
		Timestamp: time.Now().UTC(),
		Details:   details,
	}
	m.audit = append(m.audit, entry)
	if len(m.audit) > m.maxAudit {
		m.audit = m.audit[len(m.audit)-m.maxAudit:]
	}
}

// ExtractTenantHeader extracts the tenant ID from X-PL-Tenant header.
func ExtractTenantHeader(header string) string {
	return header
}
