package server

import (
	"encoding/json"
	"errors"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/labstack/gommon/log"
	"github.com/qbradq/brads-mud/data"
	"golang.org/x/net/websocket"
)

// MessageHandler is the interface all websocket message handlers implement.
type MessageHandler interface {
	// NewMessageObject returns a new message object for json unmarshaling.
	NewMessageObject() any
	// HandleMessage handles the message object and returns any errors.
	HandleMessage(c *wsClient, v any) error
}

// messageHandlers is the global registry of message handlers and is read-only
// after initialization.
var messageHandlers = map[string]MessageHandler{}

// registerMessageHandler registers the given message handler object with the
// message prefix. This function will panic if more than one handler is
// registered for the same prefix.
func registerMessageHandler(pre string, mh MessageHandler) {
	if _, found := messageHandlers[pre]; found {
		panic("duplicate message handler prefix registration for " + pre)
	}
	messageHandlers[pre] = mh
}

// wsClient encapsulates the data of a websocket client.
type wsClient struct {
	// id is the uuid of the client.
	id string
	// ws is the websocket connection.
	ws *websocket.Conn
	// msg is the outbound write channel.
	msg chan string
}

// send sends a message object to the client. Errors are logged and ignored.
func (c *wsClient) send(pre string, v any) {
	d, err := json.Marshal(v)
	if err != nil {
		server.Logger.Error(err)
		return
	}
	select {
	case c.msg <- pre + "|" + string(d):
		// Do nothing
	default:
		server.Logger.Error("send channel overflow for client " + c.id)
	}
}

// wsClients is the global collection of active websockets clients.
var wsClients = map[string]*wsClient{}

// wscMutex is the mutex for wsClients.
var wscMutex sync.RWMutex

// broadcast broadcasts the message to all connected websocket clients. Errors
// are logged and ignored.
func broadcast(pre string, v any) {
	d, err := json.Marshal(v)
	if err != nil {
		server.Logger.Error(err)
		return
	}
	m := pre + "|" + string(d)
	wscMutex.RLock()
	defer wscMutex.RUnlock()
	for _, c := range wsClients {
		select {
		case c.msg <- m:
			// Do nothing
		default:
			server.Logger.Error("send channel overflow for client " + c.id)
		}
	}
}

// server is the global echo server.
var server *echo.Echo

// serve serves the website and logs any error.
func serve() {
	var err error
	port := os.Getenv("PORT")
	// Create the server
	server = echo.New()
	server.Use(middleware.Logger())
	server.Use(middleware.Recover())
	if isDebug {
		server.Logger.SetLevel(log.DEBUG)
	}
	// Select static filesystem
	var f fs.FS
	f = data.FS
	if isDebug {
		f = os.DirFS("data")
	}
	f, err = fs.Sub(f, "www")
	if err != nil {
		server.Logger.Fatal(err)
	}
	// Insert static file handler
	if isDebug {
		server.GET("/**", func(c echo.Context) error {
			c.Response().Header().Add("Cache-Control", "no-cache")
			p := c.Request().URL.Path
			if len(p) > 0 {
				p = p[1:]
			}
			inf, err := f.Open(p)
			if err != nil {
				if errors.Is(err, os.ErrNotExist) {
					return c.NoContent(http.StatusNotFound)
				}
				return err
			}
			return c.Stream(
				http.StatusOK,
				mime.TypeByExtension(filepath.Ext(p)),
				inf,
			)
		})
	} else {
		server.StaticFS("/**", f)
	}
	// Websocket handler
	server.GET("/ws", func(c echo.Context) error {
		websocket.Handler(func(ws *websocket.Conn) {
			wsc := &wsClient{
				id:  uuid.NewString(),
				ws:  ws,
				msg: make(chan string, 128),
			}
			wscMutex.Lock()
			wsClients[wsc.id] = wsc
			wscMutex.Unlock()
			defer func() {
				wscMutex.Lock()
				delete(wsClients, wsc.id)
				wscMutex.Unlock()
				wsc.ws.Close()
			}()
			// Read loop
			go func() {
				for {
					msg := ""
					if err := websocket.Message.Receive(ws, &msg); err != nil {
						server.Logger.Error(err)
						break
					}
					parts := strings.SplitN(msg, "|", 2)
					if len(parts) != 2 {
						server.Logger.Error("malformed message")
						break
					}
					mh, ok := messageHandlers[parts[0]]
					if !ok {
						server.Logger.Error("unhandled message type " + parts[0])
						break
					}
					v := mh.NewMessageObject()
					if err := json.Unmarshal([]byte(parts[1]), v); err != nil {
						server.Logger.Error(err)
						break
					}
					if err := mh.HandleMessage(wsc, v); err != nil {
						server.Logger.Error(err)
						break
					}
				}
			}()
			for msg := range wsc.msg {
				if err := websocket.Message.Send(ws, msg); err != nil {
					server.Logger.Error(err)
					return
				}
			}
		}).ServeHTTP(c.Response().Writer, c.Request())
		return nil
	})
	// Index redirect
	server.GET("/", func(c echo.Context) error {
		return c.Redirect(http.StatusFound, "/index.html")
	})
	server.Logger.Fatal(server.Start(":" + port))
}
