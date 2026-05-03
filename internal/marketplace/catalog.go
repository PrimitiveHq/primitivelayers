// Package marketplace extends the hosted registry with public namespaces,
// versioned publishing, semantic search, and dependency resolution
// for a community-driven primitive marketplace.
package marketplace

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// PackageVisibility controls primitive set visibility.
type PackageVisibility string

const (
	VisibilityPublic  PackageVisibility = "public"
	VisibilityPrivate PackageVisibility = "private"
)

// Package represents a published primitive set in the marketplace.
type Package struct {
	Name         string                `json:"name"`
	Namespace    string                `json:"namespace"`
	Description  string                `json:"description,omitempty"`
	Version      string                `json:"version"`
	Primitives   []*primitives.Primitive `json:"primitives"`
	Dependencies []Dependency          `json:"dependencies,omitempty"`
	Visibility   PackageVisibility     `json:"visibility"`
	Author       string                `json:"author"`
	License      string                `json:"license,omitempty"`
	Tags         []string              `json:"tags,omitempty"`
	Downloads    int64                 `json:"downloads"`
	Rating       float64               `json:"rating"`
	RatingCount  int                   `json:"rating_count"`
	Hash         string                `json:"hash"`
	PublishedAt  time.Time             `json:"published_at"`
	CreatedAt    time.Time             `json:"created_at"`
}

// FullName returns the fully-qualified package name (namespace/name).
func (p *Package) FullName() string {
	return p.Namespace + "/" + p.Name
}

// Dependency specifies a required package.
type Dependency struct {
	Name       string `json:"name"`
	Version    string `json:"version"`
	VersionReq string `json:"version_req,omitempty"`
}

// LockEntry is a resolved dependency entry in pl.lock.
type LockEntry struct {
	Name     string `json:"name"`
	Version  string `json:"version"`
	Hash     string `json:"hash"`
	Resolved bool   `json:"resolved"`
}

// LockFile represents the pl.lock dependency lock file.
type LockFile struct {
	Entries []LockEntry `json:"entries"`
}

// Catalog is the in-memory marketplace catalog.
type Catalog struct {
	mu       sync.RWMutex
	packages map[string]map[string]*Package // key: fullName -> version -> Package
	latest   map[string]*Package            // key: fullName -> latest version
}

// NewCatalog creates a new marketplace catalog.
func NewCatalog() *Catalog {
	return &Catalog{
		packages: make(map[string]map[string]*Package),
		latest:   make(map[string]*Package),
	}
}

