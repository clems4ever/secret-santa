// Package auth handles OAuth sign-in and signed session cookies.
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"secretsanta/internal/santa"
)

// SessionCookie is the name of the session cookie.
const SessionCookie = "ss_session"

// Sessions issues and verifies HMAC-signed session cookies.
type Sessions struct {
	key    []byte
	ttl    time.Duration
	now    func() time.Time
	secure bool
}

// NewSessions creates a session manager. secure marks cookies HTTPS-only.
func NewSessions(key []byte, ttl time.Duration, now func() time.Time, secure bool) *Sessions {
	return &Sessions{key: key, ttl: ttl, now: now, secure: secure}
}

type payload struct {
	User santa.User `json:"u"`
	Exp  int64      `json:"e"`
}

func (s *Sessions) sign(data string) string {
	m := hmac.New(sha256.New, s.key)
	m.Write([]byte(data))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// Encode returns a signed token for the user.
func (s *Sessions) Encode(u santa.User) string {
	raw, _ := json.Marshal(payload{User: u, Exp: s.now().Add(s.ttl).Unix()})
	body := base64.RawURLEncoding.EncodeToString(raw)
	return body + "." + s.sign(body)
}

// Decode validates a token and returns its user.
func (s *Sessions) Decode(token string) (santa.User, bool) {
	body, sig, ok := strings.Cut(token, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(s.sign(body))) {
		return santa.User{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil {
		return santa.User{}, false
	}
	var p payload
	if err := json.Unmarshal(raw, &p); err != nil || p.User.ID == "" || s.now().Unix() >= p.Exp {
		return santa.User{}, false
	}
	return p.User, true
}

// Issue sets the session cookie.
func (s *Sessions) Issue(w http.ResponseWriter, u santa.User) {
	http.SetCookie(w, s.cookie(SessionCookie, s.Encode(u), int(s.ttl.Seconds())))
}

// Clear removes the session cookie.
func (s *Sessions) Clear(w http.ResponseWriter) {
	http.SetCookie(w, s.cookie(SessionCookie, "", -1))
}

// User returns the signed-in user, if any.
func (s *Sessions) User(r *http.Request) (santa.User, bool) {
	c, err := r.Cookie(SessionCookie)
	if err != nil {
		return santa.User{}, false
	}
	return s.Decode(c.Value)
}

func (s *Sessions) cookie(name, value string, maxAge int) *http.Cookie {
	// HttpOnly and SameSite are always set; Secure follows PUBLIC_URL because
	// local development runs over plain HTTP.
	return &http.Cookie{ //nolint:gosec // G124: Secure is configurable on purpose, see above
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   s.secure,
		SameSite: http.SameSiteLaxMode,
	}
}

// RandomToken returns a URL-safe random string with n bytes of entropy.
func RandomToken(n int) string {
	b := make([]byte, n)
	rand.Read(b) // never returns an error on supported platforms
	return base64.RawURLEncoding.EncodeToString(b)
}
