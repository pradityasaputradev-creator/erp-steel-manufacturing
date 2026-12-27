package inventory

type Material struct {
    Code  string `json:"code"`
    Name  string `json:"name"`
    Stock int    `json:"stock"`
}
