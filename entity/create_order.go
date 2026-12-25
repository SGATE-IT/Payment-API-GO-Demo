package entity

// CreateOrderRequest 创建订单请求体
type CreateOrderRequest struct {
	MerchantID      string        `json:"merchantId"`
	MerOrderID      string        `json:"merOrderId"`
	SubMerID        string        `json:"subMerId,omitempty"`
	OrderType       string        `json:"orderType"`
	PaymentType     string        `json:"paymentType"`
	OrderAmt        string        `json:"orderAmt"`
	OrderCurrency   string        `json:"orderCurrency"`
	ExpireTime      int           `json:"expireTime"`
	FrontRedirectURL string       `json:"frontRedirectUrl"`
	OrderDesc       string        `json:"orderDesc"`
	ProductInfo     []ProductInfo `json:"productInfo"`
	CustomerInfo    CustomerInfo  `json:"customerInfo"`
	DeliveryInfo    DeliveryInfo  `json:"deliveryInfo"`
}

// ProductInfo 商品信息
type ProductInfo struct {
	ProductType      string `json:"productType"`
	ProductName      string `json:"productName"`
	ProductSku       string `json:"productSku"`
	ProductQuantity  int    `json:"productQuantity"`
	ProductUnitPrice string `json:"productUnitPrice"`
	ProductCurrency  string `json:"productCurrency"`
	ProductDesc      string `json:"productDesc"`
	ProductAvatarURL string `json:"productAvatarUrl"`
}

// CustomerInfo 客户信息
type CustomerInfo struct {
	CustomerUID      string `json:"customerUid"`
	CustomerName     string `json:"customerName"`
	CustomerPhone    string `json:"customerPhone"`
	CustomerEmail    string `json:"customerEmail"`
	CustomerPlatform string `json:"customerPlatform"`
}

// DeliveryInfo 收货地址
type DeliveryInfo struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Phone     string `json:"phone"`
	Country   string `json:"country"`
	City      string `json:"city"`
	Address   string `json:"address"`
	ZipCode   string `json:"zipCode"`
}
