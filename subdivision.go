// Ported from commerceguys/addressing v2.4.0 (commit 164051e14fde8e2805096035c83964f36af22e62, MIT).
package addressing

import (
	"maps"
	"slices"
	"strings"
	"sync"
)

// Subdivision represents a PHP Subdivision, such as the Canadian province with ID "QC".
type Subdivision struct {
	country, id, locale, code, localCode, name, localName, postalCodePattern string
	repository                                                               *SubdivisionRepository
	parents                                                                  []string
	hasChildren                                                              bool
}

// CountryCode returns the country code, like PHP Subdivision::getCountryCode (e.g. "CA").
func (s *Subdivision) CountryCode() string { return s.country }

// ID returns the lookup key, like PHP Subdivision::getId (e.g. "QC").
func (s *Subdivision) ID() string { return s.id }

// Locale returns the local script locale, like PHP Subdivision::getLocale (e.g. "ja").
func (s *Subdivision) Locale() string { return s.locale }

// Code returns the label used in formatted addresses, like PHP Subdivision::getCode.
func (s *Subdivision) Code() string { return s.code }

// LocalCode returns the label in the local script, like PHP Subdivision::getLocalCode.
func (s *Subdivision) LocalCode() string { return s.localCode }

// Name returns the list label, like PHP Subdivision::getName (e.g. "Quebec").
func (s *Subdivision) Name() string { return s.name }

// LocalName returns the list label in the local script, like PHP Subdivision::getLocalName.
func (s *Subdivision) LocalName() string { return s.localName }

// PostalCodePattern returns the subdivision's pattern, like PHP Subdivision::getPostalCodePattern.
func (s *Subdivision) PostalCodePattern() string { return s.postalCodePattern }

// Parent resolves the parent subdivision, like PHP Subdivision::getParent (nil for a first-level subdivision).
func (s *Subdivision) Parent() *Subdivision {
	if len(s.parents) < 2 {
		return nil
	}
	parent, _ := s.repository.Get(s.parents[len(s.parents)-1], s.parents[:len(s.parents)-1])
	return parent
}

// HasChildren reports whether there are predefined children, like PHP Subdivision::hasChildren.
func (s *Subdivision) HasChildren() bool {
	if !s.hasChildren {
		return false
	}
	return len(s.repository.group(s.childParents()).Subdivisions) != 0
}

// Children loads ordered children on demand, like PHP Subdivision::getChildren.
func (s *Subdivision) Children() []*Subdivision {
	if !s.hasChildren {
		return nil
	}
	children, _ := s.repository.GetAll(s.childParents())
	return children
}

func (s *Subdivision) childParents() []string { return append(slices.Clone(s.parents), s.id) }

// SubdivisionListEntry is one result from PHP SubdivisionRepository::getList (e.g. {"QC", "Quebec"}).
type SubdivisionListEntry struct {
	// ID is the PHP getList key, such as "QC".
	ID string
	// Name is the PHP getList value, such as "Quebec".
	Name string
}

// SubdivisionRepositoryInterface mirrors PHP SubdivisionRepositoryInterface for lookups such as Get("QC", []string{"CA"}).
type SubdivisionRepositoryInterface interface {
	Get(id string, parents []string) (*Subdivision, error)
	GetAll(parents []string) ([]*Subdivision, error)
	GetList(parents []string, locale ...string) (map[string]string, error)
	GetOrderedList(parents []string, locale ...string) ([]SubdivisionListEntry, error)
}

// SubdivisionRepository reads built-in groups, as in PHP SubdivisionRepository (for example ["CA"]).
type SubdivisionRepository struct {
	formats AddressFormatRepositoryInterface
}

// SubdivisionOption supplies a PHP SubdivisionRepository constructor setting.
type SubdivisionOption func(*AddressFormatRepositoryInterface)

// WithSubdivisionAddressFormats sets the addressFormatRepository from PHP SubdivisionRepository::__construct.
func WithSubdivisionAddressFormats(formats AddressFormatRepositoryInterface) SubdivisionOption {
	return func(target *AddressFormatRepositoryInterface) { *target = formats }
}

// NewSubdivisionRepository constructs a PHP SubdivisionRepository equivalent with embedded data.
func NewSubdivisionRepository(opts ...SubdivisionOption) *SubdivisionRepository {
	var formats AddressFormatRepositoryInterface = DefaultAddressFormatRepository()
	for _, opt := range opts {
		opt(&formats)
	}
	return &SubdivisionRepository{formats: formats}
}

type subdivisionRecord struct {
	ID                string
	Name              *string `json:"name"`
	LocalName         *string `json:"local_name"`
	Code              *string `json:"code"`
	LocalCode         *string `json:"local_code"`
	PostalCodePattern string  `json:"postal_code_pattern"`
	HasChildren       bool    `json:"has_children"`
}

type subdivisionGroup struct {
	Country      string  `json:"country_code"`
	Locale       *string `json:"locale"`
	Subdivisions []subdivisionRecord
}

type subdivisionCatalog struct {
	Groups map[string]subdivisionGroup
}

