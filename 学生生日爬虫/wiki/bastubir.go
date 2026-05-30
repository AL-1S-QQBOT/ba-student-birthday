package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type TreeNode struct {
	Name      string     `json:"name"`
	ContentID int        `json:"content_id"`
	Child     []TreeNode `json:"child"`
}

type APIResponse struct {
	Data []TreeNode `json:"data"`
}

type ContentDetail struct {
	Data struct {
		ContentCDN string `json:"content_cdn"`
	} `json:"data"`
}

type StudentData struct {
	Content string `json:"content"`
}

var headers = map[string]string{
	"Game-Alias":         "ba",
	"Origin":             "https://www.gamekee.com",
	"Referer":            "https://www.gamekee.com/",
	"User-Agent":         "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/148.0.0.0 Safari/537.36 Edg/148.0.0.0",
	"Accept":             "application/json, text/plain, */*",
	"Accept-Language":    "zh-CN,zh;q=0.9,en;q=0.8",
	"Sec-CH-UA":          "\"Chromium\";v=\"148\", \"Microsoft Edge\";v=\"148\", \"Not/A)Brand\";v=\"99\"",
	"Sec-CH-UA-Mobile":   "?0",
	"Sec-CH-UA-Platform": "\"Windows\"",
	"Sec-Fetch-Dest":     "empty",
	"Sec-Fetch-Mode":     "cors",
	"Sec-Fetch-Site":     "same-site",
	"Priority":           "u=1, i",
	"Cookie":             "wk_uuid=dec65dd4-b56a-46fa-b9df-b41c6b22d03e; _ga=GA1.1.1484824820.1776000263; viewport_height=732; wikiTheme=light; _c_WBKFRo=uhZADd3dh4qUUahHhbh2Pl3124Tb73KQRdiq3MJH; Hm_lvt_4e86461ca95817a955a0fd34fef28c67=1776579050,1776669128,1778484447,1778500494; HMACCOUNT=E02F7FD111A7340D; __qc_wId=402; ba_server_id=15; viewport_width=866; Hm_lpvt_4e86461ca95817a955a0fd34fef28c67=1778508662; _ga_4M9R3LQQS5=GS2.1.s1778508660$o8$g1$t1778508662$j58$l0$h0",
}

