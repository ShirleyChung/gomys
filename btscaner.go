package main

import (
	"bufio"
	"fmt"
	"math"
	"os"

	"tinygo.org/x/bluetooth"
)

var adapter = bluetooth.DefaultAdapter
var seenDevices = map[string]bluetooth.ScanResult{}
var scanning = false

func must(action string, err error) {
	if err != nil {
		panic("failed to " + action + ": " + err.Error())
	}
}

func describeRSSI(rssi int) string {
	// 假設發射端 1 公尺的參考值 (TxPower)
	const txPower = -59

	// 根據 RSSI 粗略估算距離（單位：公尺）
	distance := math.Pow(10, float64(txPower-rssi)/20)

	// 訊號強度文字描述
	strength := ""
	switch {
	case rssi >= -50:
		strength = "非常強"
	case rssi >= -60:
		strength = "強"
	case rssi >= -70:
		strength = "中等"
	case rssi >= -80:
		strength = "弱"
	default:
		strength = "非常弱"
	}

	return fmt.Sprintf("RSSI: %d dBm → 約 %.2f 公尺，訊號：%s", rssi, distance, strength)
}

func startScan() {
	err := adapter.Scan(func(a *bluetooth.Adapter, r bluetooth.ScanResult) {
		addr := r.Address.String()
		if _, ok := seenDevices[addr]; ok {
			return
		}
		seenDevices[addr] = r
		fmt.Printf("發現：%s [%s] %s\n", r.LocalName(), addr, describeRSSI(int(r.RSSI)))
	})
	must("start scan", err)
}

func btMenu() {
	fmt.Println("輸入 's' 開始掃描, 'x' 停止掃描, 'q' 離開")
	input := bufio.NewScanner(os.Stdin)

	for input.Scan() {
		cmd := input.Text()
		switch cmd {
		case "s":
			if scanning {
				fmt.Println("已經在掃描中...")
				continue
			}
			fmt.Println("開始掃描藍牙裝置...")
			scanning = true
			go startScan()
		case "x":
			if !scanning {
				fmt.Println("目前未在掃描")
				continue
			}
			fmt.Println("停止掃描(s:繼續掃描, q:離開)")
			adapter.StopScan()
			scanning = false
		case "q":
			fmt.Println("結束程式")
			return
		default:
			fmt.Println("未知指令，請輸入 s / x / q")
		}
	}
}
