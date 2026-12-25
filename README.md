# Payment API Go Demo

API 文档：[https://docs.sgate.sa/zh/v2/payinApi/](https://docs.sgate.sa/zh/v2/payinApi/)

## 项目结构

```
payment_api_go_demo/
├── main.go                      # 入口文件，包含各接口调用示例
├── go.mod                       # Go 模块定义（Go 1.21）
├── config/
│   ├── config.go                # 配置常量（商户号、密钥、AES Key、API地址）
│   └── config_test.go           # API Host 与基础路径配置测试
├── client/
│   ├── api_client.go            # 公共请求客户端（签名、加密、发送、解密、验签）
│   └── api_client_test.go       # 文件上传请求构造测试
├── entity/
│   ├── create_order.go          # 创建订单请求体
│   ├── create_refund.go         # 创建退款请求体
│   ├── inq_tran_order.go        # 查询交易请求体
│   └── inq_refund_order.go      # 查询退款请求体
├── demo/
│   ├── create_order.go          # 创建订单示例
│   ├── inq_tran_order.go        # 查询交易示例
│   ├── create_refund.go         # 创建退款示例
│   ├── inq_refund_order.go      # 查询退款示例
│   ├── download_file.go         # 下载对账文件示例
│   └── upload_file.go           # 上传代付订单文件示例
└── utils/
    ├── aes.go                   # AES 加解密（AES/CBC/PKCS7Padding）
    └── rsa.go                   # RSA 签名/验签（SHA256withRSA）
```

## 快速开始

**1. 配置密钥**

修改 `config/config.go`，填入您的商户信息：

| 配置项 | 说明 |
|---|---|
| `MerchantID` | 商户号，由平台分配 |
| `MerchantKeyID` | 密钥ID，由平台分配 |
| `MerchantPrivateKey` | 商户RSA私钥（PKCS8格式，Base64编码，无PEM头尾），用于对请求签名 |
| `PlatformPublicKey` | 平台RSA公钥（X509格式，Base64编码，无PEM头尾），用于验证响应签名 |
| `AESKey` | AES密钥（32位十六进制字符串），由平台提供 |
| `APIHost` | API Host，`APIBaseURL` 和 `OpenAPIBaseURL` 均基于此配置拼接 |

**2. 运行 Demo**

```bash
go run main.go
```

取消 `main.go` 中对应示例的注释即可调用不同接口。

## 请求流程

每次 API 调用均经过以下安全处理（由 `client/api_client.go` 统一处理）：

```
请求体 JSON
  → 商户私钥 RSA 签名 → 写入请求头 signature
  → AES 加密请求体    → 以 {"aesBuffer":"..."} 格式发送

响应体 data 字段
  → AES 解密
  → 平台公钥验证响应头 signature
```

文件上传接口 `/pay/files/upload` 是特殊接口：

- 使用 `multipart/form-data` 上报 `merchantId`、`file`、`type`、`scene`
- 请求体不使用 AES 加密
- 请求签名的 body 固定为空字符串 `""`
- 响应数据中的 `data` 不使用 AES 加密

## 接口列表

| Demo 文件 | 接口路径 | 说明 |
|---|---|---|
| `demo/create_order.go` | `/pay/merchant/createOrder` | 创建支付订单 |
| `demo/inq_tran_order.go` | `/pay/merchant/inquiryTransactions` | 查询交易订单 |
| `demo/create_refund.go` | `/pay/merchant/refund` | 申请退款 |
| `demo/inq_refund_order.go` | `/pay/merchant/inquiryRefund` | 查询退款结果 |
| `demo/download_file.go` | `/pay/merchant/downloadFile` | 下载对账文件 |
| `demo/upload_file.go` | `/pay/files/upload` | 上传代付订单所需客户文件 |

## 文件上传示例

```go
demo.UploadFile("/Users/demo/Pictures/xxxxxx.jpg", "images", "customer")
```

参数说明：

| 参数 | 说明 |
|---|---|
| `filePath` | 待上传文件的本地路径 |
| `fileType` | `images` 图片类文件，大小不能超过 2MB；`files` 其他文件，大小不能超过 10MB |
| `scene` | 文件场景，客户文件传 `customer` |
