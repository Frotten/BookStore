package model

type Cart struct {
	CartID      string
	CartItems   []*CartItem //购物项
	TotalCount  int64       //总数量
	TotalAmount float64     //总金额
	UserID      int
	UserName    string
}

func (c *Cart) GetTotalCount() int64 {
	var totalCount int64 = 0
	for _, item := range c.CartItems {
		totalCount += item.Count
	}
	return totalCount //计算有多少件
}

func (c *Cart) GetTotalAmount() float64 {
	var totalAmount float64 = 0
	for _, item := range c.CartItems {
		totalAmount += item.GetAmount()
	}
	return totalAmount
}
