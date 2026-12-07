// Package settings holds the site's settings, one typed section at a time,
// as an admin saved them.
package settings

import (
	"encoding/json"
	"sync/atomic"
)

// Section is one group of settings, stored as one row and edited on one
// tab of the Site settings page.
type Section interface {
	Section() string
}

// Store keeps the saved sections in memory. Like the translator, it is
// replaced whole when an admin saves, so a request never reads half of a
// change.
type Store struct {
	current atomic.Pointer[snapshot]
}

type snapshot struct {
	version string
	loaded  bool
	values  map[string]json.RawMessage
}

func NewStore() *Store {
	s := &Store{}
	s.current.Store(&snapshot{values: map[string]json.RawMessage{}})

	return s
}

// Version reports the version last loaded, and whether anything has been.
func (s *Store) Version() (string, bool) {
	current := s.current.Load()

	return current.version, current.loaded
}

func (s *Store) Reload(version string, values map[string]json.RawMessage) {
	s.current.Store(&snapshot{version: version, loaded: true, values: values})
}

// Get returns section T as saved, or its zero value when it never was. A
// saved field the struct no longer has is ignored, and a field it gained
// since keeps its zero value.
func Get[T Section](s *Store) T {
	var section T
	if raw, ok := s.current.Load().values[section.Section()]; ok {
		_ = json.Unmarshal(raw, &section)
	}

	return section
}

// Redactor is a section with values the audit log must not show, such as
// a secret key.
type Redactor interface {
	Redacted() any
}
