package api

import (
	"net/http"

	"github.com/yashbhadra/tickety/internal/api"
	"github.com/yashbhadra/tickety/internal/services/events"
)

type HTTPServer struct {
	httpSrv      *http.Server
	eventService *events.Service
}

func NewHTTPServer(addr string, eventService *events.Service) *HTTPServer {
	router := api.NewRouter()

	hs := &HTTPServer{
		httpSrv: &http.Server{
			Addr:         addr,
			Handler:      router,
			eventService: eventService,
		},
	}

	return hs
}
