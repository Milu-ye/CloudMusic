package common_dto

type PageRequest struct {
	Page     int `form:"pageNum,default=1"`   //页数
	PageSize int `form:"pageSize,default=10"` //每页数量
}

func (pr *PageRequest) getOffset() int {
	return (pr.Page - 1) * pr.PageSize
}

type PageResult struct {
	Total int         `json:"total"` //总条数
	Page  int         `json:"page"`  //当前页
	Data  interface{} `json:"data"`  // 数据
}
