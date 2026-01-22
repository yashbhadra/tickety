package app

import (
	"context"
	"net/http"

	"github.com/yashbhadra/tickety/internal/api"
)

type Server struct { // why is Router public and eventService private?
	httpServer *http.Server
}

func NewServer() (*Server, error) {
	sqlStore, err := sqlstore.NewDefaultStore(false, false)
	if err != nil {
		return nil, err
	}
	userService := services.NewUserService(sqlStore)
	hs := api.NewHTTPServer(userService)

	s := &Server{
		httpServer: hs,
	}
}

func (s *Server) Start() error {
	return s.httpServer.Run()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

/*2. Why Router *mux.Router is public ✅
Reason 1: Router is extension infrastructure

The HTTP router is intentionally extensible.

In Mattermost:

APIs are spread across many packages (api4, api4/cloud, api4/websocket, plugins, etc.)

These packages register routes onto the server’s router

Example pattern:

func Init(server *Server) {
    server.Router.HandleFunc("/api/v4/teams", handler)
}


If Router were private:

Route registration would have to go through wrappers

Every new API module would need boilerplate glue

So Mattermost exposes:

Router *mux.Router


because it’s:

A composition point

A shared integration surface

A framework-level concern, not business logic

Think of Router as “plug board for APIs”, not core behavior.

Reason 2: Router is configuration, not domain logic

Allowing mutation of the router:

Does not violate business rules

Does not corrupt server state

Is expected during startup

The router is built once, during boot:

Server starts
→ middlewares attached
→ routes registered
→ server starts listening


After startup, it’s effectively immutable in practice.

3. Why eventService *events.EventService is private ❌
Reason 1: EventService enforces invariants

EventService is core application behavior:

WebSocket events

Broadcast rules

Permissions filtering

Cluster fan-out

Rate limiting

Delivery guarantees

If it were public:

server.eventService.Publish(...)


Other packages could:

Emit invalid events

Bypass permission checks

Break ordering guarantees

Create tight coupling

Mattermost does not want arbitrary packages emitting events.

Instead they enforce:

server.Publish(event)


(or via App / Platform services)

This is information hiding to protect invariants.*/
