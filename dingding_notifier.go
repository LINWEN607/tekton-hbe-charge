package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type MarkdownMessage struct {
	MsgType    string `json:"msgtype"`
	Markdown   struct {
		Title string `json:"title"`
		Text  string `json:"text"`
	} `json:"markdown"`
	At struct {
		AtMobiles []string `json:"atMobiles"`
		IsAtAll   bool     `json:"isAtAll"`
	} `json:"at"`
}

func main() {
	// 获取环境变量
	webhookURL := os.Getenv("WEBHOOK_URL")
	secretToken := os.Getenv("SECRET_TOKEN")

	if webhookURL == "" || secretToken == "" {
		panic("Missing required environment variables: WEBHOOK_URL and SECRET_TOKEN")
	}

	// 从环境变量读取所有参数
	params := map[string]string{
		"status":          os.Getenv("STATUS"),
		"project-name":    os.Getenv("PROJECT_NAME"),
		"job-name":        os.Getenv("JOB_NAME"),
		"apps-to-build":   os.Getenv("APPS_TO_BUILD"),
		"commit-id":       os.Getenv("COMMIT_ID"),
		"commit-message":  os.Getenv("COMMIT_MESSAGE"),
		"commit-author":   os.Getenv("COMMIT_AUTHOR"),
		"duration":        os.Getenv("DURATION"),
		"build-user":      os.Getenv("BUILD_USER"),
	}

	// 检查必填参数是否存在
	if params["status"] == "" {
		panic("Missing required parameter: STATUS")
	}

	// 构造消息内容
	message := buildMessage(params)
	phoneNumbers := map[string]string{
		"lins":     "13612373427",
		"dlcios":   "13048932770",
		"wangwu":   "13700137000",
		"linwen":   "18888888888",
	}
	phoneNumber, exists := phoneNumbers[params["commit-author"]]

	// 生成签名并发送请求
	timestamp := time.Now().UnixNano() / 1e6 // 13位毫秒时间戳
	signature := generateSignature(timestamp, secretToken)

	// 构造带签名的Webhook URL
	webhookURLWithSign := fmt.Sprintf("%s&timestamp=%d&sign=%s", webhookURL, timestamp, url.QueryEscape(signature))

	// 发送请求
	sendMessage(webhookURLWithSign, message, phoneNumber)
}

// 构造Markdown消息内容
func buildMessage(params map[string]string) MarkdownMessage {
	status := params["status"]
	projectName := params["project-name"]
	jobName := params["job-name"]
	appsToBuild := params["apps-to-build"]
	commitID := params["commit-id"]
	commitMessage := params["commit-message"]
	commitAuthor := params["commit-author"]
	duration := params["duration"]
	buildUser := params["build-user"]
	timestamp := time.Now().Format("2006-01-02 15:04:05")

	var title, statusText, messageContent string

	switch status {
	case "Succeeded":
		title = "构建成功通知"
		statusText = "构建成功"
		messageContent = fmt.Sprintf("### %s\n\n- **项目名称**：%s\n- **任务名称**：%s\n- **构建服务**：%s\n- **任务状态**：%s\n- **任务持续时间**：%s\n- **Commit ID**：%s\n- **Commit 信息**：%s\n- **修改人**：%s\n\n> 构建时间：%s\n> 构建人：%s\n\n**操作建议**：\n- 可到对应项目分支的环境测试验证功能。（/data/backup/hbe-charge/服务名称）此路径备份此前三个版本的编译文件，可按时间戳区分",
			statusText, projectName, jobName, appsToBuild, statusText, duration, commitID, commitMessage, commitAuthor, timestamp, buildUser)
	case "Failed":
		title = "构建失败通知"
		statusText = "构建失败"
		messageContent = fmt.Sprintf("### %s\n\n- **项目名称**：%s\n- **任务名称**：%s\n- **构建服务**：%s\n- **任务状态**：%s\n- **任务持续时间**：%s\n- **Commit ID**：%s\n- **Commit 信息**：%s\n- **修改人**：%s\n\n> 构建时间：%s\n> 构建人：%s\n\n**操作建议**：\n- 请联系林文进行排查",
			statusText, projectName, jobName, appsToBuild, statusText, duration, commitID, commitMessage, commitAuthor, timestamp, buildUser)
	case "Cancelled":
		title = "构建取消通知"
		statusText = "构建取消"
		messageContent = fmt.Sprintf("### %s\n\n- **项目名称**：%s\n- **任务名称**：%s\n- **构建服务**：%s\n- **任务状态**：%s\n- **任务持续时间**：%s\n- **Commit ID**：%s\n- **Commit 信息**：%s\n- **修改人**：%s\n\n> 构建时间：%s\n> 构建人：%s\n\n**操作建议**：\n- 请确认是否是人为中止或交互式中止（生产环境上线前期部署阶段需交互式确认）",
			statusText, projectName, jobName, appsToBuild, statusText, duration, commitID, commitMessage, commitAuthor, timestamp, buildUser)
	default:
		title = "构建通知"
		statusText = fmt.Sprintf("构建状态: %s", status)
		messageContent = fmt.Sprintf("### %s\n\n- **项目名称**：%s\n- **任务名称**：%s\n- **构建服务**：%s\n- **任务状态**：%s\n- **任务持续时间**：%s\n- **Commit ID**：%s\n- **Commit 信息**：%s\n- **修改人**：%s\n\n> 构建时间：%s\n> 构建人：%s\n\n**操作建议**：\n- 未知状态，请联系系统管理员",
			statusText, projectName, jobName, appsToBuild, statusText, duration, commitID, commitMessage, commitAuthor, timestamp, buildUser)
	}

	return MarkdownMessage{
		MsgType: "markdown",
		Markdown: struct {
			Title string "json:\"title\""
			Text  string "json:\"text\""
		}{Title: title, Text: messageContent},
		At: struct {
			AtMobiles []string "json:\"atMobiles\""
			IsAtAll   bool     "json:\"isAtAll\""
		}{AtMobiles: []string{}, IsAtAll: false},
	}
}

// 生成签名
func generateSignature(timestamp int64, secret string) string {
	stringToSign := fmt.Sprintf("%d\n%s", timestamp, secret)
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(stringToSign))
	signature := base64.StdEncoding.EncodeToString(h.Sum(nil))
	// URL编码
	encodedSignature := url.QueryEscape(signature)
	return encodedSignature
}

// 发送消息
func sendMessage(webhookURL string, message MarkdownMessage, phoneNumber string) {
	if phoneNumber != "" {
		message.At.AtMobiles = append(message.At.AtMobiles, phoneNumber)
		message.At.IsAtAll = false
	} else {
		message.At.IsAtAll = false
	}

	jsonData, _ := json.Marshal(message)

	resp, err := http.Post(webhookURL, "application/json", strings.NewReader(string(jsonData)))
	if err != nil {
		panic(fmt.Sprintf("Failed to send message: %v", err))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		panic(fmt.Sprintf("Failed to send message, status code: %d", resp.StatusCode))
	}
}