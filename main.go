package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"backend/connmgr"
	"backend/routes"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// wsHandler upgrades the connection and responds to text "ping" with "pong".
func wsHandler(m *connmgr.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("upgrade error: %v", err)
			return
		}
		defer conn.Close()

		// register connection
		m.Add(conn)
		defer m.Remove(conn)

		log.Printf("client connected: %s", r.RemoteAddr)
		// capture client-provided id if present
		piID := r.URL.Query().Get("pi_id")

		for {
			mt, msg, err := conn.ReadMessage()
			if err != nil {
				log.Printf("read error: %v", err)
				break
			}

			text := string(msg)
			if text == "ping" {
				if err := conn.WriteMessage(mt, []byte("pong")); err != nil {
					log.Printf("write error: %v", err)
					break
				}
				log.Printf("ws /ws sent pong to %s", r.RemoteAddr)
				continue
			}

			// Default: echo back
			if err := conn.WriteMessage(mt, []byte("echo: "+text)); err != nil {
				log.Printf("write error: %v", err)
				break
			}
		}
		// client disconnected: remove and broadcast exit
		display := piID
		if display == "" {
			display = conn.RemoteAddr().String()
		}
		m.Remove(conn)
		m.Broadcast([]byte(fmt.Sprintf("exit %s", display)))
		log.Printf("client %s disconnected; broadcasted exit", display)
		conn.Close()
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}
	publicHost := os.Getenv("PUBLIC_HOST")

	// Create connection manager and ServeMux
	mgr := connmgr.New()
	mux := http.NewServeMux()
	routes.RegisterRoutes(mux, wsHandler(mgr))

	// Admin broadcast endpoint: POST or GET /admin/push?msg=...
	mux.HandleFunc("/admin/push", func(w http.ResponseWriter, r *http.Request) {
		var msg string
		if r.Method == http.MethodPost {
			b, _ := io.ReadAll(r.Body)
			msg = string(b)
			if msg == "" {
				// fallback to form value
				msg = r.FormValue("msg")
			}
		} else {
			msg = r.URL.Query().Get("msg")
		}
		if msg == "" {
			http.Error(w, "msg required (body or ?msg=)", http.StatusBadRequest)
			return
		}

		// log request and connection count
		totalConns := mgr.Count()
		log.Printf("admin/push called by %s; msg=%q; connections=%d", r.RemoteAddr, msg, totalConns)

		// broadcast to connected clients, capture results
		sent, failed := mgr.Broadcast([]byte(msg))
		log.Printf("admin/push finished: sent=%d failed=%d", sent, failed)

		w.Write([]byte("ok"))
	})

	// List connected clients: returns JSON array of structured client info
	mux.HandleFunc("/admin/clients", func(w http.ResponseWriter, r *http.Request) {
		list := mgr.ListInfo()
		routes.WriteJSON(w, http.StatusOK, routes.APIResponse{Status: "ok", Message: "clients", Data: list})
	})

	// Send to specific client by remote address. Accepts ?target=<addr>&msg=<msg> or POST JSON {"target":"...","msg":"..."} or raw body as message with ?target=...
	mux.HandleFunc("/admin/send", func(w http.ResponseWriter, r *http.Request) {
		var target, msg string
		if r.Method == http.MethodPost {
			b, _ := io.ReadAll(r.Body)
			if len(b) > 0 && b[0] == '{' {
				// try parse JSON
				var obj map[string]string
				if err := json.Unmarshal(b, &obj); err == nil {
					target = obj["target"]
					msg = obj["msg"]
				}
			}
			if msg == "" {
				msg = string(b)
			}
			if target == "" {
				target = r.FormValue("target")
			}
		} else {
			target = r.URL.Query().Get("target")
			msg = r.URL.Query().Get("msg")
		}

		if target == "" || msg == "" {
			http.Error(w, "target and msg required (query or POST body)", http.StatusBadRequest)
			return
		}

		sent, err := mgr.SendTo(target, []byte(msg))
		if err != nil {
			routes.WriteJSON(w, http.StatusInternalServerError, routes.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		if !sent {
			routes.WriteJSON(w, http.StatusNotFound, routes.APIResponse{Status: "not_found", Message: "target not connected"})
			return
		}
		routes.WriteJSON(w, http.StatusOK, routes.APIResponse{Status: "ok", Message: "sent", Data: map[string]interface{}{"target": target}})
	})

	// Bind to loopback only so the server listens only on localhost
	addr := "127.0.0.1:" + port
	if publicHost != "" {
		log.Printf("listening on %s (public host: %s)", addr, publicHost)
	} else {
		log.Printf("listening on %s", addr)
	}

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
