package auth

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "net/url"
    "os"
    "strconv"
    "strings"
    "time"

    "github.com/MicahParks/keyfunc/v3"
    "github.com/golang-jwt/jwt/v5"
)

type CognitoClaims struct {
    jwt.RegisteredClaims
    TokenUse string `json:"token_use"`
    ClientID string `json:"client_id"`
    Username string `json:"username"`
    Scope string `json:"scope"`
}

type Principal struct {
    Subject string
    Username string
    Scopes []string
}

type principalContextKey struct{}

type Middleware struct {
    enabled bool
    issuer string
    clientID string
    keys keyfunc.Keyfunc
    allowedOrigins map[string]struct{}
}

// NewMiddlewareFromEnv membuat middleware autentikasi dan CORS dari environment.
func NewMiddlewareFromEnv(ctx context.Context) (*Middleware, error) {
    appEnv := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
    if appEnv == "" {
        appEnv = "development"
    }

    authEnabled := false
    authValue := strings.TrimSpace(os.Getenv("AUTH_ENABLED"))

    if authValue != "" {
        parsed, err := strconv.ParseBool(authValue)
        if err != nil {
            return nil, fmt.Errorf("invalid AUTH_ENABLED: %w", err)
        }

        authEnabled = parsed
    }

    if appEnv == "production" && !authEnabled {
        return nil, fmt.Errorf("AUTH_ENABLED must be true in production")
    }

    allowedOrigins, err := parseAllowedOrigins(
        os.Getenv("CORS_ALLOWED_ORIGINS"),
    )
    if err != nil {
        return nil, err
    }

    if len(allowedOrigins) == 0 {
        if appEnv == "production" {
            return nil, fmt.Errorf("CORS_ALLOWED_ORIGINS is required in production")
        }

        allowedOrigins = map[string]struct{}{
            "http://localhost:5173": {},
            "http://127.0.0.1:5173": {},
        }
    }

    middleware := &Middleware{
        enabled: authEnabled,
        allowedOrigins: allowedOrigins,
    }

    if !authEnabled {
        return middleware, nil
    }

    region := strings.TrimSpace(os.Getenv("AWS_REGION"))
    userPoolID := strings.TrimSpace(os.Getenv("COGNITO_USER_POOL_ID"))
    clientID := strings.TrimSpace(os.Getenv("COGNITO_APP_CLIENT_ID"))

    if region == "" || userPoolID == "" || clientID == "" {
        return nil, fmt.Errorf(
            "AWS_REGION, COGNITO_USER_POOL_ID, and COGNITO_APP_CLIENT_ID are required",
        )
    }

    issuer := fmt.Sprintf(
        "https://cognito-idp.%s.amazonaws.com/%s",
        region,
        userPoolID,
    )

    jwksURL := issuer + "/.well-known/jwks.json"

    if _, err := url.ParseRequestURI(jwksURL); err != nil {
        return nil, fmt.Errorf("invalid Cognito JWKS URL: %w", err)
    }

    keys, err := keyfunc.NewDefaultCtx(
        ctx,
        []string{jwksURL},
    )
    if err != nil {
        return nil, fmt.Errorf("initialize Cognito JWKS: %w", err)
    }

    middleware.enabled = true
    middleware.issuer = issuer
    middleware.clientID = clientID
    middleware.keys = keys

    return middleware, nil
}

// parseAllowedOrigins memvalidasi daftar origin yang boleh mengakses API.
func parseAllowedOrigins(raw string) (map[string]struct{}, error) {
    origins := make(map[string]struct{})

    for _, value := range strings.Split(raw, ",") {
        origin := strings.TrimSpace(value)
        if origin == "" {
            continue
        }

        parsed, err := url.Parse(origin)
        if err != nil {
            return nil, fmt.Errorf("invalid CORS origin %q: %w", origin, err)
        }

        if (parsed.Scheme != "http" && parsed.Scheme != "https") ||
            parsed.Host == "" ||
            parsed.Path != "" ||
            parsed.RawQuery != "" ||
            parsed.Fragment != "" {
            return nil, fmt.Errorf("invalid CORS origin: %s", origin)
        }

        origins[strings.TrimRight(origin, "/")] = struct{}{}
    }

    return origins, nil
}

