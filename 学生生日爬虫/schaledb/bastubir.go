package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type bastuInfo struct {
	Name     string
	Age      string
	Birthday string
}

func main() {
	url := "https://schaledb.com/data/cn/students.min.json"

	client := http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println("Error creating request:", err)
		return
	}

	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error making request:", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading response body:", err)
		return
	}

	var bastuinfos map[string]map[string]interface{}

	json.Unmarshal(body, &bastuinfos)

	var bastuInfoList []bastuInfo

	// 用于快速查找重复名字
	nameSet := make(map[string]bool)

	for _, value := range bastuinfos {
		var student bastuInfo
		student.Name = value["PersonalName"].(string)
		student.Age = value["CharacterAge"].(string)
		student.Birthday = value["Birthday"].(string)

		// 去重：如果名字已存在则跳过
		if nameSet[student.Name] {
			continue
		}
		nameSet[student.Name] = true
		bastuInfoList = append(bastuInfoList, student)
	}

	fmt.Println("去重后学生总数:", len(bastuInfoList))

	fmt.Println(bastuInfoList)

	data, err := json.Marshal(bastuInfoList)
	if err != nil {
		fmt.Println("Error marshaling JSON:", err)
		return
	}

	err = os.WriteFile("ba_stu_infos.json", []byte(data), 0644)
	if err != nil {
		fmt.Println("Error writing to file:", err)
		return
	}

}
