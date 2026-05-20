package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tiramission/oci-sync/internal/xdg"
	"gopkg.in/yaml.v3"
)

const (
	ConfigFileName = "oci-sync"
)

type RegistryAuth struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

type Shortcut struct {
	Repo string `yaml:"repo"`
}

type TUIConfig struct {
	Theme string `yaml:"theme,omitempty"`
}

type Config struct {
	Auths     map[string]RegistryAuth `yaml:"auths,omitempty"`
	Shortcuts map[string]Shortcut     `yaml:"shortcuts,omitempty"`
	TUI       TUIConfig               `yaml:"tui,omitempty"`
}

var globalConfig *Config

func InitConfig() error {
	paths := []string{
		".",
		filepath.Join(xdg.ConfigDir(), "oci-sync"),
	}

	for _, dir := range paths {
		configPath := filepath.Join(dir, ConfigFileName+".yaml")
		data, err := os.ReadFile(configPath)
		if err == nil {
			var cfg Config
			if err := yaml.Unmarshal(data, &cfg); err != nil {
				return fmt.Errorf("parse config %s: %w", configPath, err)
			}
			globalConfig = &cfg
			return nil
		}
	}

	globalConfig = &Config{Auths: make(map[string]RegistryAuth)}
	return nil
}

func ConfigFileUsed() string {
	paths := []string{
		".",
		filepath.Join(xdg.ConfigDir(), "oci-sync"),
	}

	for _, dir := range paths {
		configPath := filepath.Join(dir, ConfigFileName+".yaml")
		if _, err := os.Stat(configPath); err == nil {
			return configPath
		}
	}
	return ""
}

func GetRegistryAuth(host string) (RegistryAuth, bool) {
	if globalConfig == nil {
		return RegistryAuth{}, false
	}
	auth, ok := globalConfig.Auths[host]
	return auth, ok
}

func GetShortcutRepo(name string) (string, error) {
	if globalConfig == nil {
		return "", fmt.Errorf("config not initialized")
	}
	shortcut, ok := globalConfig.Shortcuts[name]
	if !ok {
		return "", fmt.Errorf("shortcut %q not found: add shortcuts.%s.repo to config", name, name)
	}
	repo := shortcut.Repo
	if repo == "" {
		return "", fmt.Errorf("shortcut %q repo is empty", name)
	}
	if strings.Contains(repo, "@") {
		return "", fmt.Errorf("shortcut %q repository must not be a digest reference (contains '@')", name)
	}
	lastColon := strings.LastIndex(repo, ":")
	lastSlash := strings.LastIndex(repo, "/")
	if lastColon > lastSlash {
		return "", fmt.Errorf("shortcut %q repository must not include a tag (found ':' after last '/')", name)
	}
	return repo, nil
}

func ShortcutNames() []string {
	if globalConfig == nil || globalConfig.Shortcuts == nil {
		return nil
	}
	names := make([]string, 0, len(globalConfig.Shortcuts))
	for name := range globalConfig.Shortcuts {
		names = append(names, name)
	}
	return names
}

type ShortcutInfo struct {
	Name string
	Repo string
}

func GetAllShortcuts() []ShortcutInfo {
	if globalConfig == nil || globalConfig.Shortcuts == nil {
		return []ShortcutInfo{}
	}
	infos := make([]ShortcutInfo, 0, len(globalConfig.Shortcuts))
	for name, shortcut := range globalConfig.Shortcuts {
		infos = append(infos, ShortcutInfo{Name: name, Repo: shortcut.Repo})
	}
	return infos
}

func HasShortcut(name string) bool {
	if globalConfig == nil || globalConfig.Shortcuts == nil {
		return false
	}
	_, ok := globalConfig.Shortcuts[name]
	return ok
}

// GetAuthHosts returns the registry hosts that have credentials configured.
func GetAuthHosts() []string {
	if globalConfig == nil || globalConfig.Auths == nil {
		return nil
	}
	hosts := make([]string, 0, len(globalConfig.Auths))
	for h := range globalConfig.Auths {
		hosts = append(hosts, h)
	}
	return hosts
}

// GetTUITheme returns the persisted TUI theme name, or "" if none set.
func GetTUITheme() string {
	if globalConfig == nil {
		return ""
	}
	return globalConfig.TUI.Theme
}

// writableConfigPath returns the path used for read/write of the user config.
// It prefers an already-loaded config file, otherwise falls back to the
// XDG config path. The parent directory is created as a side effect.
func writableConfigPath() (string, error) {
	if used := ConfigFileUsed(); used != "" {
		return used, nil
	}
	dir := filepath.Join(xdg.ConfigDir(), "oci-sync")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create config dir: %w", err)
	}
	return filepath.Join(dir, ConfigFileName+".yaml"), nil
}

func loadOrEmpty(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{}, nil
		}
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config %q: %w", path, err)
	}
	return &cfg, nil
}

func save(path string, cfg *Config) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

// UpsertShortcut writes or replaces a shortcut entry in the user config file
// and refreshes the in-memory snapshot. Returns the resolved config path.
func UpsertShortcut(name, repo string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("shortcut name must not be empty")
	}
	repo = strings.TrimSpace(repo)
	if repo == "" {
		return fmt.Errorf("shortcut repo must not be empty")
	}
	if strings.Contains(repo, "@") {
		return fmt.Errorf("shortcut repo must not be a digest reference (contains '@')")
	}
	lastColon := strings.LastIndex(repo, ":")
	lastSlash := strings.LastIndex(repo, "/")
	if lastColon > lastSlash {
		return fmt.Errorf("shortcut repo must not include a tag (found ':' after last '/')")
	}
	path, err := writableConfigPath()
	if err != nil {
		return err
	}
	cfg, err := loadOrEmpty(path)
	if err != nil {
		return err
	}
	if cfg.Shortcuts == nil {
		cfg.Shortcuts = make(map[string]Shortcut)
	}
	cfg.Shortcuts[name] = Shortcut{Repo: repo}
	if err := save(path, cfg); err != nil {
		return err
	}
	globalConfig = cfg
	return nil
}

// RemoveShortcut deletes a shortcut entry from the user config file.
func RemoveShortcut(name string) error {
	path, err := writableConfigPath()
	if err != nil {
		return err
	}
	cfg, err := loadOrEmpty(path)
	if err != nil {
		return err
	}
	if cfg.Shortcuts == nil {
		return fmt.Errorf("shortcut %q not found", name)
	}
	if _, ok := cfg.Shortcuts[name]; !ok {
		return fmt.Errorf("shortcut %q not found", name)
	}
	delete(cfg.Shortcuts, name)
	if err := save(path, cfg); err != nil {
		return err
	}
	globalConfig = cfg
	return nil
}

// SetTUITheme persists the TUI theme name to the user config file and
// returns the resolved path.
func SetTUITheme(name string) (string, error) {
	path, err := writableConfigPath()
	if err != nil {
		return "", err
	}
	cfg, err := loadOrEmpty(path)
	if err != nil {
		return path, err
	}
	cfg.TUI.Theme = name
	if err := save(path, cfg); err != nil {
		return path, err
	}
	globalConfig = cfg
	return path, nil
}
