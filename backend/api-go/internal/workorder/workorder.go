package workorder

import (
    "encoding/json"
    "log"
    "net/http"
    "slices"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/pradityasaputradev-creator/erp-steel-manufacturing/backend/api-go/internal/platform/httpx"
)

var stages = []string{"cutting", "drilling", "fitting", "welding", "qc_fabrikasi", "galvanizing", "qc_galvanis", "packing", "shipped"}

type WorkOrder struct {
    ID          string `json:"id"`
    Code        string `json:"code"`
    TowerType   string `json:"tower_type"`
    SiteName    string `json:"site_name"`
    Qty         int    `json:"qty"`
    Stage       string `json:"stage"`
    ProgressPct int    `json:"progress_pct"`
    UpdatedAt   string `json:"updated_at"`
}

func message(w http.ResponseWriter, status int, text string) {
    httpx.JSON(w, status, map[string]string{"message": text})
}

func Register(mux *http.ServeMux, db *pgxpool.Pool) {
    mux.HandleFunc("GET /api/work-orders", func(w http.ResponseWriter, r *http.Request) {
        rows, err := db.Query(r.Context(), `
            SELECT code, tower_type, site_name, qty, stage,
                   to_char(updated_at AT TIME ZONE 'Asia/Jakarta', 'DD Mon HH24:MI')
            FROM work_orders WHERE $1 = '' OR stage = $1 ORDER BY code`,
            r.URL.Query().Get("stage"))
        if err != nil {
            log.Println("work order:", err)
            message(w, http.StatusInternalServerError, "gagal mengambil work order")
            return
        }
        defer rows.Close()

        items := []WorkOrder{}
        for rows.Next() {
            var o WorkOrder
            if err := rows.Scan(&o.Code, &o.TowerType, &o.SiteName, &o.Qty, &o.Stage, &o.UpdatedAt); err != nil {
                log.Println("work order:", err)
                message(w, http.StatusInternalServerError, "gagal membaca work order")
                return
            }
            o.ID = o.Code
            o.ProgressPct = ((slices.Index(stages, o.Stage)+1)*100 + 3) / len(stages)
            items = append(items, o)
        }
        if err := rows.Err(); err != nil {
            log.Println("work order:", err)
            message(w, http.StatusInternalServerError, "gagal membaca work order")
            return
        }
        httpx.JSON(w, http.StatusOK, items)
    })

    mux.HandleFunc("PATCH /api/work-orders/{id}/stage", func(w http.ResponseWriter, r *http.Request) {
        var body struct {
            Stage string `json:"stage"`
        }
        if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
            message(w, http.StatusBadRequest, "data tidak valid")
            return
        }
        ctx, id := r.Context(), r.PathValue("id")
        var current string
        invalid := false

        err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
            if err := tx.QueryRow(ctx, "SELECT stage FROM work_orders WHERE code=$1 FOR UPDATE", id).Scan(&current); err != nil {
                return err
            }
            if slices.Index(stages, body.Stage) != slices.Index(stages, current)+1 {
                invalid = true
                return nil
            }
            if _, err := tx.Exec(ctx, "UPDATE work_orders SET stage=$1, updated_at=now() WHERE code=$2", body.Stage, id); err != nil {
                return err
            }
            _, err := tx.Exec(ctx, "INSERT INTO work_order_logs (wo_code, from_stage, to_stage) VALUES ($1,$2,$3)", id, current, body.Stage)
            return err
        })

        switch {
        case err == pgx.ErrNoRows:
            message(w, http.StatusNotFound, "work order tidak ditemukan")
        case err != nil:
            log.Println("work order:", err)
            message(w, http.StatusInternalServerError, "gagal memperbarui tahap")
        case invalid:
            message(w, http.StatusUnprocessableEntity, "tahap hanya boleh maju satu langkah")
        default:
            message(w, http.StatusOK, "tahap diperbarui")
        }
    })
}

