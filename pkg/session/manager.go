package session

import (
	"errors"
	"log"
	"time"

	"github.com/google/uuid"
)

// SessionRequestType defines the type of session request
type SessionRequestType int

const (
	SessionCreate SessionRequestType = iota
	SessionDestroy
	SessionQuery
	SessionCounting
	SessionPing
	SessionCountOnline
	SessionLogSessionIn
)

// SessionRequest represents a request to the session manager
type SessionRequest struct {
	Type    SessionRequestType
	Payload interface{}
	RespCh  chan *SessionManagerResponse
}

// SessionBody contains session information
type SessionBody struct {
	RemoteAddr      string
	LastContactTime int64
	SessionNumber   int
}

// SessionManagerResponse represents a response from the session manager
type SessionManagerResponse struct {
	Error error
	Data  interface{}
}

// SessionManager handles session management
type SessionManager struct {
	closeCh      chan struct{}
	closed       bool
	sessionReqCh chan *SessionRequest
	privateStore map[string]*SessionBody
}

// SessionCreatePayload contains data for session creation
type SessionCreatePayload struct {
	RemoteAddr string
}

// SessionLogSessionInPayload contains data for logging a session in
type SessionLogSessionInPayload struct {
	SessionId  string
	RemoteAddr string
}

const onlineTimeout = 10000

func (sm *SessionManager) countOnline() int {
	now := time.Now().UnixMilli()
	count := 0
	for _, sessionBody := range sm.privateStore {
		if now-sessionBody.LastContactTime < onlineTimeout {
			count++
		}
	}
	return count
}

func (sm *SessionManager) createSession(sessionId string, remoteAddr string) {
	sessionBody := new(SessionBody)
	sessionBody.RemoteAddr = remoteAddr
	sessionBody.SessionNumber = len(sm.privateStore)
	sessionBody.LastContactTime = time.Now().UnixMilli()
	sm.privateStore[sessionId] = sessionBody
}

// NewSessionManager creates a new session manager instance
func NewSessionManager() *SessionManager {
	sm := new(SessionManager)
	sm.closeCh = make(chan struct{})
	sm.sessionReqCh = make(chan *SessionRequest)
	sm.closed = false
	sm.privateStore = make(map[string]*SessionBody)
	go func() {
		for {
			select {
			case <-sm.closeCh:
				log.Println("SessionManager closed")
				return
			case sessionReq := <-sm.sessionReqCh:
				switch sessionReq.Type {
				case SessionCreate:
					if payload, ok := sessionReq.Payload.(*SessionCreatePayload); ok {
						sessionId := uuid.New().String()
						sm.createSession(sessionId, payload.RemoteAddr)
						sessionReq.RespCh <- &SessionManagerResponse{
							Error: nil,
							Data:  sessionId,
						}
					} else {
						sessionReq.RespCh <- &SessionManagerResponse{
							Error: errors.New("invalid session create payload"),
							Data:  nil,
						}
					}

				case SessionDestroy:
					if sessionId, ok := sessionReq.Payload.(string); ok {
						if sm.privateStore[sessionId] != nil {
							delete(sm.privateStore, sessionId)
						}
						sessionReq.RespCh <- &SessionManagerResponse{
							Error: nil,
							Data:  nil,
						}
					} else {
						sessionReq.RespCh <- &SessionManagerResponse{
							Error: errors.New("invalid session id"),
							Data:  nil,
						}
					}
				case SessionQuery:
					if sessionId, ok := sessionReq.Payload.(string); ok {
						sessionReq.RespCh <- &SessionManagerResponse{
							Error: nil,
							Data:  sm.privateStore[sessionId],
						}
					} else {
						sessionReq.RespCh <- &SessionManagerResponse{
							Error: errors.New("invalid session id"),
							Data:  nil,
						}
					}
				case SessionCounting:
					sessionReq.RespCh <- &SessionManagerResponse{
						Error: nil,
						Data:  len(sm.privateStore),
					}
				case SessionPing:
					if sessionId, ok := sessionReq.Payload.(string); ok {
						if sessionBody, ok := sm.privateStore[sessionId]; ok {
							sessionBody.LastContactTime = time.Now().UnixMilli()
							sessionReq.RespCh <- &SessionManagerResponse{
								Error: nil,
								Data:  nil,
							}
						} else {
							sessionReq.RespCh <- &SessionManagerResponse{
								Error: errors.New("session not found"),
								Data:  nil,
							}
						}

					} else {
						sessionReq.RespCh <- &SessionManagerResponse{
							Error: errors.New("invalid session id"),
							Data:  nil,
						}
					}
				case SessionCountOnline:
					sessionReq.RespCh <- &SessionManagerResponse{
						Error: nil,
						Data:  sm.countOnline(),
					}
				case SessionLogSessionIn:
					if payload, ok := sessionReq.Payload.(*SessionLogSessionInPayload); ok {
						if sessionBody, ok := sm.privateStore[payload.SessionId]; ok {
							sessionBody.RemoteAddr = payload.RemoteAddr
							sessionBody.LastContactTime = time.Now().UnixMilli()
							sessionReq.RespCh <- &SessionManagerResponse{
								Error: nil,
								Data:  nil,
							}
						} else {
							sm.createSession(payload.SessionId, payload.RemoteAddr)
							sessionReq.RespCh <- &SessionManagerResponse{
								Error: nil,
								Data:  nil,
							}
						}
					} else {
						sessionReq.RespCh <- &SessionManagerResponse{
							Error: errors.New("invalid session log session in payload"),
							Data:  nil,
						}
					}
				}
			}
		}
	}()

	return sm
}

