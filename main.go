package main

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"example.com/goecho/pkg/session"
	"github.com/gorilla/websocket"
)

// Cookie helper functions
func getCookieValue(r *http.Request, name string) (string, bool) {
	cookie, err := r.Cookie(name)
	if err != nil {
		return "", false
	}
	return cookie.Value, true
}

type EchoMessageExtension = map[string]string

type EchoMessageBody struct {
	SendAt     *int64               `json:"sendAt,omitempty"`
	ReceivedAt *int64               `json:"receivedAt,omitempty"`
	Seq        int32                `json:"seq"`
	Extension  EchoMessageExtension `json:"extension,omitempty"`
}

type EchoMessageType int

const (
	EchoMessageTypePing EchoMessageType = iota // 0
	EchoMessageTypePong                        // 1
)

type EchoMessage struct {
	Type EchoMessageType `json:"type"`
	Data EchoMessageBody `json:"data"`
}

func main() {
	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool {
		return true
	}}

	// Initialize session manager
	sessionManager := session.NewSessionManager()
	defer sessionManager.Close()

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		var ok bool
		var err error
		var sessionId string
		var extraHeaders http.Header = nil

		remoteAddr := r.RemoteAddr
		if sessionId, ok = getCookieValue(r, "sessionId"); ok {
			sessionManager.LogSessionIn(sessionId, remoteAddr)
			log.Printf("Logged in session: %s for %s", sessionId, remoteAddr)
		} else {
			sessionCreatePayload := new(session.SessionCreatePayload)
			sessionCreatePayload.RemoteAddr = remoteAddr
			sessionId, err = sessionManager.CreateSession(sessionCreatePayload)
			if err != nil {
				panic(err)
			}

			log.Printf("Created session: %s for %s", sessionId, remoteAddr)

			extraHeaders = http.Header{}
			extraHeaders.Add("Set-Cookie", "sessionId="+sessionId)
		}

		conn, err := upgrader.Upgrade(w, r, extraHeaders)

		if err != nil {
			log.Println(err)
			return
		}
		defer conn.Close()
		for {
			echoMsg := new(EchoMessage)
			if err := conn.ReadJSON(echoMsg); err != nil {
				log.Println(err)
				return
			}
			err := sessionManager.PingSession(sessionId)
			if err != nil {
				panic(err)
			}
			echoMsg.Type = EchoMessageTypePong
			echoMsg.Data.ReceivedAt = new(int64)
			*echoMsg.Data.ReceivedAt = time.Now().UnixMilli()
			extraEchoData := make(map[string]string)
			var onlineCount int = 0
			onlineCount, err = sessionManager.CountOnlineSession()
			if err != nil {
				panic(err)
			}
			extraEchoData["onlineCount"] = strconv.Itoa(onlineCount)
			sessionBody, err := sessionManager.QuerySession(sessionId)
			if err != nil {
				panic(err)
			}
			extraEchoData["sessionNumber"] = strconv.Itoa(sessionBody.SessionNumber)
			echoMsg.Data.Extension = extraEchoData
			if err := conn.WriteJSON(echoMsg); err != nil {
				log.Println(err)
				return
			}

		}
	})

	http.ListenAndServe(":8082", nil)
}
