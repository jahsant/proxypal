package tunnel

import (
	"sync"
	"time"

	"github.com/hashicorp/yamux"
	"github.com/labstack/echo/v4"

	"proxypal/modules/admin"
	"proxypal/modules/conf"
)

type Tunnel struct {
	ID          string
	CustomerID  string
	Subdomain   string
	Session     *yamux.Session
	ConnectedAt time.Time
	RemoteAddr  string
}

func (t *Tunnel) Close() error {
	if t.Session == nil {
		return nil
	}
	return t.Session.Close()
}

func (t *Tunnel) IsAlive() bool {
	return t.Session != nil && !t.Session.IsClosed()
}

type Status struct {
	Online      bool   `json:"online"`
	TunnelID    string `json:"tunnel_id,omitempty"`
	ConnectedAt int64  `json:"connected_at,omitempty"`
	LastSeenAt  int64  `json:"last_seen_at,omitempty"`
}

type Service struct {
	admin *admin.Service

	mu          sync.RWMutex
	bySubdomain map[string]*Tunnel
	byID        map[string]*Tunnel
	lastSeen    map[string]int64
}

func NewService(agentEcho *echo.Echo, adminSvc *admin.Service) *Service {
	s := &Service{
		admin:       adminSvc,
		bySubdomain: make(map[string]*Tunnel),
		byID:        make(map[string]*Tunnel),
		lastSeen:    make(map[string]int64),
	}
	s.registerRoutes(agentEcho, conf.APIPrefix())
	return s
}

func (s *Service) Register(t *Tunnel) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if existing, ok := s.bySubdomain[t.Subdomain]; ok && existing.IsAlive() {
		return ErrSubdomainBusy
	}
	if existing, ok := s.bySubdomain[t.Subdomain]; ok {
		delete(s.byID, existing.ID)
	}
	s.bySubdomain[t.Subdomain] = t
	s.byID[t.ID] = t
	return nil
}

func (s *Service) Deregister(t *Tunnel) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cur, ok := s.bySubdomain[t.Subdomain]; ok && cur.ID == t.ID {
		delete(s.bySubdomain, t.Subdomain)
		s.lastSeen[t.Subdomain] = time.Now().Unix()
	}
	delete(s.byID, t.ID)
}

func (s *Service) GetBySubdomain(subdomain string) (*Tunnel, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.bySubdomain[subdomain]
	if !ok || !t.IsAlive() {
		return nil, false
	}
	return t, true
}

func (s *Service) GetByID(id string) (*Tunnel, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.byID[id]
	if !ok || !t.IsAlive() {
		return nil, false
	}
	return t, true
}

func (s *Service) Status(subdomain string) Status {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if t, ok := s.bySubdomain[subdomain]; ok && t.IsAlive() {
		return Status{
			Online:      true,
			TunnelID:    t.ID,
			ConnectedAt: t.ConnectedAt.Unix(),
		}
	}
	return Status{
		Online:     false,
		LastSeenAt: s.lastSeen[subdomain],
	}
}

func (s *Service) StatusMap() map[string]Status {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]Status, len(s.bySubdomain)+len(s.lastSeen))
	for sub, t := range s.bySubdomain {
		if !t.IsAlive() {
			continue
		}
		out[sub] = Status{
			Online:      true,
			TunnelID:    t.ID,
			ConnectedAt: t.ConnectedAt.Unix(),
		}
	}
	for sub, ts := range s.lastSeen {
		if _, already := out[sub]; already {
			continue
		}
		out[sub] = Status{Online: false, LastSeenAt: ts}
	}
	return out
}