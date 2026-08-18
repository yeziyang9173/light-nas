package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	configVersion        = 3
	defaultMaxUploadSize = 10 << 30
	passwordIterations   = 120000
)

type easyTierConfig struct {
	Enabled       bool   `json:"enabled"`
	Binary        string `json:"binary"`
	CLI           string `json:"cli"`
	NetworkName   string `json:"networkName"`
	NetworkSecret string `json:"networkSecret"`
	VirtualIP     string `json:"virtualIP"`
	Peer          string `json:"peer"`
	AutoStart     bool   `json:"autoStart"`
}

type config struct {
	Version        int            `json:"version"`
	Addr           string         `json:"addr"`
	Root           string         `json:"root"`
	AdminUser      string         `json:"adminUser"`
	PasswordSalt   string         `json:"passwordSalt"`
	PasswordHash   string         `json:"passwordHash"`
	MaxUploadBytes int64          `json:"maxUploadBytes"`
	NodeID         string         `json:"nodeId"`
	NodeName       string         `json:"nodeName"`
	EasyTier       easyTierConfig `json:"easyTier"`
	CreatedAt      string         `json:"createdAt"`
	UpdatedAt      string         `json:"updatedAt"`
}

func defaultConfigPath() string {
	if value := strings.TrimSpace(os.Getenv("LIGHTNAS_CONFIG")); value != "" {
		return value
	}
	return "lightnas-config.json"
}

func loadConfig(path string) (*config, bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		cfg := &config{
			Version:        configVersion,
			Addr:           getenv("LIGHTNAS_ADDR", ":8080"),
			Root:           getenv("LIGHTNAS_ROOT", "storage"),
			MaxUploadBytes: defaultMaxUploadSize,
			EasyTier: easyTierConfig{
				Binary: "easytier-core",
				CLI:    "easytier-cli",
			},
		}
		applyConfigDefaults(cfg)
		return cfg, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var cfg config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, false, err
	}
	if cfg.Addr == "" {
		cfg.Addr = ":8080"
	}
	if cfg.Root == "" {
		cfg.Root = "storage"
	}
	if cfg.MaxUploadBytes <= 0 {
		cfg.MaxUploadBytes = defaultMaxUploadSize
	}
	applyConfigDefaults(&cfg)
	return &cfg, true, nil
}

func applyConfigDefaults(cfg *config) {
	if cfg == nil {
		return
	}
	if cfg.EasyTier.Binary == "" {
		cfg.EasyTier.Binary = "easytier-core"
	}
	if cfg.EasyTier.CLI == "" {
		cfg.EasyTier.CLI = "easytier-cli"
	}
	if cfg.NodeName == "" {
		cfg.NodeName = "lightnas-node"
	}
	if cfg.NodeID == "" {
		cfg.NodeID = newNodeID()
	}
}

func saveConfig(path string, cfg *config) error {
	if cfg.Version == 0 {
		cfg.Version = configVersion
	}
	now := time.Now().Format(time.RFC3339)
	if cfg.CreatedAt == "" {
		cfg.CreatedAt = now
	}
	cfg.UpdatedAt = now
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil && filepath.Dir(path) != "." {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func validateSetup(username, password, root string) error {
	username = strings.TrimSpace(username)
	root = strings.TrimSpace(root)
	if len(username) < 3 {
		return errors.New("username must be at least 3 characters")
	}
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	if root == "" {
		return errors.New("storage root is required")
	}
	return nil
}

func setPassword(cfg *config, password string) error {
	var salt [16]byte
	if _, err := rand.Read(salt[:]); err != nil {
		return err
	}
	hash := passwordHash(password, salt[:])
	cfg.PasswordSalt = base64.RawURLEncoding.EncodeToString(salt[:])
	cfg.PasswordHash = hex.EncodeToString(hash)
	return nil
}

func verifyPassword(cfg *config, password string) bool {
	salt, err := base64.RawURLEncoding.DecodeString(cfg.PasswordSalt)
	if err != nil {
		return false
	}
	want, err := hex.DecodeString(cfg.PasswordHash)
	if err != nil {
		return false
	}
	got := passwordHash(password, salt)
	return subtle.ConstantTimeCompare(got, want) == 1
}

func passwordHash(password string, salt []byte) []byte {
	sum := sha256.Sum256(append(append([]byte{}, salt...), []byte(password)...))
	out := sum[:]
	for i := 0; i < passwordIterations; i++ {
		next := sha256.Sum256(append(out, salt...))
		out = next[:]
	}
	result := make([]byte, len(out))
	copy(result, out)
	return result
}

func resolveRoot(root string) (string, error) {
	if strings.TrimSpace(root) == "" {
		return "", fmt.Errorf("storage root is required")
	}
	if err := os.MkdirAll(root, 0755); err != nil {
		return "", err
	}
	return filepath.Abs(root)
}
