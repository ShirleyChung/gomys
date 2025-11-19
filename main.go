package main

// 引入必要的套件
import (
	"fmt"           // 提供格式化輸出功能
	"gomys/comm"    // 專案的通訊模組
	"gomys/connect" // 專案的連線模組
	"gomys/items"   // 專案的資料模組

	"fyne.io/fyne/v2"           // Fyne UI 框架核心
	"fyne.io/fyne/v2/app"       // Fyne 應用程式功能
	"fyne.io/fyne/v2/container" // Fyne 容器元件
	"fyne.io/fyne/v2/widget"    // Fyne UI 元件
)

// UI 結構用於管理應用程式的 UI 狀態
type UI struct {
	app         fyne.App      // Fyne 應用程式實例
	statusLabel *widget.Label // 用於顯示狀態訊息的標籤
}

// updateStatus 方法用於更新 UI 上的狀態訊息
// 參數:
// - format: 格式化字串
// - args: 可變參數，用於格式化
func (ui *UI) updateStatus(format string, args ...interface{}) {
	// 發送系統通知
	fyne.CurrentApp().SendNotification(&fyne.Notification{
		Title:   "Status Update",
		Content: fmt.Sprintf(format, args...),
	})
}

// 主程式進入點
func main() {
	// 初始化 UI 結構
	ui := &UI{
		app: app.New(), // 建立新的 Fyne 應用程式實例
	}
	w := ui.app.NewWindow("Communicator UI") // 建立主視窗

	// 建立並設定 IP 輸入框
	ipEntry := widget.NewEntry()
	ipEntry.SetPlaceHolder("Enter IP address...")
	ipEntry.SetText("localhost")

	// 建立並設定埠號輸入框
	portEntry := widget.NewEntry()
	portEntry.SetPlaceHolder("Enter Port...")
	portEntry.SetText("12345")

	// 建立訊息輸入框
	messageEntry := widget.NewEntry()
	messageEntry.SetPlaceHolder("Enter message to send...")

	// 初始化狀態標籤
	ui.statusLabel = widget.NewLabel("Status: Idle")

	// 初始化並更新使用者資料
	pp := items.Person{Name: "irin"}
	pp.Init()
	pp.Age = pp.Age + 1
	defer items.SavePerson(&pp) // 程式結束時儲存資料

	// 建立顯示使用者資訊的標籤
	personInfo := widget.NewLabel(fmt.Sprintf("%s's age is %d", pp.Name, pp.Age))

	// 用於儲存 TCP 連線實例
	var tcpComm *comm.TCPCommunicator

	// 建立連線按鈕
	connectBtn := widget.NewButton("Connect", func() {
		go func() { // 使用 goroutine 避免阻塞 UI
			ui.updateStatus("Status: Connecting...")

			// 建立 TCP 連線
			tcpComm = comm.NewTCPCommunicator(fmt.Sprintf("%s:%s", ipEntry.Text, portEntry.Text))

			// 設定接收訊息的處理函式
			tcpComm.OnReceive(func(data []byte) {
				ui.updateStatus("收到資料: %s", string(data))
			})

			// 嘗試建立連線
			if err := tcpComm.Connect(); err != nil {
				ui.updateStatus("連線失敗: %v", err)
				tcpComm = nil
				return
			}

			ui.updateStatus("已連線")
		}()
	})

	// 建立發送按鈕
	sendBtn := widget.NewButton("Send", func() {
		if tcpComm == nil {
			ui.updateStatus("尚未連線")
			return
		}

		message := messageEntry.Text
		if message == "" {
			ui.updateStatus("訊息不能為空")
			return
		}

		messageEntry.SetText("") // 先清空輸入框（在主執行緒）

		go func() {
			if err := tcpComm.Send([]byte(message + "\n")); err != nil {
				ui.updateStatus("發送失敗: %v", err)
			} else {
				ui.updateStatus("已發送: %s", message)
			}
		}()
	})

	// 建立伺服器按鈕
	serverBtn := widget.NewButton("Start Server", func() {
		go func() { // 使用 goroutine 避免阻塞 UI
			port := 12345
			ui.updateStatus("Running server @ %d", port)

			// 啟動伺服器
			if err := connect.RunServer(port); err != nil {
				ui.updateStatus("Server error: %v", err)
			}
		}()
	})

	// 設定視窗內容，使用垂直排列的容器
	w.SetContent(container.NewVBox(
		personInfo,
		widget.NewLabel("IP:"), ipEntry,
		widget.NewLabel("Port:"), portEntry,
		connectBtn,
		widget.NewLabel("Message:"), messageEntry,
		sendBtn,
		serverBtn,
		ui.statusLabel,
	))

	// 設定視窗大小
	w.Resize(fyne.NewSize(300, 350))

	// 顯示視窗並執行應用程式
	// 此函式會阻塞直到視窗關閉
	w.ShowAndRun()
}
