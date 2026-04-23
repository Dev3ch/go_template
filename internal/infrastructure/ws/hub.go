package ws

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

const redisBroadcastChannel = "ws:broadcast"

// Hub gestiona el registro de clientes WebSocket y el broadcast de mensajes.
// Usa Redis Pub/Sub para escalar horizontalmente — múltiples instancias del servicio
// comparten el mismo canal y todos reciben todos los mensajes.
//
// Invariante de concurrencia: toda mutación de `clients` se hace bajo `mu`, y el cierre
// de `client.send` vive exclusivamente en el path de `unregister`, nunca en otros sitios.
type Hub struct {
	mu         sync.RWMutex
	clients    map[string]*Client
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	redis      *redis.Client
	logger     *zap.Logger
}

// NewHub crea un Hub listo para ejecutarse.
func NewHub(rdb *redis.Client, logger *zap.Logger) *Hub {
	return &Hub{
		clients:    make(map[string]*Client),
		broadcast:  make(chan []byte, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		redis:      rdb,
		logger:     logger,
	}
}

// Run inicia el loop principal del Hub. Debe ejecutarse en una goroutine.
func (h *Hub) Run(ctx context.Context) {
	pubsub := h.redis.Subscribe(ctx, redisBroadcastChannel)
	defer pubsub.Close()

	go h.listenRedis(ctx, pubsub)

	for {
		select {
		case <-ctx.Done():
			return
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.UserID] = client
			h.mu.Unlock()
			h.logger.Info("client registered", zap.String("userID", client.UserID))
		case client := <-h.unregister:
			h.removeClient(client)
		case message := <-h.broadcast:
			// Publicar a Redis para que todas las instancias distribuyan el mensaje.
			if err := h.redis.Publish(ctx, redisBroadcastChannel, message).Err(); err != nil {
				h.logger.Error("failed to publish to redis", zap.Error(err))
			}
		}
	}
}

// removeClient saca al cliente del mapa y cierra su canal `send` exactamente una vez.
// Este es el único lugar del código que cierra `client.send`.
func (h *Hub) removeClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	// Verificar que sigue siendo el mismo cliente registrado. Evita cerrar un canal dos
	// veces si el mismo UserID se reconectó mientras tanto.
	if current, ok := h.clients[client.UserID]; ok && current == client {
		delete(h.clients, client.UserID)
		close(client.send)
		h.logger.Info("client unregistered", zap.String("userID", client.UserID))
	}
}

// listenRedis recibe mensajes desde Redis y los distribuye a los clientes locales.
func (h *Hub) listenRedis(ctx context.Context, pubsub *redis.PubSub) {
	ch := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			h.distributeLocally([]byte(msg.Payload))
		}
	}
}

// distributeLocally envía el mensaje a todos los clientes conectados en esta instancia.
// Si el buffer de un cliente está lleno, se lo pone en `unregister` en vez de cerrar el
// canal directamente — el cierre vive solo en `removeClient` para evitar doble close.
func (h *Hub) distributeLocally(data []byte) {
	h.mu.RLock()
	slow := make([]*Client, 0)
	for _, client := range h.clients {
		select {
		case client.send <- data:
		default:
			slow = append(slow, client)
		}
	}
	h.mu.RUnlock()

	for _, client := range slow {
		select {
		case h.unregister <- client:
		default:
		}
	}
}

// SendToUser envía un mensaje a un usuario específico si está conectado en esta instancia.
func (h *Hub) SendToUser(userID string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	h.mu.RLock()
	client, ok := h.clients[userID]
	h.mu.RUnlock()
	if !ok {
		return nil
	}
	select {
	case client.send <- data:
	default:
		select {
		case h.unregister <- client:
		default:
		}
	}
	return nil
}
