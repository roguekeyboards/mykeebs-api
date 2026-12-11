package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type dumpManifest struct {
	ToolVersion   string         `json:"tool_version"`
	DumpedAt      time.Time      `json:"dumped_at"`
	SourceBaseURL string         `json:"source_base_url"`
	SourceSubject string         `json:"source_subject"`
	Counts        map[string]int `json:"counts"`
}

type imageManifestEntry struct {
	ImageID     string `json:"image_id,omitempty"` // empty for a single-slot image
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Bytes       int    `json:"bytes"`
	SHA256      string `json:"sha256"`
}

type idMap struct {
	TargetSubject string                    `json:"target_subject"`
	RestoredAt    time.Time                 `json:"restored_at"`
	Keyboards     map[string]*mappedEntity  `json:"keyboards"`
	Switches      map[string]*mappedEntity  `json:"switches"`
	ECParts       map[string]*mappedEntity  `json:"ec_parts"`
	KeycapSets    map[string]*mappedKeycaps `json:"keycap_sets"`
	Deskmats      map[string]*mappedEntity  `json:"deskmats"`
	Artisans      map[string]*mappedEntity  `json:"artisans"`
	Builds        map[string]*mappedEntity  `json:"builds"`

	path string
}

// mappedEntity's maps take a dumped id to its restored one.
type mappedEntity struct {
	NewID  string            `json:"new_id"`
	Images map[string]string `json:"images,omitempty"`
	Plates map[string]string `json:"plates,omitempty"`
	PCBs   map[string]string `json:"pcbs,omitempty"`
}

type mappedKeycaps struct {
	NewID string            `json:"new_id"`
	Kits  map[string]string `json:"kits"`
}

func newIDMap(dir, targetSubject string) *idMap {
	return &idMap{
		TargetSubject: targetSubject,
		RestoredAt:    time.Now(),
		Keyboards:     map[string]*mappedEntity{},
		Switches:      map[string]*mappedEntity{},
		ECParts:       map[string]*mappedEntity{},
		KeycapSets:    map[string]*mappedKeycaps{},
		Deskmats:      map[string]*mappedEntity{},
		Artisans:      map[string]*mappedEntity{},
		Builds:        map[string]*mappedEntity{},
		path:          filepath.Join(dir, "id-map.json"),
	}
}

func loadOrNewIDMap(dir, targetSubject string) (*idMap, error) {
	path := filepath.Join(dir, "id-map.json")
	data, err := os.ReadFile(path) //nolint:gosec // path is inside the dump dir.
	if os.IsNotExist(err) {
		return newIDMap(dir, targetSubject), nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	var m idMap
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	if m.TargetSubject != "" && m.TargetSubject != targetSubject {
		return nil, fmt.Errorf("%s was written for subject %q but this restore is for %q; use a fresh dump copy", path, m.TargetSubject, targetSubject)
	}
	m.TargetSubject = targetSubject
	m.path = path
	m.ensureMaps()
	return &m, nil
}

func (m *idMap) ensureMaps() {
	if m.Keyboards == nil {
		m.Keyboards = map[string]*mappedEntity{}
	}
	if m.Switches == nil {
		m.Switches = map[string]*mappedEntity{}
	}
	if m.ECParts == nil {
		m.ECParts = map[string]*mappedEntity{}
	}
	if m.KeycapSets == nil {
		m.KeycapSets = map[string]*mappedKeycaps{}
	}
	if m.Deskmats == nil {
		m.Deskmats = map[string]*mappedEntity{}
	}
	if m.Artisans == nil {
		m.Artisans = map[string]*mappedEntity{}
	}
	if m.Builds == nil {
		m.Builds = map[string]*mappedEntity{}
	}
}

func (m *idMap) save() error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding id-map: %w", err)
	}
	if err := os.WriteFile(m.path, data, 0o600); err != nil {
		return fmt.Errorf("writing %s: %w", m.path, err)
	}
	return nil
}

func writeJSONFile(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding %s: %w", path, err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}

func readJSONFile(path string, v any) error {
	data, err := os.ReadFile(path) //nolint:gosec // path is inside the dump dir.
	if err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("parsing %s: %w", path, err)
	}
	return nil
}
