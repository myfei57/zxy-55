package console

import (
	"context"
	"net/http"
	"time"

	"stagectl/internal/audit"
	"stagectl/internal/cue"
	"stagectl/internal/hoist"
	"stagectl/internal/lift"
	"stagectl/internal/light"
	"stagectl/internal/ns"
	"stagectl/internal/quota"
	"stagectl/internal/safety"
	"stagectl/internal/stage"
	"stagectl/internal/store"
	"stagectl/internal/track"
)

type Dependencies struct {
	Store    *store.Store
	Entities *ns.Registry
	Zones    *ns.ZoneList
	Hoists   *hoist.Service
	Lifts    *lift.Service
	Lights   *light.Service
	Cues     *cue.Service
	Safety   *safety.System
	Track    *track.Service
	Quota    *quota.Service
	Audit    *audit.Writer
	Stage    *stage.Stage
	Scenery  *stage.ScenerySet
	Locator  *stage.Locator
	Limits   quota.Limits
}

type Server struct {
	deps    Dependencies
	handler http.Handler
	http    *http.Server
}

func NewServer(deps Dependencies) *Server {
	handler := buildRouter(deps)
	return &Server{deps: deps, handler: handler}
}

func (s *Server) Handler() http.Handler {
	return s.handler
}

func (s *Server) Listen(addr string) error {
	s.http = &http.Server{
		Addr:              addr,
		Handler:           s.handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	return s.http.ListenAndServe()
}

func (s *Server) Shutdown() error {
	if s.http == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return s.http.Shutdown(ctx)
}
