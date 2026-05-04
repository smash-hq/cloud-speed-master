package internal

import (
	"encoding/json"
)

// GenericResponse 是 cdnfly 通用 API 响应结构
type GenericResponse[T any] struct {
	Code any    `json:"code"` // int or string
	Data T      `json:"data"`
	Msg  string `json:"msg"`
}

type AddDomainRequest struct {
	ID              *int           `json:"id,omitempty,omitempty"`
	UserPackage     int            `json:"user_package,omitempty"`
	Domain          *string        `json:"domain,omitempty"`
	Backend         *[]BackendItem `json:"backend,omitempty"`
	Enable          *bool          `json:"enable,omitempty"`
	BackendHTTPPort *string        `json:"backend_http_port,omitempty"`
	HTTPListen      *HTTPListen    `json:"http_listen,omitempty"`
	HTTPSListen     *HTTPSListen   `json:"https_listen,omitempty"`
}

type HTTPListen struct {
	Port *string `json:"port,omitempty"`
}

// SiteConfig represents the full site configuration from CDNfly-like system.
type SiteConfig struct {
	Acl                 *int             `json:"acl,omitempty"`
	AcmeProxyToOrgin    *int             `json:"acme_proxy_to_orgin,omitempty"`
	Backend             *string          `json:"backend,omitempty"`
	BackendHost         *string          `json:"backend_host,omitempty"`
	BackendHTTPPort     *string          `json:"backend_http_port,omitempty"`
	BackendHTTPSPort    *string          `json:"backend_https_port,omitempty"`
	BackendPortMapping  *int             `json:"backend_port_mapping,omitempty"`
	BackendProtocol     *string          `json:"backend_protocol,omitempty"`
	BackupNodeGroup     *interface{}     `json:"backup_node_group,omitempty"`
	BackupNodeGroupName *interface{}     `json:"backup_node_group_name,omitempty"`
	BalanceWay          *string          `json:"balance_way,omitempty"`
	BlackIP             *string          `json:"black_ip,omitempty"`
	BlockProxy          *int             `json:"block_proxy,omitempty"`
	BlockRegion         *string          `json:"block_region,omitempty"`
	CCDefaultRule       *int             `json:"cc_default_rule,omitempty"`
	CCSwitch            *json.RawMessage `json:"cc_switch,omitempty"`
	CnameDomain         *string          `json:"cname_domain,omitempty"`
	CnameHostname       *string          `json:"cname_hostname,omitempty"`
	CnameMode           *string          `json:"cname_mode,omitempty"`
	CnameState          *string          `json:"cname_state,omitempty"`
	CnameTaskID         *int             `json:"cname_task_id,omitempty"`
	Cors                *string          `json:"cors,omitempty"`
	CreateAt            *string          `json:"create_at,omitempty"`
	CreateAt2           *string          `json:"create_at2,omitempty"`
	Domain              *string          `json:"domain,omitempty"`
	Enable              *int             `json:"enable,omitempty"`
	EnableBackupGroup   *int             `json:"enable_backup_group,omitempty"`
	EndAt               *string          `json:"end_at,omitempty"`
	ExtraCCRule         *json.RawMessage `json:"extra_cc_rule,omitempty"`
	GzipEnable          *int             `json:"gzip_enable,omitempty"`
	GzipTypes           *string          `json:"gzip_types,omitempty"`
	HealthCheck         *string          `json:"health_check,omitempty"`
	Hotlink             *string          `json:"hotlink,omitempty"`
	HTTPListen          *string          `json:"http_listen,omitempty"`
	HTTPSListen         *json.RawMessage `json:"https_listen,omitempty"`
	ID                  *int             `json:"id,omitempty"`
	Name                *string          `json:"name,omitempty"`
	NodeGroupID         *int             `json:"node_group_id,omitempty"`
	NodeGroupName       *interface{}     `json:"node_group_name,omitempty"`
	PackageID           *int             `json:"package_id,omitempty"`
	PackageName         *string          `json:"package_name,omitempty"`
	Page404             *string          `json:"page_404,omitempty"`
	Page50x             *string          `json:"page_50x,omitempty"`
	ProxyCache          *json.RawMessage `json:"proxy_cache,omitempty"`
	ProxyHTTPVersion    *string          `json:"proxy_http_version,omitempty"`
	ProxyTimeout        *string          `json:"proxy_timeout,omitempty"`
	Range               *int             `json:"range,omitempty"`
	RecordID            *string          `json:"record_id,omitempty"`
	RegionID            *int             `json:"region_id,omitempty"`
	RegionName          *string          `json:"region_name,omitempty"`
	ReqHeader           *json.RawMessage `json:"req_header,omitempty"`
	RespHeader          *json.RawMessage `json:"resp_header,omitempty"`
	SCnameDomain        *string          `json:"s.cname_domain,omitempty"`
	SCnameHostname      *string          `json:"s.cname_hostname,omitempty"`
	SCnameMode          *string          `json:"s.cname_mode,omitempty"`
	SiteState           *string          `json:"site_state,omitempty"`
	SpiderAllow         *string          `json:"spider_allow,omitempty"`
	State               *string          `json:"state,omitempty"`
	SyncState           *string          `json:"sync_state,omitempty"`
	TaskID              *int             `json:"task_id,omitempty"`
	Uid                 *int             `json:"uid,omitempty"`
	UpCnameDomain       *string          `json:"up_cname_domain,omitempty"`
	UpCnameHostname     *string          `json:"up_cname_hostname,omitempty"`
	UpdateAt            *string          `json:"update_at,omitempty"`
	UpdateAt2           *string          `json:"update_at2,omitempty"`
	UpsKeepalive        *int             `json:"ups_keepalive,omitempty"`
	UpsKeepaliveConn    *int             `json:"ups_keepalive_conn,omitempty"`
	UpsKeepaliveTimeout *int             `json:"ups_keepalive_timeout,omitempty"`
	URLRewrite          *json.RawMessage `json:"url_rewrite,omitempty"`
	UserPackage         *int             `json:"user_package,omitempty"`
	Version             *int             `json:"version,omitempty"`
	WebsocketEnable     *int             `json:"websocket_enable,omitempty"`
	WhiteIP             *string          `json:"white_ip,omitempty"`
}

