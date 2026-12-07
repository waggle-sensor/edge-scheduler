package cloudscheduler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// stubAuthenticator returns users from a fixed token -> user map.
type stubAuthenticator struct {
	users map[string]*User
}

func (a *stubAuthenticator) Authenticate(token string) (*User, error) {
	if u, ok := a.users[token]; ok {
		return u, nil
	}
	return nil, fmt.Errorf("invalid token")
}

func (a *stubAuthenticator) UpdatePermissionTableForUser(*User) error { return nil }

func TestRequireApprovedUser(t *testing.T) {
	api := &APIServer{
		authenticator: &stubAuthenticator{users: map[string]*User{
			"approved":   {Auth: &UserAuth{UserName: "alice", IsApproved: true}},
			"unapproved": {Auth: &UserAuth{UserName: "bob", IsApproved: false}},
		}},
	}

	handler := api.requireApprovedUser(func(w http.ResponseWriter, r *http.Request, user *User) {
		w.WriteHeader(http.StatusOK)
	})

	tests := []struct {
		name   string
		auth   string
		status int
	}{
		{"no auth header", "", http.StatusUnauthorized},
		{"wrong prefix", "Bearer approved", http.StatusBadRequest},
		{"bad token", "Sage nope", http.StatusBadRequest},
		{"unapproved user", "Sage unapproved", http.StatusForbidden},
		{"approved user", "Sage approved", http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.auth != "" {
				req.Header.Set("Authorization", tc.auth)
			}
			rec := httptest.NewRecorder()
			handler(rec, req)
			if rec.Code != tc.status {
				t.Errorf("got status %d, want %d (body: %s)", rec.Code, tc.status, rec.Body.String())
			}
		})
	}
}
