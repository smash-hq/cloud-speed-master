package enums

type WebsocketMessageType string

const (
	InternalMessage WebsocketMessageType = "internal_message"
	ExternalMessage WebsocketMessageType = "external_message"

	OperateMessage WebsocketMessageType = "operate_message"
)
