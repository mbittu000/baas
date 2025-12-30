package structs

type Client struct {
	ID       int64  `json:"id" db:"id"`
	Name     string `json:"name" db:"name"`
	Business string `json:"business" db:"business"`
	Address  string `json:"address" db:"address"`
	Plan     int    `json:"plan" db:"plan"`
	Start    int64  `json:"start" db:"start"`
	End      int64  `json:"end" db:"end"`
	Pages    int    `json:"pages" db:"pages"`
	DB       string `json:"db" db:"db"`
	Phone    string `json:"phone" db:"phone"`
	Domain   string `json:"domain" db:"domain"`
}
