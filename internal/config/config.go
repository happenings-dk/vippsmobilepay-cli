// Package config persists vipps settings and supports multiple named account
// profiles (e.g. production vs sandbox, or different sales units).
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"
)

// DefaultProfile is the profile name used when none is selected.
const DefaultProfile = "default"

// Profile holds the Vipps MobilePay API credentials and cached token for one
// sales unit / environment.
type Profile struct {
	BaseURL         string `yaml:"base_url,omitempty"`
	ClientID        string `yaml:"client_id,omitempty"`
	ClientSecret    string `yaml:"client_secret,omitempty"`
	SubscriptionKey string `yaml:"subscription_key,omitempty"`
	MerchantSerial  string `yaml:"merchant_serial_number,omitempty"`
	// Cached access token from /accesstoken/get.
	AccessToken string `yaml:"access_token,omitempty"`
	TokenExpiry int64  `yaml:"token_expiry,omitempty"` // unix seconds
}

// File is the on-disk config: a current profile plus named profiles.
type File struct {
	Current  string             `yaml:"current,omitempty"`
	Profiles map[string]Profile `yaml:"profiles,omitempty"`
}

// Path returns the config file location (~/.config/vippsmobilepay/config.yaml).
func Path() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "vippsmobilepay", "config.yaml")
}

// Load reads the config. A missing file yields an empty, usable config.
func Load() (*File, error) {
	raw, err := os.ReadFile(Path())
	if err != nil {
		if os.IsNotExist(err) {
			return &File{Profiles: map[string]Profile{}}, nil
		}
		return nil, err
	}

	var f File
	if err := yaml.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if f.Profiles == nil {
		f.Profiles = map[string]Profile{}
	}
	return &f, nil
}

// Save writes the config with 0600 permissions (it holds secrets).
func (f *File) Save() (string, error) {
	path := Path()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	out, err := yaml.Marshal(f)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, out, 0o600); err != nil {
		return "", err
	}
	return path, nil
}

// CurrentName returns the active profile name (or DefaultProfile).
func (f *File) CurrentName() string {
	if f.Current != "" {
		return f.Current
	}
	return DefaultProfile
}

// Get returns a profile by name.
func (f *File) Get(name string) (Profile, bool) {
	p, ok := f.Profiles[name]
	return p, ok
}

// Set stores a profile, creating the map if needed.
func (f *File) Set(name string, p Profile) {
	if f.Profiles == nil {
		f.Profiles = map[string]Profile{}
	}
	f.Profiles[name] = p
}

// Remove deletes a profile and clears Current if it pointed at it.
func (f *File) Remove(name string) bool {
	if _, ok := f.Profiles[name]; !ok {
		return false
	}
	delete(f.Profiles, name)
	if f.Current == name {
		f.Current = ""
	}
	return true
}

// Names returns the sorted profile names.
func (f *File) Names() []string {
	names := make([]string, 0, len(f.Profiles))
	for n := range f.Profiles {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
