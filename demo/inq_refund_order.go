package demo

import (
	"fmt"

	"payment_api_go_demo/client"
	"payment_api_go_demo/config"
	"payment_api_go_demo/entity"
)

// InqRefundOrder 演示查询退款订单
//
// 接口文档：https://docs.sgate.sa/zh/v2/payinApi/
// 接口地址：POST /pay/merchant/inquiryRefund
// merRefundOrderId 与 refundOrderId 二选一
func InqRefundOrder(merRefundOrderID, refundOrderID string) {
	req := entity.InqRefundOrderRequest{
		MerchantID:       config.MerchantID,
		MerRefundOrderID: merRefundOrderID,
		RefundOrderID:    refundOrderID,
	}

	result, err := client.Post(config.APIHost+"/pay/merchant/inquiryRefund", req)
	if err != nil {
		fmt.Printf("[InqRefundOrder] ERROR: %v\n", err)
		return
	}
	fmt.Printf("[InqRefundOrder] Result: %s\n", result)
}
