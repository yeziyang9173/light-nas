package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"lightnas/WEBUI"
)

type app struct {
	cfgPath     string
	cfg         *config
	initialized bool
	rootAbs     string
	rootMu      sync.RWMutex
	addr        string
	sessions    map[string]time.Time
	sessionMu   sync.Mutex
	sessionTTL  time.Duration
	audit       *auditLog
	easytier    *easyTierManager
}

type fileItem struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	IsDir   bool   `json:"isDir"`
	Size    int64  `json:"size"`
	ModTime string `json:"modTime"`
}

func main() {
	cfgPath := defaultConfigPath()
	cfg, initialized, err := loadConfig(cfgPath)
	if err != nil {
		log.Fatal(err)
	}
	rootAbs := ""
	if initialized {
		rootAbs, err = resolveRoot(cfg.Root)
		if err != nil {
			log.Fatal(err)
		}
	} else if cfg.Root != "" {
		rootAbs, _ = filepath.Abs(cfg.Root)
	}

	a := &app{
		cfgPath:     cfgPath,
		cfg:         cfg,
		initialized: initialized,
		rootAbs:     rootAbs,
		addr:        cfg.Addr,
		sessions:    map[string]time.Time{},
		sessionTTL:  7 * 24 * time.Hour,
		audit:       newAuditLog(strings.TrimSuffix(cfgPath, filepath.Ext(cfgPath)) + "-audit.log"),
		easytier:    newEasyTierManager(),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", a.handleIndex)
	mux.HandleFunc("/api/bootstrap", a.handleBootstrap)
	mux.HandleFunc("/api/setup", a.handleSetup)
	mux.HandleFunc("/api/login", a.handleLogin)
	mux.HandleFunc("/api/logout", a.withAuth(a.handleLogout))
	mux.HandleFunc("/api/me", a.withAuth(a.handleMe))
	mux.HandleFunc("/api/status", a.withAuth(a.handleStatus))
	mux.HandleFunc("/api/storage-node", a.withAuth(a.handleStorageNode))
	mux.HandleFunc("/api/settings", a.withAuth(a.handleSettings))
	mux.HandleFunc("/api/easytier", a.withAuth(a.handleEasyTier))
	mux.HandleFunc("/api/logs", a.withAuth(a.handleLogs))
	mux.HandleFunc("/api/files", a.withAuth(a.handleFiles))
	mux.HandleFunc("/api/upload", a.withAuth(a.handleUpload))
	mux.HandleFunc("/api/download", a.withAuth(a.handleDownload))
	mux.HandleFunc("/api/mkdir", a.withAuth(a.handleMkdir))

	log.Printf("Light NAS running at http://127.0.0.1%s", cfg.Addr)
	log.Printf("Config: %s", cfgPath)
	if initialized {
		log.Printf("Storage root: %s", rootAbs)
		log.Printf("Login user: %s", cfg.AdminUser)
	} else {
		log.Printf("First-run setup required. Open http://127.0.0.1%s", cfg.Addr)
	}
	log.Fatal(http.ListenAndServe(cfg.Addr, logRequest(mux)))
}

func getenv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}

func (a *app) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, webui.IndexHTML)
}

func (a *app) handleBootstrap(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	a.rootMu.RLock()
	initialized := a.initialized
	cfg := *a.cfg
	rootAbs := a.rootAbs
	a.rootMu.RUnlock()
	writeJSON(w, map[string]any{
		"initialized":    initialized,
		"defaultRoot":    cfg.Root,
		"defaultRootAbs": rootAbs,
		"addr":           cfg.Addr,
	})
}

