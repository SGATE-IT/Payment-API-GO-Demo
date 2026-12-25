package demo

import (
	"fmt"

	"payment_api_go_demo/client"
	"payment_api_go_demo/config"
	"payment_api_go_demo/entity"

	"github.com/google/uuid"
)

// CreateRefund 演示创建退款
//
// 接口文档：https://docs.sgate.sa/zh/v2/payinApi/
// 接口地址：POST /pay/merchant/refund
// origOrderId 与 origMerOrderId 二选一
func CreateRefund(origOrderID, origMerOrderID, refundAmt, refundCurrency, refundDesc string) {
	req := entity.CreateRefundRequest{
		MerchantID:       config.MerchantID,
		MerRefundOrderID: uuid.NewString(), // 退款单号（全局唯一）
		OrigOrderID:      origOrderID,
		OrigMerOrderID:   origMerOrderID,
		RefundAmt:        refundAmt,
		RefundCurrency:   refundCurrency,
		RefundDesc:       refundDesc,
	}

	result, err := client.Post(config.APIHost+"/pay/merchant/refund", req)
	if err != nil {
		fmt.Printf("[CreateRefund] ERROR: %v\n", err)
		return
	}
	fmt.Printf("[CreateRefund] Result: %s\n", result)
}
