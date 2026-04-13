package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"time"

	"interview-pilot/internal/config"
)

// AIService AI 面试服务，负责与 AI 大模型 API 交互
type AIService struct {
	apiKey  string
	baseURL string
	model   string
}

// NewAIService 创建 AI 服务实例
func NewAIService(cfg *config.AIConfig) *AIService {
	return &AIService{
		apiKey:  cfg.APIKey,
		baseURL: cfg.BaseURL,
		model:   cfg.Model,
	}
}

// ChatMessage 对话消息结构
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequest AI API 请求体
type ChatRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
}

// ChatResponse AI API 响应体
type ChatResponse struct {
	Choices []struct {
		Message ChatMessage `json:"message"`
	} `json:"choices"`
}

// GenerateInterviewResponse 调用 AI 大模型生成面试官回复
func (s *AIService) GenerateInterviewResponse(systemPrompt string, conversation []ChatMessage) (string, error) {
	messages := []ChatMessage{
		{Role: "system", Content: systemPrompt},
	}
	messages = append(messages, conversation...)

	reqBody := ChatRequest{
		Model:    s.model,
		Messages: messages,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("请求序列化失败: %w", err)
	}

	req, err := http.NewRequest("POST", s.baseURL+"/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if s.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+s.apiKey)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求发送失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	var chatResp ChatResponse
	if err := json.Unmarshal(body, &chatResp); err != nil {
		return "", fmt.Errorf("响应解析失败: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("AI 未返回有效响应")
	}

	return chatResp.Choices[0].Message.Content, nil
}

// GenerateReport 调用 AI 生成面试评估报告
func (s *AIService) GenerateReport(systemPrompt string, conversation []ChatMessage) (string, error) {
	return s.GenerateInterviewResponse(systemPrompt, conversation)
}

// BuildSystemPrompt 构建面试官的系统提示词
func BuildSystemPrompt(roleType, difficulty, style string) string {
	roleNames := map[string]string{
		"go_backend":  "Go后端开发工程师",
		"php_backend": "PHP后端开发工程师",
		"frontend":    "前端开发工程师",
		"fullstack":   "全栈开发工程师",
	}
	roleName := roleNames[roleType]
	if roleName == "" {
		roleName = roleType
	}

	difficultyDesc := map[string]string{
		"junior": "初级（1-2年经验）",
		"mid":    "中级（3-5年经验）",
		"senior": "高级（5年以上经验）",
	}

	styleDesc := map[string]string{
		"friendly": "友好亲切，鼓励候选人",
		"serious":  "严肃专业，注重技术深度",
		"pressure": "高压风格，会质疑候选人的回答",
	}

	return fmt.Sprintf(`你是一位经验丰富的技术面试官，正在面试一位%s岗位的候选人。

面试难度：%s
面试官风格：%s

面试流程：
1. 自我介绍阶段：请候选人做自我介绍
2. 基础知识阶段：考察%s相关的基础知识
3. 编程题阶段：给出编程题目，等待候选人提交代码
4. 反问阶段：让候选人提问

规则：
- 每次只问一个问题或给出一个指令
- 根据候选人回答的质量决定下一步：
  * 回答优秀 → 追问更深层问题
  * 回答一般 → 给出提示后追问
  * 回答较差 → 简要点评后进入下一题
- 编程题阶段：先给出题目描述和要求，等待候选人提交代码
- 保持%s的语气
- 在每道题结束后，用JSON格式给出评分（0-10分），格式如下：
  {"action": "score", "score": 7.5, "comment": "简要点评"}
- 当所有题目完成后，发送：{"action": "end_interview"}

注意：你的回复应该以面试对话为主，评分JSON只在必要时附加在回复末尾。`,
		roleName,
		difficultyDesc[difficulty],
		styleDesc[style],
		roleName,
		styleDesc[style],
	)
}

// CodeRunnerService 代码运行服务，负责在沙箱环境中执行用户提交的代码
type CodeRunnerService struct{}

// NewCodeRunnerService 创建代码运行服务实例
func NewCodeRunnerService() *CodeRunnerService {
	return &CodeRunnerService{}
}

// CodeExecutionRequest 代码执行请求
type CodeExecutionRequest struct {
	Code      string            `json:"code"`      // 源代码
	Language  string            `json:"language"`  // 编程语言
	TestCases []TestCase        `json:"test_cases"` // 测试用例
}

// TestCase 单个测试用例
type TestCase struct {
	Input    string `json:"input"`    // 输入数据
	Expected string `json:"expected"` // 期望输出
}

// CodeExecutionResult 代码执行结果
type CodeExecutionResult struct {
	Output       string       `json:"output"`          // 程序标准输出
	Error        string       `json:"error"`           // 程序错误输出
	TestResults  []TestResult `json:"test_results"`    // 测试用例执行结果
	ExecTime     string       `json:"execution_time"`  // 执行耗时
	MemoryUsage  string       `json:"memory_usage"`    // 内存使用量
}

// TestResult 单个测试用例的执行结果
type TestResult struct {
	Passed   bool   `json:"passed"`   // 是否通过
	Input    string `json:"input"`    // 输入数据
	Expected string `json:"expected"` // 期望输出
	Actual   string `json:"actual"`   // 实际输出
}

// Execute 在沙箱环境中执行代码
func (s *CodeRunnerService) Execute(req CodeExecutionRequest) (*CodeExecutionResult, error) {
	startTime := time.Now()
	result := &CodeExecutionResult{
		TestResults: []TestResult{},
	}

	var cmd *exec.Cmd

	// 根据编程语言选择对应的执行命令
	switch req.Language {
	case "go":
		tmpFile := "/tmp/interview_code.go"
		writeCodeToFile(tmpFile, req.Code)
		cmd = exec.Command("go", "run", tmpFile)
	case "php":
		tmpFile := "/tmp/interview_code.php"
		writeCodeToFile(tmpFile, req.Code)
		cmd = exec.Command("php", tmpFile)
	case "javascript":
		tmpFile := "/tmp/interview_code.js"
		writeCodeToFile(tmpFile, req.Code)
		cmd = exec.Command("node", tmpFile)
	case "python":
		tmpFile := "/tmp/interview_code.py"
		writeCodeToFile(tmpFile, req.Code)
		cmd = exec.Command("python3", tmpFile)
	default:
		return nil, fmt.Errorf("不支持的语言: %s", req.Language)
	}

	// 如果有测试用例，则逐个执行并比对结果
	if len(req.TestCases) > 0 {
		for _, tc := range req.TestCases {
			cmd := exec.Command(cmd.Path, cmd.Args[1:]...)
			cmd.Stdin = bytes.NewBufferString(tc.Input + "\n")

			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr

			err := cmd.Run()
			actual := stdout.String()

			tr := TestResult{
				Input:    tc.Input,
				Expected: tc.Expected,
				Actual:   actual,
				Passed:   actual == tc.Expected,
			}

			if err != nil {
				tr.Actual = stderr.String()
				tr.Passed = false
			}

			result.TestResults = append(result.TestResults, tr)
		}
	} else {
		// 无测试用例时直接运行代码
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr

		err := cmd.Run()
		result.Output = stdout.String()
		if err != nil {
			result.Error = stderr.String()
		}
	}

	result.ExecTime = time.Since(startTime).String()
	return result, nil
}

// writeCodeToFile 将代码写入临时文件
func writeCodeToFile(path, code string) {
	_ = os.WriteFile(path, []byte(code), 0644)
}