func (a *app) handleSetup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if a.isInitialized() {
		http.Error(w, "already initialized", http.StatusConflict)
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Root     string `json:"root"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Root = strings.TrimSpace(req.Root)
	if err := validateSetup(req.Username, req.Password, req.Root); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	rootAbs, err := resolveRoot(req.Root)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	a.rootMu.Lock()
	cfg := *a.cfg
	cfg.AdminUser = req.Username
	cfg.Root = req.Root
	if cfg.NodeID == "" {
		cfg.NodeID = newNodeID()
	}
	if err := setPassword(&cfg, req.Password); err != nil {
		a.rootMu.Unlock()
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := saveConfig(a.cfgPath, &cfg); err != nil {
		a.rootMu.Unlock()
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.cfg = &cfg
	a.rootAbs = rootAbs
	a.initialized = true
	a.rootMu.Unlock()
	a.audit.write(r, req.Username, "setup", "/", "first-run setup completed")
	writeJSON(w, map[string]any{"ok": true})
}

func (a *app) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.isInitialized() {
		http.Error(w, "setup required", http.StatusPreconditionRequired)
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	a.rootMu.RLock()
	cfg := *a.cfg
	a.rootMu.RUnlock()
	userOK := subtle.ConstantTimeCompare([]byte(req.Username), []byte(cfg.AdminUser)) == 1
	passOK := verifyPassword(&cfg, req.Password)
	if !userOK || !passOK {
		a.audit.write(r, req.Username, "login_failed", "", "")
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	token, err := randomToken()
	if err != nil {
		http.Error(w, "failed to create session", http.StatusInternalServerError)
		return
	}
	a.sessionMu.Lock()
	a.sessions[token] = time.Now().Add(a.sessionTTL)
	a.sessionMu.Unlock()
	http.SetCookie(w, &http.Cookie{
		Name:     "lightnas_session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(a.sessionTTL),
	})
	a.audit.write(r, cfg.AdminUser, "login", "", "")
	writeJSON(w, map[string]any{"ok": true})
}

func (a *app) handleLogout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("lightnas_session")
	if err == nil {
		a.sessionMu.Lock()
		delete(a.sessions, cookie.Value)
		a.sessionMu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: "lightnas_session", Value: "", Path: "/", MaxAge: -1})
	a.audit.write(r, a.currentUser(), "logout", "", "")
	writeJSON(w, map[string]any{"ok": true})
}

func (a *app) handleMe(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"username": a.currentUser()})
}

func (a *app) handleStatus(w http.ResponseWriter, r *http.Request) {
	var total, free uint64
	rootAbs := a.currentRootAbs()
	a.rootMu.RLock()
	cfg := *a.cfg
	a.rootMu.RUnlock()
	total, free = diskUsage(rootAbs)
	writeJSON(w, map[string]any{
		"root":           rootAbs,
		"configPath":     a.cfgPath,
		"os":             runtime.GOOS,
		"arch":           runtime.GOARCH,
		"addresses":      localURLs(a.addr),
		"easytier":       a.easytier.status(cfg.EasyTier),
		"diskTotal":      total,
		"diskFree":       free,
		"diskUsed":       total - free,
		"maxUploadBytes": cfg.MaxUploadBytes,
		"serverTime":     time.Now().Format(time.RFC3339),
		"description":    "MVP: local file gateway with EasyTier provider control",
		"storageNode":    a.storageNodeInfo(),
	})
}

func (a *app) handleSettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.rootMu.RLock()
		cfg := *a.cfg
		rootAbs := a.rootAbs
		a.rootMu.RUnlock()
		writeJSON(w, map[string]any{
			"root":           cfg.Root,
			"rootAbs":        rootAbs,
			"maxUploadBytes": cfg.MaxUploadBytes,
			"easytier": map[string]any{
				"enabled":          cfg.EasyTier.Enabled,
				"binary":           cfg.EasyTier.Binary,
				"cli":              cfg.EasyTier.CLI,
				"networkName":      cfg.EasyTier.NetworkName,
				"networkSecretSet": cfg.EasyTier.NetworkSecret != "",
				"virtualIP":        cfg.EasyTier.VirtualIP,
				"peer":             cfg.EasyTier.Peer,
				"autoStart":        cfg.EasyTier.AutoStart,
			},
		})
	case http.MethodPost:
		var req struct {
			Root            string `json:"root"`
			MaxUploadBytes  int64  `json:"maxUploadBytes"`
			EasyTierEnabled bool   `json:"easytierEnabled"`
			EasyTierBinary  string `json:"easytierBinary"`
			EasyTierCLI     string `json:"easytierCli"`
			EasyTierNetwork string `json:"easytierNetworkName"`
			EasyTierSecret  string `json:"easytierNetworkSecret"`
			EasyTierIP      string `json:"easytierVirtualIP"`
			EasyTierPeer    string `json:"easytierPeer"`
			EasyTierAuto    bool   `json:"easytierAutoStart"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		req.Root = strings.TrimSpace(req.Root)
		if req.Root == "" {
			http.Error(w, "storage root is required", http.StatusBadRequest)
			return
		}
		rootAbs, err := resolveRoot(req.Root)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		a.rootMu.Lock()
		cfg := *a.cfg
		oldRoot := cfg.Root
		cfg.Root = req.Root
		if req.MaxUploadBytes > 0 {
			cfg.MaxUploadBytes = req.MaxUploadBytes
		}
		cfg.EasyTier.Enabled = req.EasyTierEnabled
		if strings.TrimSpace(req.EasyTierBinary) != "" {
			cfg.EasyTier.Binary = strings.TrimSpace(req.EasyTierBinary)
		}
		if strings.TrimSpace(req.EasyTierCLI) != "" {
			cfg.EasyTier.CLI = strings.TrimSpace(req.EasyTierCLI)
		}
		if strings.TrimSpace(req.EasyTierNetwork) != "" {
			cfg.EasyTier.NetworkName = strings.TrimSpace(req.EasyTierNetwork)
		}
		if req.EasyTierSecret != "" {
			cfg.EasyTier.NetworkSecret = req.EasyTierSecret
		}
		cfg.EasyTier.VirtualIP = strings.TrimSpace(req.EasyTierIP)
		cfg.EasyTier.Peer = strings.TrimSpace(req.EasyTierPeer)
		cfg.EasyTier.AutoStart = req.EasyTierAuto
		if err := saveConfig(a.cfgPath, &cfg); err != nil {
			a.rootMu.Unlock()
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		a.cfg = &cfg
		a.rootAbs = rootAbs
		a.rootMu.Unlock()
		if !cfg.EasyTier.Enabled {
			_ = a.easytier.stop()
		} else if cfg.EasyTier.AutoStart {
			if err := a.easytier.start(cfg.EasyTier); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
		a.audit.write(r, a.currentUser(), "settings_update", "/", "root: "+oldRoot+" -> "+req.Root)
		writeJSON(w, map[string]any{"ok": true, "rootAbs": rootAbs})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *app) handleEasyTier(w http.ResponseWriter, r *http.Request) {
	a.rootMu.RLock()
	cfg := *a.cfg
	a.rootMu.RUnlock()
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, map[string]any{
			"status": a.easytier.status(cfg.EasyTier),
		})
	case http.MethodPost:
		action := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("action")))
		var err error
		switch action {
		case "start":
			err = a.easytier.start(cfg.EasyTier)
			if err == nil {
				a.audit.write(r, a.currentUser(), "easytier_start", "", cfg.EasyTier.NetworkName)
			}
		case "stop":
			err = a.easytier.stop()
			if err == nil {
				a.audit.write(r, a.currentUser(), "easytier_stop", "", cfg.EasyTier.NetworkName)
			}
		default:
			http.Error(w, "unsupported action", http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]any{"ok": true, "status": a.easytier.status(cfg.EasyTier)})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *app) handleLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, map[string]any{"items": a.audit.recent(80)})
}