// CreateSession creates a new session
func (sm *SessionManager) CreateSession(payload *SessionCreatePayload) (string, error) {
	req := new(SessionRequest)
	req.Payload = payload
	req.RespCh = make(chan *SessionManagerResponse)
	req.Type = SessionCreate

	go func() {
		sm.sessionReqCh <- req
	}()

	smResp := <-req.RespCh
	if smResp.Error != nil {
		return "", smResp.Error
	}

	return smResp.Data.(string), nil
}

// DestroySession destroys a session
func (sm *SessionManager) DestroySession(sessionId string) error {
	req := new(SessionRequest)
	req.Payload = sessionId
	req.RespCh = make(chan *SessionManagerResponse)
	req.Type = SessionDestroy

	go func() {
		sm.sessionReqCh <- req
	}()

	smResp := <-req.RespCh
	if smResp.Error != nil {
		return smResp.Error
	}

	return nil
}

// QuerySession queries a session
func (sm *SessionManager) QuerySession(sessionId string) (*SessionBody, error) {
	req := new(SessionRequest)
	req.Payload = sessionId
	req.RespCh = make(chan *SessionManagerResponse)
	req.Type = SessionQuery

	go func() {
		sm.sessionReqCh <- req
	}()

	smResp := <-req.RespCh
	if smResp.Error != nil {
		return nil, smResp.Error
	}

	return smResp.Data.(*SessionBody), nil
}

// CountTotalSession counts total sessions
func (sm *SessionManager) CountTotalSession() (int, error) {
	req := new(SessionRequest)
	req.Payload = nil
	req.RespCh = make(chan *SessionManagerResponse)
	req.Type = SessionCounting

	go func() {
		sm.sessionReqCh <- req
	}()

	smResp := <-req.RespCh
	if smResp.Error != nil {
		return 0, smResp.Error
	}

	return smResp.Data.(int), nil
}

// PingSession pings a session
func (sm *SessionManager) PingSession(sessionId string) error {
	req := new(SessionRequest)
	req.Payload = sessionId
	req.RespCh = make(chan *SessionManagerResponse)
	req.Type = SessionPing

	go func() {
		sm.sessionReqCh <- req
	}()

	smResp := <-req.RespCh
	if smResp.Error != nil {
		return smResp.Error
	}

	return nil
}

// CountOnlineSession counts online sessions
func (sm *SessionManager) CountOnlineSession() (int, error) {
	req := new(SessionRequest)
	req.Payload = nil
	req.RespCh = make(chan *SessionManagerResponse)
	req.Type = SessionCountOnline

	go func() {
		sm.sessionReqCh <- req
	}()

	smResp := <-req.RespCh
	if smResp.Error != nil {
		return 0, smResp.Error
	}

	return smResp.Data.(int), nil
}

// LogSessionIn logs a session in
func (sm *SessionManager) LogSessionIn(sessionId string, remoteAddr string) error {
	req := new(SessionRequest)
	req.Payload = &SessionLogSessionInPayload{
		SessionId:  sessionId,
		RemoteAddr: remoteAddr,
	}
	req.RespCh = make(chan *SessionManagerResponse)
	req.Type = SessionLogSessionIn

	go func() {
		sm.sessionReqCh <- req
	}()

	smResp := <-req.RespCh
	if smResp.Error != nil {
		return smResp.Error
	}

	return nil
}

// Close closes the session manager
func (sm *SessionManager) Close() {
	if sm.closed {
		return
	}
	sm.closed = true
	close(sm.closeCh)
}
