package rest

type PageResult struct {
	Page int `json:"page"`

	PerPageSize int `json:"perPageSize"`

	Total int `json:"total"`

	Items interface{} `json:"items"`
}

func (p *PageResult) GetTotalPages() int {
	if p.Total < 0 {
		return -1
	}

	count := p.Total / p.PerPageSize

	if p.Total%p.PerPageSize > 0 {
		count++
	}

	return count
}

func (p *PageResult) HasNext() bool {
	return (p.Page + 1) <= p.GetTotalPages()
}

func (p *PageResult) HasPre() bool {
	return (p.Page - 1) >= 1
}

func (p *PageResult) GetNextPage() int {
	if p.HasNext() {
		return p.Page + 1
	} else {
		return p.Page
	}
}

func (p *PageResult) GetPrePage() int {
	if p.HasPre() {
		return p.Page - 1
	} else {
		return p.Page
	}
}