var (
	defaultSubdivisions = NewSubdivisionRepository()
	subdivisionsData    = sync.OnceValue(func() subdivisionCatalog {
		return readBundle[subdivisionCatalog]("subdivisions.json.gz")
	})
)

// DefaultSubdivisionRepository returns the shared PHP SubdivisionRepository equivalent.
func DefaultSubdivisionRepository() *SubdivisionRepository { return defaultSubdivisions }

func (r *SubdivisionRepository) group(parents []string) subdivisionGroup {
	for _, parent := range parents {
		if strings.ContainsRune(parent, '\x00') {
			return subdivisionGroup{}
		}
	}
	formats := r.formats
	if formats == nil {
		formats = DefaultAddressFormatRepository()
	}
	if len(formats.Get(parents[0]).SubdivisionDataFields()) == 0 {
		return subdivisionGroup{}
	}
	return subdivisionsData().Groups[strings.Join(parents, "\x00")]
}

func (group subdivisionGroup) names(row subdivisionRecord) (string, string) {
	name := valueOr(row.Name, row.ID)
	localName := valueOr(row.LocalName, "")
	if group.Locale != nil {
		localName = valueOr(row.LocalName, name)
	}
	return name, localName
}

func valueOr(value *string, fallback string) string {
	if value == nil {
		return fallback
	}
	return *value
}

func (r *SubdivisionRepository) newSubdivision(group subdivisionGroup, row subdivisionRecord, parents []string) *Subdivision {
	name, localName := group.names(row)
	return &Subdivision{
		country: group.Country, id: row.ID, locale: valueOr(group.Locale, ""),
		name: name, localName: localName, code: valueOr(row.Code, name), localCode: valueOr(row.LocalCode, localName),
		postalCodePattern: row.PostalCodePattern, hasChildren: row.HasChildren,
		repository: r, parents: parents,
	}
}

// Get looks up one subdivision, like PHP SubdivisionRepository::get("QC", ["CA"]).
func (r *SubdivisionRepository) Get(id string, parents []string) (*Subdivision, error) {
	if len(parents) == 0 {
		return nil, ErrEmptyParents
	}
	group := r.group(parents)
	for _, row := range group.Subdivisions {
		if row.ID == id {
			return r.newSubdivision(group, row, slices.Clone(parents)), nil
		}
	}
	return nil, nil
}

// GetAll returns subdivisions in source order, like PHP SubdivisionRepository::getAll(["CA"]).
func (r *SubdivisionRepository) GetAll(parents []string) ([]*Subdivision, error) {
	if len(parents) == 0 {
		return nil, ErrEmptyParents
	}
	group := r.group(parents)
	result := make([]*Subdivision, 0, len(group.Subdivisions))
	parents = slices.Clone(parents)
	for _, row := range group.Subdivisions {
		result = append(result, r.newSubdivision(group, row, parents))
	}
	return result, nil
}

// GetList returns names by ID, like PHP SubdivisionRepository::getList(["JP"], "ja").
func (r *SubdivisionRepository) GetList(parents []string, locale ...string) (map[string]string, error) {
	entries, err := r.GetOrderedList(parents, locale...)
	if err != nil {
		return nil, err
	}
	result := make(map[string]string, len(entries))
	for _, entry := range entries {
		result[entry.ID] = entry.Name
	}
	return result, nil
}

// GetOrderedList preserves the JSON ordering of PHP SubdivisionRepository::getList(["JP"], "ja").
func (r *SubdivisionRepository) GetOrderedList(parents []string, locale ...string) ([]SubdivisionListEntry, error) {
	if len(parents) == 0 {
		return nil, ErrEmptyParents
	}
	group := r.group(parents)
	useLocal := len(locale) != 0 && MatchLocaleCandidates(locale[0], valueOr(group.Locale, ""))
	result := make([]SubdivisionListEntry, 0, len(group.Subdivisions))
	for _, row := range group.Subdivisions {
		name, local := group.names(row)
		if useLocal {
			name = local
		}
		result = append(result, SubdivisionListEntry{row.ID, name})
	}
	return result, nil
}

var subdivisionUpdates = sync.OnceValue(func() map[string]map[string]string {
	return readBundle[map[string]map[string]string]("subdivision_updates.json.gz")
})

// UpdateSubdivisionValue updates legacy values, like PHP SubdivisionUpdater::updateValue("JP", "Tokyo"), which returns "13".
func UpdateSubdivisionValue(countryCode, value string) string {
	if len(value) >= 2 {
		if updated, ok := subdivisionUpdates()[countryCode][value]; ok {
			return updated
		}
	}
	return value
}

// SubdivisionUpdateMap returns a copy of the PHP SubdivisionUpdater::getUpdateMap table, where e.g. ["JP"]["Tokyo"] is "13".
func SubdivisionUpdateMap() map[string]map[string]string {
	result := make(map[string]map[string]string, len(subdivisionUpdates()))
	for code, updates := range subdivisionUpdates() {
		result[code] = maps.Clone(updates)
	}
	return result
}