// PrincipalFromContext mengambil identitas pengguna yang sudah diverifikasi.
func PrincipalFromContext(ctx context.Context) (Principal, bool) {
    principal, ok := ctx.Value(principalContextKey{}).(Principal)
    return principal, ok
}

// verifyToken memverifikasi tanda tangan dan claims Cognito Access Token.
func (m *Middleware) verifyToken(rawToken string) (Principal, error) {
    if m.keys == nil {
        return Principal{}, fmt.Errorf("Cognito verifier is not initialized")
    }

    claims := &CognitoClaims{}

    parsedToken, err := jwt.ParseWithClaims(
        rawToken,
        claims,
        m.keys.Keyfunc,
        jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
        jwt.WithIssuer(m.issuer),
        jwt.WithExpirationRequired(),
        jwt.WithIssuedAt(),
        jwt.WithLeeway(30*time.Second),
    )
    if err != nil {
        return Principal{}, err
    }

    if !parsedToken.Valid {
        return Principal{}, fmt.Errorf("invalid token")
    }

    if claims.TokenUse != "access" {
        return Principal{}, fmt.Errorf("token must be an access token")
    }

    if claims.ClientID != m.clientID {
        return Principal{}, fmt.Errorf("token client ID does not match")
    }

    if strings.TrimSpace(claims.Subject) == "" {
        return Principal{}, fmt.Errorf("token subject is missing")
    }

    return Principal{
        Subject: claims.Subject,
        Username: claims.Username,
        Scopes: strings.Fields(claims.Scope),
    }, nil
}

// isPublicRoute menentukan endpoint yang dapat diakses tanpa login.
func isPublicRoute(r *http.Request) bool {
    if r.Method == http.MethodGet {
        if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
            return true
        }

        if r.URL.Path == "/api/v1/exercises" ||
            r.URL.Path == "/api/v1/exercises/random" ||
            strings.HasPrefix(r.URL.Path, "/api/v1/exercises/") {
            return true
        }
    }

    return false
}

// writeAuthError mengirimkan response error autentikasi dalam format JSON.
func writeAuthError(
    w http.ResponseWriter,
    statusCode int,
    message string,
) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(statusCode)

    _ = json.NewEncoder(w).Encode(map[string]string{
        "error": message,
    })
}

// Wrap menambahkan security headers, CORS, dan Cognito authentication.
func (m *Middleware) Wrap(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("X-Content-Type-Options", "nosniff")
        w.Header().Set("X-Frame-Options", "DENY")
        w.Header().Set("Referrer-Policy", "no-referrer")
        w.Header().Set("Cache-Control", "no-store")

        origin := strings.TrimSpace(r.Header.Get("Origin"))

        if origin != "" {
            if _, allowed := m.allowedOrigins[origin]; !allowed {
                writeAuthError(
                    w,
                    http.StatusForbidden,
                    "origin is not allowed",
                )
                return
            }

            w.Header().Set("Access-Control-Allow-Origin", origin)
            w.Header().Add("Vary", "Origin")
            w.Header().Set(
                "Access-Control-Allow-Methods",
                "GET, POST, PUT, PATCH, DELETE, OPTIONS",
            )
            w.Header().Set(
                "Access-Control-Allow-Headers",
                "Authorization, Content-Type, Accept, X-Request-ID",
            )
            w.Header().Set("Access-Control-Max-Age", "600")
        }

        if r.Method == http.MethodOptions {
            w.WriteHeader(http.StatusNoContent)
            return
        }

        authorizationHeader := strings.TrimSpace(
            r.Header.Get("Authorization"),
        )

        // Katalog tetap bisa diakses tanpa login.
        if !m.enabled || (isPublicRoute(r) && authorizationHeader == "") {
            next.ServeHTTP(w, r)
            return
        }

        authorization := strings.Fields(authorizationHeader)

        if len(authorization) != 2 ||
            !strings.EqualFold(authorization[0], "Bearer") {
            writeAuthError(
                w,
                http.StatusUnauthorized,
                "missing bearer token",
            )
            return
        }

        principal, err := m.verifyToken(authorization[1])

        if err != nil {
            writeAuthError(
                w,
                http.StatusUnauthorized,
                "invalid or expired access token",
            )
            return
        }

        ctx := context.WithValue(
            r.Context(),
            principalContextKey{},
            principal,
        )

        next.ServeHTTP(w, r.WithContext(ctx))
    })
}