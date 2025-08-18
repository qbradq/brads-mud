package server

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/sessions"
	"github.com/labstack/echo-contrib/session"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/labstack/gommon/log"
	"github.com/qbradq/brads-mud/data"
	"golang.org/x/net/websocket"
)

// Tagger implementations provide an identifying tag.
type Tagger interface {
	// Tag returns the tag identifying this message.
	Tag() string
}

// MessageHandler is the interface all websocket message handlers implement.
type MessageHandler interface {
	Tagger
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
func registerMessageHandler(mh MessageHandler) {
	tag := mh.Tag()
	if _, found := messageHandlers[tag]; found {
		panic("duplicate message handler tag registration for " + tag)
	}
	messageHandlers[tag] = mh
}

// wsClient encapsulates the data of a websocket client.
type wsClient struct {
	// id is the uuid of the client.
	id string
	// ws is the websocket connection.
	ws *websocket.Conn
	// msg is the outbound write channel.
	msg chan string
	// ses is the secure session cookie that came in on the websocket connection.
	ses *sessions.Session
	// r is the storage record associated with this connection.
	r *StorageRecord
}

// send sends a message object to the client. Errors are logged and ignored.
func (c *wsClient) send(v Tagger) {
	tag := v.Tag()
	d, err := json.Marshal(v)
	if err != nil {
		server.Logger.Error(err)
		return
	}
	select {
	case c.msg <- tag + "|" + string(d):
		// Do nothing
	default:
		server.Logger.Error("send channel overflow for client " + c.id)
	}
}

// close closes the client connection.
func (c *wsClient) close() {
	c.ws.Close()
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
	port := envString("PORT", "8080")
	// Create the server
	server = echo.New()
	server.Use(middleware.Recover())
	server.Use(session.Middleware(
		sessions.NewCookieStore([]byte(envString(
			"COOKIE_SECRET",
			"b05df5be95abd07019e8499899ccd556722cac68e8d3df02d5e9b433af704a37"))),
	))
	if isDebug {
		server.Logger.SetLevel(log.DEBUG)
		server.Logger.SetHeader("{\"time\":\"${time_rfc3339_nano}\",\"level\":\"${level}\",\"prefix\":\"${prefix}\",\"file_line\":\"${long_file}:${line}\"}")
	} else {
		server.Logger.SetLevel(log.WARN)
		server.Logger.SetHeader("{\"time\":\"${time_rfc3339_nano}\",\"level\":\"${level}\",\"prefix\":\"${prefix}\",\"file_line\":\"${long_file}:${line}\"}")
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
			defer inf.Close()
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
		ses, err := session.Get("session", c)
		if err != nil {
			server.Logger.Error(err)
			return err
		}
		subI, ok := ses.Values["sub"]
		if !ok {
			server.Logger.Warn("unauthorized access to /ws")
			return errors.New("unauthorized access to /ws")
		}
		sub := subI.(string)
		websocket.Handler(func(ws *websocket.Conn) {
			wsc := &wsClient{
				id:  sub,
				ws:  ws,
				msg: make(chan string, 128),
				ses: ses,
			}
			wscMutex.Lock()
			if c, duplicate := wsClients[wsc.id]; duplicate {
				wscMutex.Unlock()
				server.Logger.Info("duplicate session detected")
				c.close()
				return
			}
			wsClients[wsc.id] = wsc
			wscMutex.Unlock()
			defer func() {
				wscMutex.Lock()
				delete(wsClients, wsc.id)
				wscMutex.Unlock()
				wsc.close()
			}()
			// Send greeting chat
			wsc.send(&GlobalChatMessage{
				Speaker:   "<SYSTEM>",
				Message:   "Welcome to Brad's MUD!",
				Timestamp: nowString(),
			})
			// Load user data
			wsc.r, err = storageGetLease(sub)
			if err != nil {
				server.Logger.Error(err)
				return
			}
			// Prompt for name if needed
			if wsc.r.Player.Name == "" {
				wsc.send(&RenameCharacterMessage{})
			} else {
				wsc.send(&DisplayUIMessage{})
			}
			// Read loop
			go func() {
				for {
					msg := ""
					if err := websocket.Message.Receive(ws, &msg); err != nil {
						if !errors.Is(err, io.EOF) {
							server.Logger.Error(err)
						}
						break
					}
					server.Logger.Debug(msg)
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
				close(wsc.msg)
			}()
			for msg := range wsc.msg {
				if err := websocket.Message.Send(ws, msg); err != nil {
					server.Logger.Error(err)
					return
				}
			}
			if err := storageReleaseLease(sub, wsc.r); err != nil {
				server.Logger.Error(err)
				return
			}
		}).ServeHTTP(c.Response().Writer, c.Request())
		return nil
	})
	// Google auth flow
	server.GET("/auth/google", func(c echo.Context) error {
		// Pull Google OpenID discovery doc
		dd, err := cachedGetGoogleDiscoveryDocument()
		if err != nil {
			server.Logger.Error(err)
			return err
		}
		googleAuthEndpoint := dd["authorization_endpoint"].(string)
		// Create state and save it to the secure session
		sBuf := make([]byte, 32)
		rand.Reader.Read(sBuf)
		state := base64.StdEncoding.EncodeToString(sBuf)
		ses, err := session.Get("session", c)
		if err != nil {
			server.Logger.Error(err)
			return err
		}
		ses.Options = &sessions.Options{
			Path:     "/",
			MaxAge:   86400 * 7,
			HttpOnly: true,
		}
		clear(ses.Values)
		ses.Values["state"] = state
		if err := ses.Save(c.Request(), c.Response().Writer); err != nil {
			server.Logger.Error(err)
			return err
		}
		// Redirect to Google OpenID authorization page
		params := url.Values{}
		params.Add("client_id", os.Getenv("GOOGLE_KEY"))
		params.Add("response_type", "code")
		params.Add("scope", "openid email")
		params.Add("redirect_uri", "http://localhost:8080/auth/google/callback")
		params.Add("state", state)
		return c.Redirect(http.StatusFound, googleAuthEndpoint+"?"+params.Encode())
	})
	server.GET("/auth/google/callback", func(c echo.Context) error {
		// Pull Google OpenID discovery doc
		dd, err := cachedGetGoogleDiscoveryDocument()
		if err != nil {
			server.Logger.Error(err)
			return err
		}
		googleTokenEndpoint := dd["token_endpoint"].(string)
		// Confirm state from secure session
		ses, err := session.Get("session", c)
		if err != nil {
			server.Logger.Error(err)
			return err
		}
		cs := ses.Values["state"]
		delete(ses.Values, "state")
		as := c.QueryParam("state")
		if cs != as {
			println("cs:", cs, "as:", as)
			err := errors.New("the Anti-Forgery State Token did not match for authentication")
			server.Logger.Error(err)
			return err
		}
		// Exchange code for access token
		params := url.Values{}
		params.Add("code", c.QueryParam("code"))
		params.Add("client_id", os.Getenv("GOOGLE_KEY"))
		params.Add("client_secret", os.Getenv("GOOGLE_SECRET"))
		params.Add("redirect_uri", os.Getenv("GOOGLE_CALLBACK"))
		params.Add("grant_type", "authorization_code")
		resp, err := http.PostForm(googleTokenEndpoint, params)
		if err != nil {
			server.Logger.Error(err)
			return err
		}
		if resp.StatusCode != 200 {
			server.Logger.Error(err)
			return err
		}
		d, err := io.ReadAll(resp.Body)
		if err != nil {
			server.Logger.Error(err)
			return err
		}
		at := map[string]any{}
		if err := json.Unmarshal(d, &at); err != nil {
			server.Logger.Error(err)
			return err
		}
		// Parse and validate JWT token
		jwtString := at["id_token"].(string)
		tok, err := jwt.Parse(jwtString, func(t *jwt.Token) (any, error) {
			if t.Method != jwt.SigningMethodRS256 {
				err := errors.New("invalid signing method of jwt token string")
				server.Logger.Error(err)
				return nil, err
			}
			key, err := cachedGetGoogleOIDKey(t.Header["kid"].(string))
			if err != nil {
				server.Logger.Error(err)
				return nil, err
			}
			return key, nil
		}, jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}))
		if err != nil {
			server.Logger.Error(err)
			return err
		}
		// Store the subscriber ID in the secure session
		claims := tok.Claims.(jwt.MapClaims)
		ses.Values["sub"] = claims["sub"]
		if err := ses.Save(c.Request(), c.Response().Writer); err != nil {
			server.Logger.Error(err)
			return err
		}
		// And redirect to the app
		return c.Redirect(http.StatusFound, "/index.html")
	})
	// Index redirect
	server.GET("/", func(c echo.Context) error {
		return c.Redirect(http.StatusFound, "/index.html")
	})
	server.Logger.Fatal(server.Start(":" + port))
}
