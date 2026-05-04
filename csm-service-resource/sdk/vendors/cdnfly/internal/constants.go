package internal

const (
	HttpRequestPrefix = "http://47.243.247.89:88"
	Https             = "https"
	HttpRequestDomain = "47.243.247.89:88"
	ApplicationJson   = "application/json"
	ContentType       = "Content-Type"
	ACCEPT            = "Accept"
	ApiKey            = "api-key"
	ApiSecret         = "api-secret"
)

type Action string
type Operate string

const (
	EQ         Operate = "="
	NEQ        Operate = "!="
	Contains   Operate = "contains"
	UnContains Operate = "!contains"
	AC         Operate = "AC"
	NAC        Operate = "!AC"
	Allow      Action  = "allow"
	Reject     Action  = "reject"
)
