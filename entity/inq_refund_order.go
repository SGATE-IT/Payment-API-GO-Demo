package entity

// InqRefundOrderRequest 查询退款订单请求体（merRefundOrderId 与 refundOrderId 二选一）
type InqRefundOrderRequest struct {
	MerchantID       string `json:"merchantId"`
	MerRefundOrderID string `json:"merRefundOrderId,omitempty"`
	RefundOrderID    string `json:"refundOrderId,omitempty"`
}
