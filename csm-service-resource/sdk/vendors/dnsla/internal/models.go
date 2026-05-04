package internal

type Response[T any] struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data T      `json:"data"`
}

type CreateDomainRequest struct {
	GroupId string `json:"groupId"`
	Domain  string `json:"domain"`
}

type GeneralID struct {
	Id string `json:"id"`
}

type AbleState struct {
	Id    string `json:"id"`    // zone id
	State int    `json:"state"` // 状态
}

type DomainInfo struct {
	Id            string `json:"id"`            // 域名id
	CreatedAt     int    `json:"createdAt"`     // 域名添加时间 Unix 时间戳
	UpdatedAt     int    `json:"updatedAt"`     // 域名最后修改时间 Unix 时间戳
	UserId        string `json:"userId"`        // 用户id
	UserAccount   string `json:"userAccount"`   // 用户账号
	AssetId       string `json:"assetId"`       // 域名当前生效套餐的资产id
	GroupId       string `json:"groupId"`       // 分组id,空为默认分组
	GroupName     string `json:"groupName"`     // 分组名称,空为默认分组
	Domain        string `json:"domain"`        // Punycode 编码后的域名
	DisplayDomain string `json:"displayDomain"` // Punycode 编码前的域名
	State         int    `json:"state"`         // 域名状态 1 正常 | 2 暂停 其他状态咨询客服
	NsState       int    `json:"nsState"`       // 域名NS状态 0 未知 | 1 匹配 | 2 未匹配 | 3 未加入
	NsCheckedAt   int    `json:"nsCheckedAt"`   // 域名NS检查时间
	ProductCode   string `json:"productCode"`   // 域名套餐代码
	ProductName   string `json:"productName"`   // 域名套餐名称
	ExpiredAt     int64  `json:"expiredAt"`     // 过期时间 Unix 时间戳,免费域名过期时间 2100-01-01
	QuoteDomainId string `json:"quoteDomainId"` // 引用域名id
	QuoteDomain   string `json:"quoteDomain"`   // 引用域名
	Suffix        string `json:"suffix"`        // Punycode 编码后的顶级域名
	DisplaySuffix string `json:"displaySuffix"` // Punycode 编码前的顶级域名
}

type AddRecordRequest struct {
	ID         string  `json:"id,omitempty"`
	DomainId   string  `json:"domainId,omitempty"`   // 域名id	string	YES
	Type       int     `json:"type"`                 // 记录类型	int	YES
	Host       string  `json:"host"`                 // 主机头，默认 @	string	YES
	Data       string  `json:"data"`                 // 记录值	string	YES
	Ttl        int     `json:"ttl"`                  // TTL， 1~4294967295	int	YES
	GroupId    *string `json:"groupId,omitempty"`    // 分组id,默认分组为空字符串	string	NO
	LineId     *string `json:"lineId,omitempty"`     // 线路id,参考线路文档	string	NO
	Preference *int    `json:"preference,omitempty"` // 优先级 MX 记录有效， 1~55	int	NO
	Weight     *int    `json:"weight,omitempty"`     // 权重 A CNAME AAAA URL转发 记录有效,1~10	int	NO
	Dominant   *bool   `json:"dominant,omitempty"`   // 是否显性URL转发，URL转发记录有效	bool	NO
}

type RecordPageResult struct {
	Total   int      `json:"total"`
	Results []Record `json:"results"`
}

type Record struct {
	Id          string `json:"id,omitempty"`          // 域名id
	CreatedAt   int    `json:"createdAt,omitempty"`   // 域名添加时间 Unix 时间戳
	UpdatedAt   int    `json:"updatedAt,omitempty"`   // 域名最后修改时间 Unix 时间戳
	DomainId    string `json:"domainId,omitempty"`    // 域名id
	GroupId     string `json:"groupId,omitempty"`     // 分组id,空为默认分组
	GroupName   string `json:"groupName,omitempty"`   // 分组名称,空为默认分组
	Host        string `json:"host,omitempty"`        // Punycode 编码后的主机头
	DisplayHost string `json:"displayHost,omitempty"` // Punycode 编码前的主机头
	Type        int    `json:"type,omitempty"`        // 记录类型
	LineId      string `json:"lineId,omitempty"`      // 线路id，参考线路文档
	LineCode    string `json:"lineCode,omitempty"`    // 线路code，参考线路文档
	LineName    string `json:"lineName,omitempty"`    // 线路名称，参考线路文档
	Data        string `json:"data,omitempty"`        // Punycode 编码后的记录值
	DisplayData string `json:"displayData,omitempty"` // Punycode 编码前的记录值
	Ttl         int    `json:"ttl,omitempty"`         // TTL
	Weight      int    `json:"weight,omitempty"`      // 权重
	Preference  int    `json:"preference,omitempty"`  // MX优先级
	Domaint     bool   `json:"domaint,omitempty"`     // 是否显性URL转发
	System      bool   `json:"system,omitempty"`      // 是否系统解析记录
	Disable     bool   `json:"disable,omitempty"`     // 是否暂停
}