func httpGet(url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

func getStudentContentID() ([]map[string]int, error) {
	url := "https://www.gamekee.com/v1/entry/treesByPid?pid=23941"

	body, err := httpGet(url)
	if err != nil {
		return nil, err
	}

	var response APIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	studentContentID := make([]map[string]int, 0)
	for _, student := range response.Data[0].Child {
		entry := make(map[string]int)
		entry[student.Name] = student.ContentID
		studentContentID = append(studentContentID, entry)
	}

	return studentContentID, nil
}

func getStudentInfo(url string) (map[string]string, error) {
	body, err := httpGet(url)
	if err != nil {
		return nil, err
	}

	var detail ContentDetail
	if err := json.Unmarshal(body, &detail); err != nil {
		return nil, err
	}

	cdnURL := "https:" + detail.Data.ContentCDN
	cdnBody, err := httpGet(cdnURL)
	if err != nil {
		return nil, err
	}

	var studentData StudentData
	if err := json.Unmarshal(cdnBody, &studentData); err != nil {
		return nil, err
	}

	var content map[string]interface{}
	if err := json.Unmarshal([]byte(studentData.Content), &content); err != nil {
		return nil, err
	}

	baseData := content["baseData"].([]interface{})
	stuDict := make(map[string]string)

	labels := []string{"全名", "繁中译名", "简中译名", "年龄", "生日", "身高", "兴趣爱好", "画师", "回忆大厅解锁等级", "MomoTalk状态消息", "个人简介"}

	for _, rowInterface := range baseData {
		row := rowInterface.([]interface{})
		for i, cellInterface := range row {
			cell := cellInterface.(map[string]interface{})
			if cell["isGlobal"] == true && i+1 < len(row) {
				label := fmt.Sprintf("%v", cell["value"])
				value := row[i+1].(map[string]interface{})["value"]
				var valueStr string
				if value != nil {
					switch v := value.(type) {
					case string:
						valueStr = v
					case float64:
						valueStr = fmt.Sprintf("%v", v)
					case int:
						valueStr = fmt.Sprintf("%d", v)
					default:
						valueStr = fmt.Sprintf("%v", v)
					}
				}

				for _, l := range labels {
					if label == l {
						stuDict[label] = valueStr
						break
					}
				}
			}
		}
	}

	return stuDict, nil
}

func getStudentInfoWithRetry(url string) (map[string]string, error) {
	var lastErr error
	for retry := 0; retry < 3; retry++ {
		if retry > 0 {
			fmt.Printf("重试第 %d 次: %s\n", retry, url)
			time.Sleep(15 * time.Second)
		}

		stuDict, err := getStudentInfo(url)
		if err == nil {
			return stuDict, nil
		}
		lastErr = err
		fmt.Printf("获取失败: %v\n", err)
	}
	return nil, lastErr
}

func worker(id int, jobs <-chan int, results chan<- map[string]string, wg *sync.WaitGroup) {
	defer wg.Done()

	for studentContentID := range jobs {
		url := fmt.Sprintf("https://www.gamekee.com/v1/content/detail/%d", studentContentID)
		fmt.Printf("Worker%d: 开始获取 content_id:%d\n", id, studentContentID)

		stuDict, err := getStudentInfoWithRetry(url)
		if err != nil {
			fmt.Printf("Worker%d: 获取 content_id:%d 失败: %v\n", id, studentContentID, err)
			stuDict = map[string]string{"_error": fmt.Sprintf("%v", err)}
		} else {
			fmt.Printf("Worker%d: 成功获取 content_id:%d\n", id, studentContentID)
		}
		results <- stuDict
	}
}

func getStudentContentCDNAndInfo(result []map[string]int) []map[string]string {
	const numWorkers = 5 // 同时运行5个协程

	jobs := make(chan int, len(result))
	results := make(chan map[string]string, len(result))

	var wg sync.WaitGroup

	// 启动 workers
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go worker(w, jobs, results, &wg)
	}

	// 发送任务
	for _, item := range result {
		for _, contentID := range item {
			jobs <- contentID
		}
	}
	close(jobs)

	// 等待所有 worker 完成
	go func() {
		wg.Wait()
		close(results)
	}()

	// 收集结果
	studentInfos := make([]map[string]string, 0, len(result))
	for stuDict := range results {
		studentInfos = append(studentInfos, stuDict)
	}

	return studentInfos
}

// cleanStudentData 清理学生数据：
//  1. 删除简中译名带括号（中文或英文括号）的条目
//  2. 年龄字段不以"岁"结尾的，加上"岁"
func cleanStudentData(studentInfos []map[string]string) []map[string]string {
	cleaned := make([]map[string]string, 0, len(studentInfos))
	for _, stu := range studentInfos {
		name := stu["简中译名"]
		// 跳过简中译名包含括号的条目
		if containsAny(name, "(", ")", "（", "）") {
			continue
		}
		// 年龄字段不以"岁"结尾则补上
		if age, ok := stu["年龄"]; ok && age != "" && !strings.HasSuffix(age, "岁") {
			stu["年龄"] = age + "岁"
		}
		cleaned = append(cleaned, stu)
	}
	return cleaned
}

// containsAny 判断 s 是否包含 chars 中的任意一个字符
func containsAny(s string, chars ...string) bool {
	for _, c := range chars {
		if strings.Contains(s, c) {
			return true
		}
	}
	return false
}

func saveToJSONFile(studentInfos []map[string]string, filename string) error {
	data, err := json.MarshalIndent(studentInfos, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, []byte(data), 0644)
}

func main() {
	studentContentIDs, err := getStudentContentID()
	if err != nil {
		fmt.Printf("获取学生ContentID失败: %v\n", err)
		return
	}
	fmt.Printf("共找到 %d 个学生\n", len(studentContentIDs))

	studentInfos := getStudentContentCDNAndInfo(studentContentIDs)

	// 清理数据：删除简中译名带括号的条目，补全年龄字段
	studentInfos = cleanStudentData(studentInfos)

	if err := saveToJSONFile(studentInfos, "ba_stu_infos.json"); err != nil {
		fmt.Printf("保存文件失败: %v\n", err)
		return
	}

	fmt.Println("完成！共获取", len(studentInfos), "个学生信息")
}
