package items

import (
	"encoding/json"
	"fmt"
	"os"
)

// Person 的一些屬性
type Person struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Exp   int    `json:"exp"`
	Level int    `json:"level"`
	Sex   int    `json:"sex"`
}

// 從json檔案讀取 Person 的資料
func (p *Person) Init() {
	data, err := os.ReadFile(p.Name)
	if err != nil {
		fmt.Println("open file error")
		p.Age = 0
		p.Exp = 10
		p.Level = 1
		p.Sex = 1
	} else {
		// 假設 data 是 JSON 格式，將其轉成 Person 結構
		err := json.Unmarshal(data, p)
		if err != nil {
			fmt.Println("unmarshal error:", err)
			p.Age = 0
			p.Exp = 10
			p.Level = 1
			p.Sex = 1
		}
	}
}

// 將 Person 的資料存成 json 檔案
func SavePerson(pp *Person) {
	data, err := json.Marshal(pp)
	if err != nil {
		fmt.Println("marshal error:", err)
		return
	}
	err = os.WriteFile(pp.Name, data, 0644)
	if err != nil {
		fmt.Println("write file error:", err)
	}
}
