package auth

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

// TestLocalModeAllowsRequest memastikan mode development tidak mewajibkan token.
func TestLocalModeAllowsRequest(t *testing.T) {
    middleware := &Middleware{
        enabled: false,
        allowedOrigins: map[string]struct{}{
            "http://localhost:5173": {},
        },
    }

    called := false

    next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        called = true
        w.WriteHeader(http.StatusOK)
    })

    request := httptest.NewRequest(
        http.MethodGet,
        "/api/v1/sessions",
        nil,
    )
    response := httptest.NewRecorder()

    middleware.Wrap(next).ServeHTTP(response, request)

    if !called {
        t.Error("expected next handler to be called")
    }

    if response.Code != http.StatusOK {
        t.Errorf("expected status 200, got %d", response.Code)
    }
}

// TestProtectedRouteRequiresBearerToken memastikan endpoint privat menolak request tanpa token.
func TestProtectedRouteRequiresBearerToken(t *testing.T) {
    middleware := &Middleware{
        enabled: true,
        allowedOrigins: map[string]struct{}{},
    }

    request := httptest.NewRequest(
        http.MethodGet,
        "/api/v1/sessions/session-1",
        nil,
    )
    response := httptest.NewRecorder()

    middleware.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        t.Error("protected handler must not be called")
    })).ServeHTTP(response, request)

    if response.Code != http.StatusUnauthorized {
        t.Errorf("expected status 401, got %d", response.Code)
    }
}

// TestLearningContentIsPublic memastikan endpoint konten belajar dapat diakses tanpa token.
func TestLearningContentIsPublic(t *testing.T) {
    middleware := &Middleware{
        enabled: true,
        allowedOrigins: map[string]struct{}{},
    }

    called := false

    next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        called = true
        w.WriteHeader(http.StatusOK)
    })

    request := httptest.NewRequest(
        http.MethodGet,
        "/api/v1/exercises",
        nil,
    )
    response := httptest.NewRecorder()

    middleware.Wrap(next).ServeHTTP(response, request)

    if !called {
        t.Error("expected public learning endpoint to be called")
    }
}

// TestDisallowedOriginIsRejected memastikan origin yang tidak terdaftar ditolak.
func TestDisallowedOriginIsRejected(t *testing.T) {
    middleware := &Middleware{
        enabled: false,
        allowedOrigins: map[string]struct{}{
            "http://localhost:5173": {},
        },
    }

    request := httptest.NewRequest(
        http.MethodGet,
        "/api/v1/exercises",
        nil,
    )
    request.Header.Set("Origin", "https://untrusted.example")

    response := httptest.NewRecorder()

    middleware.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        t.Error("untrusted origin must not reach the handler")
    })).ServeHTTP(response, request)

    if response.Code != http.StatusForbidden {
        t.Errorf("expected status 403, got %d", response.Code)
    }
}

// TestParseAllowedOriginsRejectsPath memastikan CORS hanya menerima origin, bukan URL halaman.
func TestParseAllowedOriginsRejectsPath(t *testing.T) {
    _, err := parseAllowedOrigins("https://example.com/dashboard")
    if err == nil {
        t.Error("expected origin with path to be rejected")
    }
}