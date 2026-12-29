package pagination

type Query struct {
	PageNum  int    `form:"pageNum,default=1" binding:"min=1,max=10000000"`
	PageSize int    `form:"pageSize,default=20" binding:"min=1,max=100"`
	Keyword  string `form:"keyword" binding:"max=64"`
}

type Page[T any] struct {
	Records  []T   `json:"records"`
	Total    int64 `json:"total"`
	PageNum  int   `json:"pageNum"`
	PageSize int   `json:"pageSize"`
}
