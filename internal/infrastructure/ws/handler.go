package ws

import (
	"net/http"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"

	"github.com/dev3ch/go-ws-template/internal/infrastructure/http/middleware"
)

// upgrader se inicializa vía NewUpgrader antes de servir cualquier request.
// Por defecto rechaza todos los orígenes — es responsabilidad de main.go llamar NewUpgrader.
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(_ *http.Request) bool {
		return false
	},
}

// NewUpgrader configura el upgrader con la lista blanca de orígenes permitidos.
// Si la lista está vacía, solo se permiten requests same-origin.
func NewUpgrader(allowedOrigins []string) {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, o := range allowedOrigins {
		allowed[o] = struct{}{}
	}
	upgrader.CheckOrigin = func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			// Same-origin request: Origin vacío en clientes no-browser. Aceptar.
			return true
		}
		_, ok := allowed[origin]
		return ok
	}
}

// Handler retorna el http.HandlerFunc que upgradea la conexión HTTP a WebSocket.
// Requiere que el middleware Auth haya inyectado el userID en el contexto.
func Handler(hub *Hub, logger *zap.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := middleware.UserIDFromContext(r.Context())
		if userID == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		ServeWS(hub, w, r, userID, logger)
	}
}