// SiteConfigResponse 由于json.RawMessage 的解析问题，这里需要将 json.RawMessage 转为 string
type SiteConfigResponse struct {
	Acl                 *int         `json:"acl,omitempty"`
	AcmeProxyToOrgin    *int         `json:"acme_proxy_to_orgin,omitempty"`
	Backend             *string      `json:"backend,omitempty"`
	BackendHost         *string      `json:"backend_host,omitempty"`
	BackendHTTPPort     *string      `json:"backend_http_port,omitempty"`
	BackendHTTPSPort    *string      `json:"backend_https_port,omitempty"`
	BackendPortMapping  *int         `json:"backend_port_mapping,omitempty"`
	BackendProtocol     *string      `json:"backend_protocol,omitempty"`
	BackupNodeGroup     *interface{} `json:"backup_node_group,omitempty"`
	BackupNodeGroupName *interface{} `json:"backup_node_group_name,omitempty"`
	BalanceWay          *string      `json:"balance_way,omitempty"`
	BlackIP             *string      `json:"black_ip,omitempty"`
	BlockProxy          *int         `json:"block_proxy,omitempty"`
	BlockRegion         *string      `json:"block_region,omitempty"`
	CCDefaultRule       *int         `json:"cc_default_rule,omitempty"`
	CCSwitch            *string      `json:"cc_switch,omitempty"`
	CnameDomain         *string      `json:"cname_domain,omitempty"`
	CnameHostname       *string      `json:"cname_hostname,omitempty"`
	CnameMode           *string      `json:"cname_mode,omitempty"`
	CnameState          *string      `json:"cname_state,omitempty"`
	CnameTaskID         *int         `json:"cname_task_id,omitempty"`
	Cors                *string      `json:"cors,omitempty"`
	CreateAt            *string      `json:"create_at,omitempty"`
	CreateAt2           *string      `json:"create_at2,omitempty"`
	Domain              *string      `json:"domain,omitempty"`
	Enable              *int         `json:"enable,omitempty"`
	EnableBackupGroup   *int         `json:"enable_backup_group,omitempty"`
	EndAt               *string      `json:"end_at,omitempty"`
	ExtraCCRule         *string      `json:"extra_cc_rule,omitempty"`
	GzipEnable          *int         `json:"gzip_enable,omitempty"`
	GzipTypes           *string      `json:"gzip_types,omitempty"`
	HealthCheck         *string      `json:"health_check,omitempty"`
	Hotlink             *string      `json:"hotlink,omitempty"`
	HTTPListen          *string      `json:"http_listen,omitempty"`
	HTTPSListen         *string      `json:"https_listen,omitempty"`
	ID                  *int         `json:"id,omitempty"`
	Name                *string      `json:"name,omitempty"`
	NodeGroupID         *int         `json:"node_group_id,omitempty"`
	NodeGroupName       *interface{} `json:"node_group_name,omitempty"`
	PackageID           *int         `json:"package_id,omitempty"`
	PackageName         *string      `json:"package_name,omitempty"`
	Page404             *string      `json:"page_404,omitempty"`
	Page50x             *string      `json:"page_50x,omitempty"`
	ProxyCache          *string      `json:"proxy_cache,omitempty"`
	ProxyHTTPVersion    *string      `json:"proxy_http_version,omitempty"`
	ProxyTimeout        *string      `json:"proxy_timeout,omitempty"`
	Range               *int         `json:"range,omitempty"`
	RecordID            *string      `json:"record_id,omitempty"`
	RegionID            *int         `json:"region_id,omitempty"`
	RegionName          *string      `json:"region_name,omitempty"`
	ReqHeader           *string      `json:"req_header,omitempty"`
	RespHeader          *string      `json:"resp_header,omitempty"`
	SCnameDomain        *string      `json:"s.cname_domain,omitempty"`
	SCnameHostname      *string      `json:"s.cname_hostname,omitempty"`
	SCnameMode          *string      `json:"s.cname_mode,omitempty"`
	SiteState           *string      `json:"site_state,omitempty"`
	SpiderAllow         *string      `json:"spider_allow,omitempty"`
	State               *string      `json:"state,omitempty"`
	SyncState           *string      `json:"sync_state,omitempty"`
	TaskID              *int         `json:"task_id,omitempty"`
	Uid                 *int         `json:"uid,omitempty"`
	UpCnameDomain       *string      `json:"up_cname_domain,omitempty"`
	UpCnameHostname     *string      `json:"up_cname_hostname,omitempty"`
	UpdateAt            *string      `json:"update_at,omitempty"`
	UpdateAt2           *string      `json:"update_at2,omitempty"`
	UpsKeepalive        *int         `json:"ups_keepalive,omitempty"`
	UpsKeepaliveConn    *int         `json:"ups_keepalive_conn,omitempty"`
	UpsKeepaliveTimeout *int         `json:"ups_keepalive_timeout,omitempty"`
	URLRewrite          *string      `json:"url_rewrite,omitempty"`
	UserPackage         *int         `json:"user_package,omitempty"`
	Version             *int         `json:"version,omitempty"`
	WebsocketEnable     *int         `json:"websocket_enable,omitempty"`
	WhiteIP             *string      `json:"white_ip,omitempty"`
}