func (a *app) handleFiles(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.listFiles(w, r)
	case http.MethodDelete:
		a.deleteFile(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *app) isInitialized() bool {
	a.rootMu.RLock()
	defer a.rootMu.RUnlock()
	return a.initialized
}

func (a *app) currentUser() string {
	a.rootMu.RLock()
	defer a.rootMu.RUnlock()
	if a.cfg == nil {
		return ""
	}
	return a.cfg.AdminUser
}

func (a *app) currentRootAbs() string {
	a.rootMu.RLock()
	defer a.rootMu.RUnlock()
	return a.rootAbs
}

func (a *app) listFiles(w http.ResponseWriter, r *http.Request) {
	rel := r.URL.Query().Get("path")
	abs, cleanRel, err := a.safePath(rel)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	entries, err := os.ReadDir(abs)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	items := make([]fileItem, 0, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		childRel := pathJoin(cleanRel, entry.Name())
		items = append(items, fileItem{
			Name:    entry.Name(),
			Path:    childRel,
			IsDir:   entry.IsDir(),
			Size:    info.Size(),
			ModTime: info.ModTime().Format(time.RFC3339),
		})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].IsDir != items[j].IsDir {
			return items[i].IsDir
		}
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})
	writeJSON(w, map[string]any{"path": cleanRel, "items": items})
}

func (a *app) deleteFile(w http.ResponseWriter, r *http.Request) {
	rel := r.URL.Query().Get("path")
	abs, cleanRel, err := a.safePath(rel)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if cleanRel == "/" {
		http.Error(w, "refusing to delete storage root", http.StatusBadRequest)
		return
	}
	if err := os.RemoveAll(abs); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.audit.write(r, a.currentUser(), "delete", cleanRel, "")
	writeJSON(w, map[string]any{"ok": true})
}

