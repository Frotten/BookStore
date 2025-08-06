package model

type Order struct {
	OrderID     string
	Created     string
	TotalCount  int64
	TotalAmount float64
	Status      int64 //0未发货，1已发货，2结单
	UserID      int64
}

func (order *Order) NoSend() bool {
	return order.Status == 0
}

func (order *Order) SendComplete() bool {
	return order.Status == 1
}

func (order *Order) Complete() bool {
	return order.Status == 2
}
