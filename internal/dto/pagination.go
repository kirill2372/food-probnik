package dto

type PaginationQuery struct {
	Page    int    `form:"page"`
	Limit   int    `form:"limit"`
	Name    string `form:"name"`
	Address string `form:"address"`
	Sort    string `form:"sort"`
	Order   string `form:"order"`
}