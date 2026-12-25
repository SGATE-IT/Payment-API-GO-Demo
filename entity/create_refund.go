package entity

// CreateRefundRequest 创建退款请求体
type CreateRefundRequest struct {
	MerchantID       string `json:"merchantId"`
	MerRefundOrderID string `json:"merRefundOrderId"`
	OrigOrderID      string `json:"origOrderId,omitempty"`
	OrigMerOrderID   string `json:"origMerOrderId,omitempty"`
	RefundAmt        string `json:"refundAmt"`
	RefundCurrency   string `json:"refundCurrency"`
	RefundDesc       string `json:"refundDesc"`
}
