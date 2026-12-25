// Package demo 提供各 API 接口的示例调用。
package demo

import (
	"fmt"

	"payment_api_go_demo/client"
	"payment_api_go_demo/config"
	"payment_api_go_demo/entity"

	"github.com/google/uuid"
)

// CreateOrder 演示创建收款订单
//
// 接口文档：https://docs.sgate.sa/zh/v2/payinApi/
// 接口地址：POST /pay/merchant/createOrder
func CreateOrder() {
	order := entity.CreateOrderRequest{
		MerchantID:       config.MerchantID,
		MerOrderID:       uuid.NewString(), // 商户订单号（全局唯一）
		SubMerID:         "",               // 子商户号（无则留空）
		OrderType:        "online_payin",
		PaymentType:      "stcpay,cardpay,applepay",
		OrderAmt:         "130.00",
		OrderCurrency:    "SAR",
		ExpireTime:       30, // 订单有效时长（分钟）
		FrontRedirectURL: "http://localhost:8080/pay/callback",
		OrderDesc:        "Test order",
		ProductInfo: []entity.ProductInfo{
			{
				ProductType:      "physical",
				ProductName:      "hua wei car",
				ProductSku:       "23232323",
				ProductQuantity:  1,
				ProductUnitPrice: "100.00",
				ProductCurrency:  "SAR",
				ProductDesc:      "TEST",
				ProductAvatarURL: "https://example.com/p1.jpg",
			},
			{
				ProductType:      "virtual",
				ProductName:      "game coin",
				ProductSku:       "g12345",
				ProductQuantity:  2,
				ProductUnitPrice: "30.00",
				ProductCurrency:  "SAR",
				ProductDesc:      "TEST virtual",
				ProductAvatarURL: "https://example.com/p2.jpg",
			},
		},
		CustomerInfo: entity.CustomerInfo{
			CustomerUID:      "1234-5637-2334-1233",
			CustomerName:     "Mr heihei",
			CustomerPhone:    "5001999921",
			CustomerEmail:    "123456789@example.com",
			CustomerPlatform: "wechat",
		},
		DeliveryInfo: entity.DeliveryInfo{
			FirstName: "lala",
			LastName:  "Mr",
			Phone:     "5001999921",
			Country:   "china",
			City:      "beijing",
			Address:   "China beijing chaoyang",
			ZipCode:   "100000",
		},
	}

	result, err := client.Post(config.APIHost+"/pay/merchant/createOrder", order)
	if err != nil {
		fmt.Printf("[CreateOrder] ERROR: %v\n", err)
		return
	}
	fmt.Printf("[CreateOrder] Result: %s\n", result)
}
