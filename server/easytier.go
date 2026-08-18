package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type easyTierManager struct {
	mu        sync.Mutex
	cmd       *exec.Cmd
	pid       int
	startedAt time.Time
	lastError string
}

func newEasyTierManager() *easyTierManager {
	return &easyTierManager{}
}

func (m *easyTierManager) status(cfg easyTierConfig) map[string]any {
	binary := strings.TrimSpace(cfg.Binary)
	if binary == "" {
		binary = "easytier-core"
	}
	cli := strings.TrimSpace(cfg.CLI)
	if cli == "" {
		cli = "easytier-cli"
	}
	binPath, binInstalled := resolveExecutable(binary)
	cliPath, cliInstalled := resolveExecutable(cli)

	m.mu.Lock()
	running := m.cmd != nil
	pid := m.pid
	startedAt := m.startedAt
	lastError := m.lastError
	m.mu.Unlock()

	message := "EasyTier is disabled."
	if cfg.Enabled {
		switch {
		case !cfgConfigured(cfg):
			message = "Fill in network name and secret before starting EasyTier."
		case running:
			message = "EasyTier is running."
		case binInstalled:
			message = "EasyTier is installed and ready to start."
		default:
			message = "EasyTier binary not found on PATH."
		}
	}

	return map[string]any{
		"enabled":     cfg.Enabled,
		"installed":   binInstalled || cliInstalled,
		"running":     running,
		"pid":         pid,
		"startedAt":   startedAt.Format(time.RFC3339),
		"lastError":   lastError,
		"binary":      binary,
		"binaryPath":  binPath,
		"cli":         cli,
		"cliPath":     cliPath,
		"networkName": cfg.NetworkName,
		"virtualIP":   cfg.VirtualIP,
		"peer":        cfg.Peer,
		"autoStart":   cfg.AutoStart,
		"message":     message,
	}
}

func (m *easyTierManager) start(cfg easyTierConfig) error {
	if !cfg.Enabled {
		return errors.New("EasyTier is disabled")
	}
	if !cfgConfigured(cfg) {
		return errors.New("network name and secret are required")
	}
	binary := strings.TrimSpace(cfg.Binary)
	if binary == "" {
		binary = "easytier-core"
	}
	path, ok := resolveExecutable(binary)
	if !ok {
		err := fmt.Errorf("EasyTier binary %q not found", binary)
		m.setLastError(err)
		return err
	}
	args := []string{"-d", "--network-name", strings.TrimSpace(cfg.NetworkName), "--network-secret", strings.TrimSpace(cfg.NetworkSecret)}
	if strings.TrimSpace(cfg.VirtualIP) != "" {
		args = append(args, "-i", strings.TrimSpace(cfg.VirtualIP))
	}
	if strings.TrimSpace(cfg.Peer) != "" {
		args = append(args, "-p", strings.TrimSpace(cfg.Peer))
	}

	m.mu.Lock()
	if m.cmd != nil {
		m.mu.Unlock()
		return nil
	}
	cmd := exec.Command(path, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		m.lastError = err.Error()
		m.mu.Unlock()
		return err
	}
	m.cmd = cmd
	m.pid = cmd.Process.Pid
	m.startedAt = time.Now()
	m.lastError = ""
	m.mu.Unlock()

	go m.wait(cmd)
	return nil
}

func (m *easyTierManager) stop() error {
	m.mu.Lock()
	cmd := m.cmd
	if cmd == nil {
		m.mu.Unlock()
		return nil
	}
	m.mu.Unlock()
	if cmd.Process == nil {
		return nil
	}
	return cmd.Process.Kill()
}

func (m *easyTierManager) wait(cmd *exec.Cmd) {
	err := cmd.Wait()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cmd != cmd {
		return
	}
	if err != nil {
		m.lastError = err.Error()
	} else {
		m.lastError = ""
	}
	m.cmd = nil
	m.pid = 0
	m.startedAt = time.Time{}
}

func (m *easyTierManager) setLastError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err == nil {
		m.lastError = ""
		return
	}
	m.lastError = err.Error()
}

func cfgConfigured(cfg easyTierConfig) bool {
	return strings.TrimSpace(cfg.NetworkName) != "" && strings.TrimSpace(cfg.NetworkSecret) != ""
}

func resolveExecutable(name string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", false
	}
	if filepath.IsAbs(name) {
		if _, err := os.Stat(name); err == nil {
			return name, true
		}
		return "", false
	}
	path, err := exec.LookPath(name)
	if err != nil {
		return "", false
	}
	return path, true
}
