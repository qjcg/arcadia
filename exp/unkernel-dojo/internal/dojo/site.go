package dojo

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// SiteFile is the page's runtime configuration, next to index.html. The
// dojo's browser code (web/state.ts) reads it before the desktop starts.
const SiteFile = "dojo.json"

// SiteImage is an image file next to the page.
type SiteImage struct {
	Name    string `json:"name,omitempty"`
	URL     string `json:"url"`
	Size    int64  `json:"size"`
	ImageID string `json:"imageId,omitempty"`
}

// SiteKata is a kata as the page sees it.
type SiteKata struct {
	Name    string     `json:"name"`
	Title   string     `json:"title"`
	Summary string     `json:"summary"`
	Tools   []string   `json:"tools"`
	Network bool       `json:"network"`
	Checks  []Check    `json:"checks"`
	Try     []string   `json:"try"`
	Image   *SiteImage `json:"image,omitempty"`
}

// SiteKernel are the kernel files, relative to the page.
type SiteKernel struct {
	Up  string  `json:"up"`
	SMP *string `json:"smp"`
	GL  *string `json:"gl"`
	VK  *string `json:"vk"`
}

// Site is dojo.json.
type Site struct {
	Repo    string      `json:"repo"`
	Tag     string      `json:"tag"`
	Linux   string      `json:"linux"`
	Kernel  SiteKernel  `json:"kernel"`
	Distros []SiteImage `json:"distros"`
	Katas   []SiteKata  `json:"katas"`
	Default string      `json:"default"`
	// Wisp is the guest network proxy next to the page ("wisp/"), or ""
	// on a host without one (the static export).
	Wisp string `json:"wisp"`
}

// ReadSite reads dir/dojo.json.
func ReadSite(dir string) (*Site, error) {
	data, err := os.ReadFile(filepath.Join(dir, SiteFile))
	if err != nil {
		return nil, err
	}
	var s Site
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("%s: %w", SiteFile, err)
	}
	return &s, nil
}

// Marshal encodes the site, indented.
func (s *Site) Marshal() ([]byte, error) {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// Write writes dir/dojo.json.
func (s *Site) Write(dir string) error {
	data, err := s.Marshal()
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, SiteFile), data, 0o644)
}
