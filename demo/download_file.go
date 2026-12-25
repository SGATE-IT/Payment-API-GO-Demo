package demo

import (
	"fmt"

	"payment_api_go_demo/client"
	"payment_api_go_demo/config"
)

// DownloadFile 演示下载对账文件
//
// 接口文档：https://docs.sgate.sa/zh/v2/payinApi/
// 接口地址：POST /pay/merchant/downloadFile
// orderDate 格式：yyyyMMdd，例如 "20250310"
// fileType  对账文件固定传 "settle"
func DownloadFile(orderDate, fileType, saveDir string) {
	params := map[string]string{
		"merchantId": config.MerchantID,
		"orderDate":  orderDate,
		"fileType":   fileType,
	}

	savePath, err := client.DownloadFile(config.APIHost+"/pay/merchant/downloadFile", params, saveDir)
	if err != nil {
		fmt.Printf("[DownloadFile] ERROR: %v\n", err)
		return
	}
	fmt.Printf("[DownloadFile] Saved to: %s\n", savePath)
}
