package bom

import (
    "encoding/json"
    "log"
    "net/http"

    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/pradityasaputradev-creator/erp-steel-manufacturing/backend/api-go/internal/platform/httpx"
)

type BOM struct {
    ID            string          `json:"id"`
    Code          string          `json:"code"`
    Name          string          `json:"name"`
    TowerType     string          `json:"tower_type"`
    ProductType   string          `json:"product_type"`
    Status        string          `json:"status"`
    Revision      string          `json:"revision"`
    TotalWeightKg int             `json:"total_weight_kg"`
    GalvanizeSpec string          `json:"galvanize_spec"`
    Materials     json.RawMessage `json:"materials"`
}

const query = `
SELECT b.code, b.name, b.tower_type, b.product_type, b.status, b.revision,
       b.total_weight_kg, b.galvanize_spec,
       COALESCE(json_agg(json_build_object('part', i.part, 'qty', i.qty, 'unit', i.unit) ORDER BY i.id)
                FILTER (WHERE i.id IS NOT NULL), '[]')
FROM boms b LEFT JOIN bom_items i ON i.bom_code = b.code
WHERE $1 = '' OR b.product_type = $1
GROUP BY b.code ORDER BY b.code`

func Register(mux *http.ServeMux, db *pgxpool.Pool) {
    mux.HandleFunc("GET /api/bom", func(w http.ResponseWriter, r *http.Request) {
        fail := func(err error) {
            log.Println("bom:", err)
            httpx.JSON(w, http.StatusInternalServerError, map[string]string{"message": "gagal mengambil BOM"})
        }
        rows, err := db.Query(r.Context(), query, r.URL.Query().Get("product_type"))
        if err != nil {
            fail(err)
            return
        }
        defer rows.Close()

        items := []BOM{}
        for rows.Next() {
            var b BOM
            if err := rows.Scan(&b.Code, &b.Name, &b.TowerType, &b.ProductType, &b.Status,
                &b.Revision, &b.TotalWeightKg, &b.GalvanizeSpec, &b.Materials); err != nil {
                fail(err)
                return
            }
            b.ID = b.Code
            items = append(items, b)
        }
        if err := rows.Err(); err != nil {
            fail(err)
            return
        }
        httpx.JSON(w, http.StatusOK, items)
    })
}
