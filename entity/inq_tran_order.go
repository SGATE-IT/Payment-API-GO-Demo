package entity

// InqTranOrderRequest 查询交易订单请求体（merOrderId 与 orderId 二选一）
type InqTranOrderRequest struct {
	MerchantID string `json:"merchantId"`
	MerOrderID string `json:"merOrderId,omitempty"`
	OrderID    string `json:"orderId,omitempty"`
}
