package demo

import (
	"fmt"

	"payment_api_go_demo/client"
	"payment_api_go_demo/config"
)

// UploadFile 演示上传代付订单所需文件。
//
// 接口地址：POST /pay/files/upload
// fileType:
//   - images 图片类文件，大小不能超过 2MB
//   - files  其他文件，大小不能超过 10MB
//
// scene 固定示例：customer（客户文件）
func UploadFile(filePath, fileType, scene string) {
	result, err := client.UploadFile(
		config.APIHost+"/pay/files/upload",
		config.MerchantID,
		filePath,
		fileType,
		scene,
	)
	if err != nil {
		fmt.Printf("[UploadFile] ERROR: %v\n", err)
		return
	}
	fmt.Printf("[UploadFile] Result: %s\n", result)
}