type HTTPSListen struct {
	Port              *string `json:"port,omitempty"`
	Cert              *string `json:"cert,omitempty"`
	Hsts              *int    `json:"hsts,omitempty"`
	OcspStapling      *int    `json:"ocsp_stapling,omitempty"`
	ProxySslProtocols *string `json:"proxy ssl protocols,omitempty"`
	ForceSslEnable    *int    `json:"force_ssl_enable,omitempty"`
	ForceSslPort      *string `json:"force_ssl_port,omitempty"`
}

type URLRewrite struct {
	Province       string `json:"province"`
	City           string `json:"city"`
	Code           string `json:"code"`
	AcceptLanguage string `json:"acceptLanguage"`
	Redirect       string `json:"redirect"`
	Isp            string `json:"isp"`
	Host           string `json:"host"`
	Asnumber       string `json:"asnumber"`
	Referer        string `json:"referer"`
	UserAgent      string `json:"userAgent"`
	CountryCode    string `json:"countryCode"`
	Match          string `json:"match"`
}

type Matcher struct {
	Item     string  `json:"item"`
	Operator Operate `json:"op"`
	Value    string  `json:"value"`
}

type ExactCcRule struct {
	Matcher []Matcher     `json:"matcher"`
	Filter  FilterRequest `json:"filter"`
}

