package comm

type EventType int

const (
	EventLinkReady EventType = iota
	EventLinkFail
	EventLinkBroken
	EventReceiveReady
)

type Event struct {
	Type EventType
	Data []byte
	Err  error
}

type Communicator interface {
	Connect() error
	Close() error
	Send([]byte) error
	ApplySetting(map[string]interface{}) error
	OnEvent(func(Event))
	OnReceive(func([]byte))
}
