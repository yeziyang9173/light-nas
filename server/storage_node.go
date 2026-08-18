package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

// storageNodeInfo is the first storage-pool contract. It deliberately describes
// one local storage root; replication and placement belong to a later layer.
type storageNodeInfo struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Role       string `json:"role"`
	Root       string `json:"root"`
	VirtualIP  string `json:"virtualIP,omitempty"`
	TotalBytes uint64 `json:"totalBytes"`
	FreeBytes  uint64 `json:"freeBytes"`
	UsedBytes  uint64 `json:"usedBytes"`
	Online     bool   `json:"online"`
	ReportedAt string `json:"reportedAt"`
}

func (a *app) storageNodeInfo() storageNodeInfo {
	a.rootMu.RLock()
	cfg := *a.cfg
	root := a.rootAbs
	a.rootMu.RUnlock()
	total, free := diskUsage(root)
	name := strings.TrimSpace(cfg.NodeName)
	if name == "" {
		name = "lightnas-node"
	}
	return storageNodeInfo{
		ID:         cfg.NodeID,
		Name:       name,
		Role:       "storage",
		Root:       root,
		VirtualIP:  cfg.EasyTier.VirtualIP,
		TotalBytes: total,
		FreeBytes:  free,
		UsedBytes:  total - free,
		Online:     true,
		ReportedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

func (a *app) handleStorageNode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, a.storageNodeInfo())
}

func newNodeID() string {
	token, err := randomToken()
	if err != nil {
		return fmt.Sprintf("node-%d", time.Now().UnixNano())
	}
	return "node-" + token[:16]
}
