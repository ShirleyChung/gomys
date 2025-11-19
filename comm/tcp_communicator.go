package comm

import (
	"bufio"
	"fmt"
	"net"
)

type TCPCommunicator struct {
	addr      string
	conn      net.Conn
	eventCb   func(Event)
	receiveCb func([]byte)
}

func NewTCPCommunicator(addr string) *TCPCommunicator {
	return &TCPCommunicator{addr: addr}
}

func (t *TCPCommunicator) Connect() error {
	conn, err := net.Dial("tcp", t.addr)
	if err != nil {
		if t.eventCb != nil {
			t.eventCb(Event{Type: EventLinkFail, Err: err})
		}
		return err
	}

	t.conn = conn
	if t.eventCb != nil {
		t.eventCb(Event{Type: EventLinkReady})
	}

	go t.listen() // 啟動接收執行緒
	return nil
}

func (t *TCPCommunicator) listen() {
	reader := bufio.NewReader(t.conn)
	for {
		data, err := reader.ReadBytes('\n')
		if err != nil {
			if t.eventCb != nil {
				t.eventCb(Event{Type: EventLinkBroken, Err: err})
			}
			return
		}

		// 通知 OnReceive
		if t.receiveCb != nil {
			t.receiveCb(data)
		}

		// 通知 EventReceiveReady
		if t.eventCb != nil {
			t.eventCb(Event{Type: EventReceiveReady, Data: data})
		}
	}
}

func (t *TCPCommunicator) Send(data []byte) error {
	if t.conn == nil {
		return fmt.Errorf("connection not ready")
	}
	_, err := t.conn.Write(data)
	return err
}

func (t *TCPCommunicator) Close() error {
	if t.conn != nil {
		return t.conn.Close()
	}
	return nil
}

func (t *TCPCommunicator) ApplySetting(cfg map[string]interface{}) error {
	// 可以用來設定超時、重試、編碼等
	return nil
}

func (t *TCPCommunicator) OnEvent(cb func(Event)) {
	t.eventCb = cb
}

func (t *TCPCommunicator) OnReceive(cb func([]byte)) {
	t.receiveCb = cb
}