func (a *app) handleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rel := r.URL.Query().Get("path")
	abs, _, err := a.safePath(rel)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := r.ParseMultipartForm(64 << 20); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	files := r.MultipartForm.File["files"]
	a.rootMu.RLock()
	maxUploadBytes := a.cfg.MaxUploadBytes
	a.rootMu.RUnlock()
	for _, header := range files {
		if maxUploadBytes > 0 && header.Size > maxUploadBytes {
			http.Error(w, "file exceeds max upload size", http.StatusRequestEntityTooLarge)
			return
		}
		src, err := header.Open()
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		defer src.Close()
		name := filepath.Base(header.Filename)
		if name == "." || name == string(filepath.Separator) {
			http.Error(w, "invalid filename", http.StatusBadRequest)
			return
		}
		dstPath, _, err := a.safePath(pathJoin(rel, name))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if !strings.HasPrefix(dstPath, abs) && abs != a.currentRootAbs() {
			http.Error(w, "invalid upload path", http.StatusBadRequest)
			return
		}
		tmp, err := os.CreateTemp(filepath.Dir(dstPath), ".lightnas-upload-*")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		tmpPath := tmp.Name()
		if _, err := io.Copy(tmp, src); err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmpPath)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := tmp.Close(); err != nil {
			_ = os.Remove(tmpPath)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := os.Rename(tmpPath, dstPath); err != nil {
			_ = os.Remove(tmpPath)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		a.audit.write(r, a.currentUser(), "upload", pathJoin(rel, name), fmt.Sprintf("%d bytes", header.Size))
	}
	writeJSON(w, map[string]any{"ok": true, "count": len(files)})
}

func (a *app) handleDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rel := r.URL.Query().Get("path")
	abs, _, err := a.safePath(rel)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	info, err := os.Stat(abs)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if info.IsDir() {
		http.Error(w, "cannot download directory", http.StatusBadRequest)
		return
	}
	if contentType := mime.TypeByExtension(filepath.Ext(info.Name())); contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", info.Name()))
	http.ServeFile(w, r, abs)
}

func (a *app) handleMkdir(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Path string `json:"path"`
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(filepath.Base(req.Name))
	if name == "" || name == "." || name == string(filepath.Separator) {
		http.Error(w, "invalid folder name", http.StatusBadRequest)
		return
	}
	abs, _, err := a.safePath(pathJoin(req.Path, name))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := os.Mkdir(abs, 0755); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.audit.write(r, a.currentUser(), "mkdir", pathJoin(req.Path, name), "")
	writeJSON(w, map[string]any{"ok": true})
}

func (a *app) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("lightnas_session")
		if err != nil || cookie.Value == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		a.sessionMu.Lock()
		expires, ok := a.sessions[cookie.Value]
		if ok && time.Now().After(expires) {
			delete(a.sessions, cookie.Value)
			ok = false
		}
		a.sessionMu.Unlock()
		if !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func (a *app) safePath(rel string) (string, string, error) {
	rootAbs := a.currentRootAbs()
	if rootAbs == "" {
		return "", "", errors.New("storage root is not configured")
	}
	rel = strings.TrimSpace(rel)
	rel = strings.ReplaceAll(rel, "\\", "/")
	if rel == "" {
		rel = "/"
	}
	clean := filepath.Clean("/" + rel)
	if clean == "." {
		clean = "/"
	}
	withoutSlash := strings.TrimPrefix(clean, string(filepath.Separator))
	abs := filepath.Join(rootAbs, withoutSlash)
	abs, err := filepath.Abs(abs)
	if err != nil {
		return "", "", err
	}
	if abs != rootAbs && !strings.HasPrefix(abs, rootAbs+string(filepath.Separator)) {
		return "", "", errors.New("path escapes storage root")
	}
	cleanRel := "/" + filepath.ToSlash(withoutSlash)
	if cleanRel == "/" || cleanRel == "/." {
		cleanRel = "/"
	}
	return abs, cleanRel, nil
}

func randomToken() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	sum := sha256.Sum256(b[:])
	return base64.RawURLEncoding.EncodeToString(sum[:]), nil
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(value)
}

func pathJoin(base, name string) string {
	if base == "" || base == "/" {
		return "/" + name
	}
	return strings.TrimRight(base, "/") + "/" + name
}

func localURLs(addr string) []string {
	port := "8080"
	if strings.Contains(addr, ":") {
		_, p, err := net.SplitHostPort(addr)
		if err == nil && p != "" {
			port = p
		} else {
			parts := strings.Split(addr, ":")
			port = parts[len(parts)-1]
		}
	}
	urls := []string{"http://127.0.0.1:" + port}
	ifaces, _ := net.Interfaces()
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipNet.IP.To4()
			if ip == nil {
				continue
			}
			urls = append(urls, "http://"+ip.String()+":"+port)
		}
	}
	return urls
}
