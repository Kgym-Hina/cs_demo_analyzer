package ui

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	sessionCookieName = "cs_analyzer_session"
	sessionTTL        = 24 * time.Hour
)

type authManager struct {
	enabled  bool
	password string
	sessions *sessionStore
}

type sessionStore struct {
	mu       sync.Mutex
	sessions map[string]time.Time
}

type sessionResponse struct {
	AuthEnabled   bool `json:"auth_enabled"`
	Authenticated bool `json:"authenticated"`
}

type loginRequest struct {
	Password string `json:"password"`
}

func newAuthManager(options Options) *authManager {
	return &authManager{
		enabled:  options.AuthEnabled,
		password: options.Password,
		sessions: &sessionStore{sessions: make(map[string]time.Time)},
	}
}

func (a *authManager) handleSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "只支持 GET 请求")
		return
	}
	writeJSONNoStore(w, http.StatusOK, sessionResponse{
		AuthEnabled:   a.enabled,
		Authenticated: !a.enabled || a.authenticated(r),
	})
}

func (a *authManager) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "只支持 POST 请求")
		return
	}
	if !a.enabled {
		writeJSONNoStore(w, http.StatusOK, sessionResponse{Authenticated: true})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	var request loginRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "请输入访问密码")
		return
	}
	if subtle.ConstantTimeCompare([]byte(a.password), []byte(request.Password)) != 1 {
		writeError(w, http.StatusUnauthorized, "访问密码不正确")
		return
	}

	token, err := a.sessions.create()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "无法创建登录会话")
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(sessionTTL / time.Second),
		HttpOnly: true,
		Secure:   requestIsSecure(r),
		SameSite: http.SameSiteLaxMode,
	})
	writeJSONNoStore(w, http.StatusOK, sessionResponse{AuthEnabled: true, Authenticated: true})
}

func (a *authManager) handleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "只支持 POST 请求")
		return
	}
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		a.sessions.revoke(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   requestIsSecure(r),
		SameSite: http.SameSiteLaxMode,
	})
	writeJSONNoStore(w, http.StatusOK, sessionResponse{AuthEnabled: a.enabled, Authenticated: !a.enabled})
}

func (a *authManager) require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.enabled || a.authenticated(r) {
			next.ServeHTTP(w, r)
			return
		}
		writeError(w, http.StatusUnauthorized, "请先登录")
	})
}

func (a *authManager) authenticated(r *http.Request) bool {
	if !a.enabled {
		return true
	}
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || cookie.Value == "" {
		return false
	}
	return a.sessions.valid(cookie.Value)
}

func (s *sessionStore) create() (string, error) {
	bytes := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, bytes); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(bytes)
	s.mu.Lock()
	s.sessions[token] = time.Now().Add(sessionTTL)
	s.mu.Unlock()
	return token, nil
}

func (s *sessionStore) valid(token string) bool {
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, expiry := range s.sessions {
		if !expiry.After(now) {
			delete(s.sessions, key)
		}
	}
	expiry, ok := s.sessions[token]
	return ok && expiry.After(now)
}

func (s *sessionStore) revoke(token string) {
	s.mu.Lock()
	delete(s.sessions, token)
	s.mu.Unlock()
}

func requestIsSecure(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	forwarded := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-Proto"), ",")[0])
	return strings.EqualFold(forwarded, "https")
}

func writeJSONNoStore(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, status, value)
}
