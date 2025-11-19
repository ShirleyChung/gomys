package connect

import (
	"bufio"
	"fmt"
	"net"
)

var clients = make(map[net.Conn]bool)
var messages = make(chan string)

func RunServer(port int) error {
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return fmt.Errorf("啟動伺服器失敗: %v", err)
	}
	defer ln.Close()

	fmt.Printf("Server started on port %d\n", port)

	// 廣播訊息的 goroutine
	go broadcast()

	for {
		conn, err := ln.Accept()
		if err != nil {
			return fmt.Errorf("接受連線失敗: %v", err)
		}
		clients[conn] = true
		fmt.Println("New client connected:", conn.RemoteAddr())

		go handleIncomeConnection(conn)
	}
}

func handleIncomeConnection(conn net.Conn) {
	defer func() {
		conn.Close()
		delete(clients, conn)
	}()

	reader := bufio.NewScanner(conn)
	for reader.Scan() {
		msg := fmt.Sprintf("[%v] %s", conn.RemoteAddr(), reader.Text())
		messages <- msg
	}
}

func broadcast() {
	for {
		msg := <-messages
		fmt.Println("Broadcasting:", msg)
		for client := range clients {
			fmt.Fprintln(client, msg)
		}
	}
}
