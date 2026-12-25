package demo

import (
	"fmt"

	"payment_api_go_demo/client"
	"payment_api_go_demo/config"
	"payment_api_go_demo/entity"
)

// InqTranOrder 演示查询交易订单
//
// 接口文档：https://docs.sgate.sa/zh/v2/payinApi/
// 接口地址：POST /pay/merchant/inquiryTransactions
// merOrderId 与 orderId 二选一
func InqTranOrder(merOrderID, orderID string) {
	req := entity.InqTranOrderRequest{
		MerchantID: config.MerchantID,
		MerOrderID: merOrderID,
		OrderID:    orderID,
	}

	result, err := client.Post(config.APIHost+"/pay/merchant/inquiryTransactions", req)
	if err != nil {
		fmt.Printf("[InqTranOrder] ERROR: %v\n", err)
		return
	}
	fmt.Printf("[InqTranOrder] Result: %s\n", result)
}
