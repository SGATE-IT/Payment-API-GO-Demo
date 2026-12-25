// GCCPay Payment API Go Demo
//
// 本 Demo 演示如何通过 GCCPay 开放接口完成以下操作：
//   - 创建收款订单（createOrder）
//   - 查询交易订单（inquiryTransactions）
//   - 创建退款（refund）
//   - 查询退款订单（inquiryRefund）
//   - 下载对账文件（downloadFile）
//   - 上传代付订单文件（uploadFile）
//
// 运行前请在 config/config.go 中替换为实际的商户信息。
package main

import (
	"fmt"

	"payment_api_go_demo/demo"
)

func main() {
	fmt.Println("===== GCCPay Payment API Go Demo =====")

	// -----------------------------------------------
	// 示例 1：创建收款订单
	// -----------------------------------------------
	fmt.Println("\n[Demo] CreateOrder")
	demo.CreateOrder()

	// -----------------------------------------------
	// 示例 2：查询交易订单（使用商户订单号）
	// 请将 merOrderId 替换为实际的商户订单号
	// -----------------------------------------------
	fmt.Println("\n[Demo] InqTranOrder")
	demo.InqTranOrder("your-mer-order-id", "")

	// -----------------------------------------------
	// 示例 3：创建退款
	// 请将参数替换为实际的订单信息
	// -----------------------------------------------
	fmt.Println("\n[Demo] CreateRefund")
	demo.CreateRefund("platform-order-id", "", "130.00", "SAR", "customer request")

	// -----------------------------------------------
	// 示例 4：查询退款订单（使用商户退款单号）
	// 请将 merRefundOrderId 替换为实际的退款单号
	// -----------------------------------------------
	fmt.Println("\n[Demo] InqRefundOrder")
	demo.InqRefundOrder("your-mer-refund-order-id", "")

	// -----------------------------------------------
	// 示例 5：下载对账文件
	// orderDate 格式：yyyyMMdd
	// -----------------------------------------------
	fmt.Println("\n[Demo] DownloadFile")
	demo.DownloadFile("20250310", "settle", "./download/")

	// -----------------------------------------------
	// 示例 6：上传代付订单所需文件
	// 请将 filePath 替换为实际文件路径
	// fileType: images（图片，<=2MB）或 files（其他文件，<=10MB）
	// scene: customer
	// -----------------------------------------------
	fmt.Println("\n[Demo] UploadFile")
	demo.UploadFile("/Users/bader/Desktop/idPhoto.jpg", "images", "customer")
}
