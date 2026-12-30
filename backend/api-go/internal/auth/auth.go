package auth

import (
    "crypto/rand"
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "log"
    "net/http"
    "strings"

    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/pradityasaputradev-creator/erp-steel-manufacturing/backend/api-go/internal/platform/httpx"
)

func hash(token string) string {
    sum := sha256.Sum256([]byte(token))
    return hex.EncodeToString(sum[:])
}

func fail(w http.ResponseWriter, status int, text string) {
    httpx.JSON(w, status, map[string]string{"message": text})
}

func Register(mux *http.ServeMux, db *pgxpool.Pool) {
    mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, r *http.Request) {
        var req struct{ Email, Password string }
        if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
            fail(w, http.StatusBadRequest, "data tidak valid")
            return
        }
        var id int
        var name, role string
        err := db.QueryRow(r.Context(), `SELECT id, name, role FROM users
            WHERE email = $1 AND password_hash = crypt($2, password_hash)`,
            req.Email, req.Password).Scan(&id, &name, &role)
        if err != nil {
            log.Println("login ditolak:", err)
            fail(w, http.StatusUnauthorized, "email atau password salah")
            return
        }
        b := make([]byte, 32)
        rand.Read(b)
        token := hex.EncodeToString(b)
        if _, err := db.Exec(r.Context(), `INSERT INTO sessions VALUES ($1, $2, now() + interval '8 hours')`,
            hash(token), id); err != nil {
            log.Println("login:", err)
            fail(w, http.StatusInternalServerError, "gagal login")
            return
        }
        httpx.JSON(w, http.StatusOK, map[string]any{
            "token": token,
            "user":  map[string]string{"name": name, "role": role},
        })
    })
}

// Require mewajibkan token. Selain GET hanya untuk admin dan produksi.
func Require(db *pgxpool.Pool, next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path == "/api/login" {
            next.ServeHTTP(w, r)
            return
        }
        token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
        var role string
        if !ok || db.QueryRow(r.Context(), `SELECT u.role FROM sessions s JOIN users u ON u.id = s.user_id
            WHERE s.token_hash = $1 AND s.expires_at > now()`, hash(token)).Scan(&role) != nil {
            fail(w, http.StatusUnauthorized, "silakan login")
            return
        }
        if r.Method != http.MethodGet && role != "admin" && role != "produksi" {
            fail(w, http.StatusForbidden, "role tidak diizinkan")
            return
        }
        next.ServeHTTP(w, r)
    })
}