type ExactCcRuleResponse struct {
	Matcher []Matcher      `json:"matcher"`
	Filter  FilterResponse `json:"filter"`
}

type FilterRequest struct {
	WithinSecond string          `json:"within_second,omitempty"`
	MaxChallenge string          `json:"max_challenge,omitempty"`
	MaxPerUri    string          `json:"max_per_uri,omitempty"`
	Type         string          `json:"type,omitempty"`
	Extra        json.RawMessage `json:"extra,omitempty"`
}

type FilterResponse struct {
	WithinSecond *int            `json:"within_second,omitempty"`
	MaxChallenge *int            `json:"max_challenge,omitempty"`
	MaxPerUri    *int            `json:"max_per_uri,omitempty"`
	Type         string          `json:"type,omitempty"`
	Extra        json.RawMessage `json:"extra,omitempty"`
}

// BackendItem represents a single backend server.
type BackendItem struct {
	Index  *int   `json:"index"`
	State  string `json:"state"`
	Addr   string `json:"addr"` // 回源 IP
	Weight int    `json:"weight"`
}

// CorsConfig represents CORS settings.
type CorsConfig struct {
	AllowOrigin      string `json:"allowOrigin"`
	AllowMethods     string `json:"allowMethods"`
	Enable           int    `json:"enable"`
	AllowHeaders     string `json:"allowHeaders"`
	MaxAge           string `json:"maxAge"`
	ExposeHeaders    string `json:"exposeHeaders"`
	AllowCredentials int    `json:"allowCredentials"`
}

// HealthCheckConfig represents health check settings.
type HealthCheckConfig struct {
	Enable     bool   `json:"enable"`
	Protocol   string `json:"protocol"`
	StatusCode string `json:"statusCode"`
	Interval   int    `json:"interval"`
	Host       string `json:"host"`
	Path       string `json:"path"`
}

// HotlinkConfig represents hotlink protection settings.
type HotlinkConfig struct {
	Domain     string `json:"domain"`
	Enable     int    `json:"enable"`
	AllowEmpty bool   `json:"allowEmpty"`
}

// HTTPListenConfig represents HTTP listening ports.
type HTTPListenConfig struct {
	Port string `json:"port"`
}

type AddCertificateRequest struct {
	ID        *int    `json:"id,omitempty"`
	Name      *string `json:"name,omitempty"`
	Des       *string `json:"des,omitempty"`
	Type      *string `json:"type,omitempty"`
	Dnsapi    *string `json:"dnsapi,omitempty"`
	Domain    *string `json:"domain,omitempty"`
	Key       *string `json:"key,omitempty"`
	Cert      *string `json:"cert,omitempty"`
	AutoRenew *int    `json:"auto_renew,omitempty"`
	Enable    *bool   `json:"enable,omitempty"`
}

type CertificateInfo struct {
	AutoRenew   *int    `json:"autoRenew"`
	Cert        *string `json:"cert"`
	CreateAt    *string `json:"createAt"`
	Des         *string `json:"des"`
	Dnsapi      *string `json:"dnsapi"`
	Domain      *string `json:"domain"`
	Enable      *int    `json:"enable"`
	ExpireTime  *string `json:"expireTime"`
	Id          *int    `json:"id"`
	IssueTaskId *string `json:"issueTaskId"`
	Key         *string `json:"key"`
	Name        *string `json:"name"`
	StartTime   *string `json:"startTime"`
	TaskId      *string `json:"taskId"`
	Type        *string `json:"type"`
	Uid         *int    `json:"uid"`
	UpdateAt    *string `json:"updateAt"`
	Version     *int    `json:"version"`
}
type CertificateListInfo struct {
	AutoRenew   int     `json:"autoRenew"`
	CreateAt2   *string `json:"createAt2"`
	Domain      *string `json:"domain"`
	Enable      int     `json:"enable"`
	ExpireTime2 *string `json:"expireTime2"`
	Id          *int    `json:"id"`
	IssueState  string  `json:"issueState"`
	Name        *string `json:"name"`
	RetryAt2    string  `json:"retryAt2"`
	StartTime   *string `json:"startTime"`
	SyncState   *string `json:"syncState"`
	TaskEnable  int     `json:"taskEnable"`
	TaskRet     string  `json:"taskRet"`
	Type        string  `json:"type"`
	Uid         int     `json:"uid"`
	UpdateAt    *string `json:"updateAt"`
	Username    string  `json:"username"`
}

