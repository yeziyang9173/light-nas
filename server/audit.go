package main

import (
	"bufio"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type auditEvent struct {
	Time   string `json:"time"`
	Action string `json:"action"`
	User   string `json:"user,omitempty"`
	IP     string `json:"ip,omitempty"`
	Path   string `json:"path,omitempty"`
	Detail string `json:"detail,omitempty"`
}

type auditLog struct {
	path string
	mu   sync.Mutex
}

func newAuditLog(path string) *auditLog {
	return &auditLog{path: path}
}

func (l *auditLog) write(r *http.Request, user, action, path, detail string) {
	if l == nil || l.path == "" {
		return
	}
	event := auditEvent{
		Time:   time.Now().Format(time.RFC3339),
		Action: action,
		User:   user,
		IP:     clientIP(r),
		Path:   path,
		Detail: detail,
	}
	data, err := json.Marshal(event)
	if err != nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	file, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return
	}
	defer file.Close()
	_, _ = file.Write(append(data, '\n'))
}

func (l *auditLog) recent(limit int) []auditEvent {
	if l == nil || limit <= 0 {
		return nil
	}
	file, err := os.Open(l.path)
	if err != nil {
		return nil
	}
	defer file.Close()
	events := make([]auditEvent, 0, limit)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var event auditEvent
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			continue
		}
		events = append(events, event)
		if len(events) > limit {
			copy(events, events[1:])
			events = events[:limit]
		}
	}
	for i, j := 0, len(events)-1; i < j; i, j = i+1, j-1 {
		events[i], events[j] = events[j], events[i]
	}
	return events
}

func clientIP(r *http.Request) string {
	if r == nil {
		return ""
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}
