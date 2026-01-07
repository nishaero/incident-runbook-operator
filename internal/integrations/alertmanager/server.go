package alertmanager

import (
	"net/http"

	"github.com/go-logr/logr"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Server manages the Alertmanager webhook server
type Server struct {
	handler *Handler
	mux     *http.ServeMux
	addr    string
	log     logr.Logger
}

// NewServer creates a new Alertmanager webhook server
func NewServer(c client.Client, log logr.Logger, addr string) *Server {
	if addr == "" {
		addr = ":8082"
	}

	handler := NewHandler(c, log)
	mux := http.NewServeMux()
	mux.HandleFunc("/webhook/alertmanager", handler.HandleWebhook)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	return &Server{
		handler: handler,
		mux:     mux,
		addr:    addr,
		log:     log,
	}
}

// Start starts the webhook server
func (s *Server) Start() error {
	s.log.Info("starting alertmanager webhook server", "addr", s.addr)
	return http.ListenAndServe(s.addr, s.mux)
}

// StartNonBlocking starts the webhook server in a goroutine
func (s *Server) StartNonBlocking() {
	go func() {
		if err := s.Start(); err != nil && err != http.ErrServerClosed {
			s.log.Error(err, "webhook server error")
		}
	}()
}