type Acl struct {
	AclAction  Action      `json:"aclAction"`
	AclMatcher *AclMatcher `json:"aclMatcher"`
}

// AclMatcher ACL 规则接口如此定义，但是 extra_cc_rule 结构不一致
type AclMatcher struct {
	CountryIsoCode *MatcherRule `json:"country_iso_code,omitempty"`
	IP             *MatcherRule `json:"ip,omitempty"`
	Host           *MatcherRule `json:"host,omitempty"`
	AcceptLanguage *MatcherRule `json:"accept_language,omitempty"`
	UserAgent      *MatcherRule `json:"user_agent,omitempty"`
	Referer        *MatcherRule `json:"referer,omitempty"`
	ReqUri         *MatcherRule `json:"req_uri,omitempty"`
}

type AclInfo struct {
	CreateAt      *string `json:"createAt"`
	Data          string  `json:"data"`
	DefaultAction string  `json:"defaultAction"`
	Des           string  `json:"des"`
	Enable        int     `json:"enable"`
	Id            int     `json:"id"`
	Name          string  `json:"name"`
	TaskId        *string `json:"taskId"`
	Uid           int     `json:"uid"`
	UpdateAt      *string `json:"updateAt"`
	Version       int     `json:"version"`
}

type MatcherRule struct {
	Item     string  `json:"item"`
	Operator Operate `json:"operator"`
	Value    any     `json:"value"`
}

type AddAclRequest struct {
	Name          *string `json:"name"`
	Des           *string `json:"des"`
	DefaultAction *Action `json:"defaultAction"`
	Data          *[]Acl  `json:"data"`
}

type UserInfo struct {
	Balance      int    `json:"balance"`
	CertName     string `json:"certName"`
	CertNo       string `json:"certNo"`
	CertVerified int    `json:"certVerified"`
	CreateAt     string `json:"createAt"`
	Email        string `json:"email"`
	Id           int    `json:"id"`
	Name         string `json:"name"`
	Phone        string `json:"phone"`
	Qq           string `json:"qq"`
}

type PackageInfo struct {
	BackupNodeGroup   interface{} `json:"backupNodeGroup"`
	Bandwidth         string      `json:"bandwidth"`
	CnameDomain       int         `json:"cnameDomain"`
	CnameHostname     string      `json:"cnameHostname"`
	CnameMode         string      `json:"cnameMode"`
	Connection        int         `json:"connection"`
	CreateAt          interface{} `json:"createAt"`
	CustomCcRule      int         `json:"customCcRule"`
	Domain            int         `json:"domain"`
	EnableBackupGroup int         `json:"enableBackupGroup"`
	EnableIpv6        int         `json:"enableIpv6"`
	EndAt             interface{} `json:"endAt"`
	EndAt2            string      `json:"endAt2"`
	Http3             int         `json:"http3"`
	HttpPort          int         `json:"httpPort"`
	Id                int         `json:"id"`
	MainDomain        int         `json:"mainDomain"`
	MonthPrice        int         `json:"monthPrice"`
	Name              string      `json:"name"`
	NodeGroupId       int         `json:"nodeGroupId"`
	NodeGroupName     string      `json:"nodeGroupName"`
	OrginMonthPrice   int         `json:"orginMonthPrice"`
	OrginQuarterPrice int         `json:"orginQuarterPrice"`
	OrginYearPrice    int         `json:"orginYearPrice"`
	Package           int         `json:"package"`
	PackageName       string      `json:"packageName"`
	QuarterPrice      int         `json:"quarterPrice"`
	RecordId          string      `json:"recordId"`
	RegionId          int         `json:"regionId"`
	StartAt           interface{} `json:"startAt"`
	StartAt2          string      `json:"startAt2"`
	StreamPort        int         `json:"streamPort"`
	TaskId            int         `json:"taskId"`
	Traffic           int         `json:"traffic"`
	Uid               int         `json:"uid"`
	Websocket         int         `json:"websocket"`
	YearPrice         int         `json:"yearPrice"`
}
