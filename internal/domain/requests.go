package domain

type Input struct {
	Name        string `json:"name"`
	Picture     string `json:"picture"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	Stock       int    `json:"stock"`
}

type ListFilter struct {
	Search string
	Sort   string // name | price | stock | created_at
	Order  string
	Limit  int
	Offset int
}

type ListParams struct {
	Search string
	Page   int
	Limit  int
	Sort   string
	Order  string
}