// Publish publishes a package to the marketplace.
func (c *Catalog) Publish(pkg *Package) error {
	if pkg.Name == "" || pkg.Namespace == "" || pkg.Version == "" {
		return fmt.Errorf("name, namespace, and version are required")
	}
	if len(pkg.Primitives) == 0 {
		return fmt.Errorf("at least one primitive is required")
	}

	for _, p := range pkg.Primitives {
		if errs := p.Validate(); len(errs) > 0 {
			return fmt.Errorf("primitive %s validation failed: %s", p.ID, errs[0].Message)
		}
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	fullName := pkg.FullName()
	if c.packages[fullName] == nil {
		c.packages[fullName] = make(map[string]*Package)
	}

	// Check for duplicate version
	if _, exists := c.packages[fullName][pkg.Version]; exists {
		return fmt.Errorf("version %s already published for %s", pkg.Version, fullName)
	}

	now := time.Now().UTC()
	pkg.PublishedAt = now
	if pkg.CreatedAt.IsZero() {
		pkg.CreatedAt = now
	}
	pkg.Hash = computePkgHash(pkg)

	c.packages[fullName][pkg.Version] = pkg
	c.latest[fullName] = pkg

	return nil
}

// Get retrieves a specific version of a package.
func (c *Catalog) Get(fullName, version string) (*Package, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	versions, ok := c.packages[fullName]
	if !ok {
		return nil, fmt.Errorf("package not found: %s", fullName)
	}

	if version == "" || version == "latest" {
		pkg, ok := c.latest[fullName]
		if !ok {
			return nil, fmt.Errorf("no versions found for %s", fullName)
		}
		return pkg, nil
	}

	pkg, ok := versions[version]
	if !ok {
		return nil, fmt.Errorf("version %s not found for %s", version, fullName)
	}
	return pkg, nil
}

// Install returns the primitives from a package, incrementing download count.
func (c *Catalog) Install(fullName, version string) ([]*primitives.Primitive, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	versions, ok := c.packages[fullName]
	if !ok {
		return nil, fmt.Errorf("package not found: %s", fullName)
	}

	var pkg *Package
	if version == "" || version == "latest" {
		pkg = c.latest[fullName]
	} else {
		pkg, ok = versions[version]
		if !ok {
			return nil, fmt.Errorf("version %s not found for %s", version, fullName)
		}
	}

	pkg.Downloads++
	return pkg.Primitives, nil
}

// SearchResult holds a search result with its relevance score.
type SearchResult struct {
	Package *Package `json:"package"`
	Score   float64  `json:"score"`
}

// Search performs a keyword search across public packages.
func (c *Catalog) Search(query string, tags []string, limit int) []SearchResult {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if limit <= 0 || limit > 100 {
		limit = 20
	}

	var results []SearchResult
	queryLower := strings.ToLower(query)

	for _, pkg := range c.latest {
		if pkg.Visibility != VisibilityPublic && query != "" {
			continue
		}

		score := 0.0

		if query != "" {
			if strings.Contains(strings.ToLower(pkg.Name), queryLower) {
				score += 10.0
			}
			if strings.Contains(strings.ToLower(pkg.Description), queryLower) {
				score += 5.0
			}
			if strings.Contains(strings.ToLower(pkg.Namespace), queryLower) {
				score += 3.0
			}
			for _, tag := range pkg.Tags {
				if strings.Contains(strings.ToLower(tag), queryLower) {
					score += 2.0
				}
			}
			for _, p := range pkg.Primitives {
				if strings.Contains(strings.ToLower(p.ID), queryLower) {
					score += 1.0
				}
			}
		} else {
			score = float64(pkg.Downloads) / 100.0
		}

		// Tag filtering
		if len(tags) > 0 {
			tagMatch := false
			for _, reqTag := range tags {
				for _, pkgTag := range pkg.Tags {
					if strings.EqualFold(reqTag, pkgTag) {
						tagMatch = true
						break
					}
				}
				if tagMatch {
					break
				}
			}
			if !tagMatch {
				continue
			}
		}

		if score > 0 || query == "" {
			results = append(results, SearchResult{Package: pkg, Score: score})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if len(results) > limit {
		results = results[:limit]
	}

	return results
}

// ListVersions returns all versions of a package.
func (c *Catalog) ListVersions(fullName string) []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	versions, ok := c.packages[fullName]
	if !ok {
		return nil
	}

	result := make([]string, 0, len(versions))
	for v := range versions {
		result = append(result, v)
	}
	sort.Strings(result)
	return result
}

// ResolveDependencies resolves all transitive dependencies for a package.
func (c *Catalog) ResolveDependencies(fullName, version string) (*LockFile, error) {
	lock := &LockFile{}
	visited := make(map[string]bool)
	return lock, c.resolveDeps(fullName, version, lock, visited)
}

func (c *Catalog) resolveDeps(fullName, version string, lock *LockFile, visited map[string]bool) error {
	key := fullName + "@" + version
	if visited[key] {
		return nil
	}
	visited[key] = true

	pkg, err := c.Get(fullName, version)
	if err != nil {
		return err
	}

	lock.Entries = append(lock.Entries, LockEntry{
		Name:     fullName,
		Version:  pkg.Version,
		Hash:     pkg.Hash,
		Resolved: true,
	})

	for _, dep := range pkg.Dependencies {
		if err := c.resolveDeps(dep.Name, dep.Version, lock, visited); err != nil {
			lock.Entries = append(lock.Entries, LockEntry{
				Name:     dep.Name,
				Version:  dep.Version,
				Resolved: false,
			})
		}
	}

	return nil
}

func computePkgHash(pkg *Package) string {
	data, _ := json.Marshal(struct {
		Name       string                  `json:"name"`
		Namespace  string                  `json:"namespace"`
		Version    string                  `json:"version"`
		Primitives []*primitives.Primitive `json:"primitives"`
	}{pkg.Name, pkg.Namespace, pkg.Version, pkg.Primitives})
	hash := sha256.Sum256(data)
	return fmt.Sprintf("%x", hash[:16])
}
