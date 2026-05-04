package internal

const (
	HttpRequestPrefix = "https://api.cdnetworks.com"
	Https             = "https"
	HttpRequestDomain = "api.cdnetworks.com"
	ApplicationJson   = "application/json"
	TypeTerraform     = "terraform"
	HeadSignAccessKey = "x-cnc-accessKey"
	HeadSignTimeStamp = "x-cnc-timestamp"
	HeadSignAlgorithm = "CNC-HMAC-SHA256"
	XCncAuthMethod    = "x-cnc-auth-method"
	Authorization     = "Authorization"
	ContentType       = "Content-Type"
	AKSK              = "AKSK"
	ACCEPT            = "Accept"
	ApiType           = "x-cnc-api-type"
	ServiceType       = "serviceType"
)

var Version = "1.0.0"
var requestId = "x-cnc-request-id"
var location = "location"
