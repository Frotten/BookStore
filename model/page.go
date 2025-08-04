package model

type Page struct {
	Books       []*Book //每一页查询出来的图书的切片
	PageNo      int64   //当前页
	PageSize    int64   //每页显示的图书数量
	TotalPageNo int64   //总页数
	TotalRecord int64   //总记录数
	MinPrice    string
	MaxPrice    string
	Login       bool
	Username    string
}

func (p *Page) TestPrev() bool {
	return p.PageNo > 1
}

func (p *Page) TestEnd() bool {
	return p.PageNo < p.TotalPageNo
}

func (p *Page) GetPrevPage() int64 {
	if p.TestPrev() {
		return p.PageNo - 1
	} else {
		return 1
	}
}

func (p *Page) GetNextPage() int64 {
	if p.TestEnd() {
		return p.PageNo + 1
	} else {
		return p.TotalPageNo
	}
}
