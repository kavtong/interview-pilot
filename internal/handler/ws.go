package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"interview-pilot/internal/model"
	"interview-pilot/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// WebSocket 升级器，允许所有来源（演示用途）
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// WSMessage WebSocket 消息结构
type WSMessage struct {
	Type      string                 `json:"type"`      // 消息类型
	Data      map[string]interface{} `json:"data"`      // 消息数据
	Timestamp int64                  `json:"timestamp"` // 时间戳
}

// InterviewRoom 面试房间，管理单个面试会话的 WebSocket 连接
type InterviewRoom struct {
	InterviewID   uint                      // 面试ID
	UserID        uint                      // 用户ID
	Conn          *websocket.Conn           // WebSocket 连接
	InterviewSvc  *service.InterviewService // 面试服务
	AISvc         *service.AIService        // AI 服务
	Conversation  []service.ChatMessage     // 对话历史
	Phase         string                    // 当前面试阶段
	QuestionIdx   int                       // 当前题目索引
	Questions     []model.InterviewQuestion // 面试题目列表
	Mu            sync.Mutex                // 并发锁
	Done          chan struct{}             // 结束信号通道
}

// WebSocketHandler WebSocket 处理器，管理所有面试房间
type WebSocketHandler struct {
	rooms   map[uint]*InterviewRoom // 面试房间映射
	roomsMu sync.RWMutex            // 房间映射读写锁
	aiSvc   *service.AIService      // AI 服务
}

// NewWebSocketHandler 创建 WebSocket 处理器实例
func NewWebSocketHandler(aiSvc *service.AIService) *WebSocketHandler {
	return &WebSocketHandler{
		rooms: make(map[uint]*InterviewRoom),
		aiSvc: aiSvc,
	}
}

// HandleWebSocket 处理 WebSocket 连接请求
func (h *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	interviewID, err := parseUint(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "无效的面试ID"})
		return
	}

	userID := c.GetUint("user_id")

	// 查找面试记录
	interviewSvc := service.NewInterviewService()
	interview, err := interviewSvc.GetByID(interviewID)
	if err != nil {
		c.JSON(404, gin.H{"error": "面试不存在"})
		return
	}

	// 验证面试归属权
	if interview.UserID != userID {
		c.JSON(403, gin.H{"error": "无权访问此面试"})
		return
	}

	// 将 HTTP 连接升级为 WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket 升级失败: %v", err)
		return
	}

	// 启动面试
	interviewSvc.Start(interviewID)

	// 加载面试题目
	questions, err := interviewSvc.GetInterviewQuestions(interviewID)
	if err != nil {
		conn.WriteJSON(WSMessage{Type: "error", Data: map[string]interface{}{"message": "加载题目失败"}, Timestamp: time.Now().Unix()})
		conn.Close()
		return
	}

	// 创建面试房间
	room := &InterviewRoom{
		InterviewID:  interviewID,
		UserID:       userID,
		Conn:         conn,
		InterviewSvc: interviewSvc,
		AISvc:        h.aiSvc,
		Phase:        "intro",
		QuestionIdx:  0,
		Questions:    questions,
		Done:         make(chan struct{}),
	}

	h.roomsMu.Lock()
	h.rooms[interviewID] = room
	h.roomsMu.Unlock()

	defer func() {
		h.roomsMu.Lock()
		delete(h.rooms, interviewID)
		h.roomsMu.Unlock()
		conn.Close()
	}()

	// 构建系统提示词并发送面试开场白
	systemPrompt := service.BuildSystemPrompt(interview.RoleType, interview.Difficulty, interview.InterviewerStyle)
	room.Conversation = []service.ChatMessage{
		{Role: "system", Content: systemPrompt},
	}

	// AI 面试官发送开场问候
	openingMsg := fmt.Sprintf("你好！欢迎参加本次%s岗位的面试。我是你的面试官，面试时间约为%d分钟。\n\n请先做一个简短的自我介绍吧。",
		interview.RoleType, interview.DurationMinutes)

	room.sendToClient("interview_start", map[string]interface{}{
		"content":    openingMsg,
		"phase":      "intro",
		"time_limit": interview.DurationMinutes * 60,
	})

	room.saveMessage("interviewer", "text", openingMsg)
	room.Conversation = append(room.Conversation, service.ChatMessage{Role: "assistant", Content: openingMsg})

	// 启动倒计时协程
	go room.timer(interview.DurationMinutes)

	// 消息读取循环
	for {
		_, msgBytes, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var msg WSMessage
		if err := json.Unmarshal(msgBytes, &msg); err != nil {
			room.sendToClient("error", map[string]interface{}{"message": "消息格式无效"})
			continue
		}

		room.handleMessage(&msg)
	}

	// 清理资源
	close(room.Done)
}

// handleMessage 处理客户端发送的 WebSocket 消息
func (r *InterviewRoom) handleMessage(msg *WSMessage) {
	r.Mu.Lock()
	defer r.Mu.Unlock()

	switch msg.Type {
	case "answer_submit":
		// 处理候选人提交的文字回答
		content, _ := msg.Data["content"].(string)
		if content == "" {
			return
		}

		// 保存候选人的回答
		r.saveMessage("candidate", "text", content)
		r.Conversation = append(r.Conversation, service.ChatMessage{Role: "user", Content: content})

		// 调用 AI 生成面试官回复
		systemPrompt := r.Conversation[0].Content
		messages := r.Conversation[1:] // 跳过系统提示词

		aiResponse, err := r.AISvc.GenerateInterviewResponse(systemPrompt, messages)
		if err != nil {
			r.sendToClient("error", map[string]interface{}{"message": "AI 服务异常: " + err.Error()})
			return
		}

		// 检查 AI 是否发出了结束面试的信号
		if containsEndSignal(aiResponse) {
			r.endInterview()
			return
		}

		// 尝试从 AI 回复中提取评分
		score := extractScore(aiResponse)
		if score > 0 && r.QuestionIdx > 0 {
			// 更新当前题目的评分
			if r.QuestionIdx-1 < len(r.Questions) {
				iq := &r.Questions[r.QuestionIdx-1]
				iq.Score = score
				iq.UserAnswer = content
				r.InterviewSvc.UpdateInterviewQuestion(iq)
			}
		}

		// 发送 AI 的追问回复
		r.sendToClient("question_follow", map[string]interface{}{
			"content":     aiResponse,
			"question_id": r.currentQuestionID(),
			"phase":       r.Phase,
		})

		r.saveMessage("interviewer", "text", aiResponse)
		r.Conversation = append(r.Conversation, service.ChatMessage{Role: "assistant", Content: aiResponse})

	case "code_submit":
		// 处理候选人提交的代码
		code, _ := msg.Data["code"].(string)
		language, _ := msg.Data["language"].(string)

		// 保存代码提交记录
		r.saveMessage("candidate", "code", code)

		// 执行代码
		runner := service.NewCodeRunnerService()
		result, err := runner.Execute(service.CodeExecutionRequest{
			Code:     code,
			Language: language,
		})
		if err != nil {
			r.sendToClient("code_result", map[string]interface{}{
				"error": err.Error(),
			})
			return
		}

		// 返回代码执行结果
		r.sendToClient("code_result", map[string]interface{}{
			"output":         result.Output,
			"error":          result.Error,
			"test_results":   result.TestResults,
			"execution_time": result.ExecTime,
		})

		// AI 评价代码质量
		evalPrompt := fmt.Sprintf("候选人提交了以下%s代码：\n```\n%s\n```\n执行结果：\n%s\n请评价代码质量并给出评分。", language, code, result.Output)
		r.Conversation = append(r.Conversation, service.ChatMessage{Role: "user", Content: evalPrompt})

		systemPrompt := r.Conversation[0].Content
		messages := r.Conversation[1:]

		aiResponse, err := r.AISvc.GenerateInterviewResponse(systemPrompt, messages)
		if err != nil {
			aiResponse = "代码已收到，让我们继续下一道题。"
		}

		// 进入下一道题
		r.QuestionIdx++
		if r.QuestionIdx >= len(r.Questions) {
			r.endInterview()
			return
		}

		// 更新面试阶段
		if r.QuestionIdx >= 3 {
			r.Phase = "coding"
		}

		r.InterviewSvc.UpdatePhase(r.InterviewID, r.Phase, r.QuestionIdx)

		r.sendToClient("question_next", map[string]interface{}{
			"content":     aiResponse,
			"question_id": r.currentQuestionID(),
			"type":        r.currentQuestionType(),
			"phase":       r.Phase,
		})

		r.saveMessage("interviewer", "text", aiResponse)
		r.Conversation = append(r.Conversation, service.ChatMessage{Role: "assistant", Content: aiResponse})

	case "next_question":
		// 跳转到下一道题
		r.QuestionIdx++
		if r.QuestionIdx >= len(r.Questions) {
			r.endInterview()
			return
		}

		q := r.Questions[r.QuestionIdx]
		r.Phase = q.Question.Type
		if r.Phase == "knowledge" {
			r.Phase = "knowledge"
		} else if r.Phase == "coding" {
			r.Phase = "coding"
		}

		r.InterviewSvc.UpdatePhase(r.InterviewID, r.Phase, r.QuestionIdx)

		content := fmt.Sprintf("好的，下一道题：\n\n**%s**\n\n%s", q.Question.Title, q.Question.Description)
		if q.Question.StarterCode != "" {
			content += fmt.Sprintf("\n\n```%s\n%s\n```", q.Question.Language, q.Question.StarterCode)
		}

		r.sendToClient("question_next", map[string]interface{}{
			"content":      content,
			"question_id":  q.QuestionID,
			"type":         q.Question.Type,
			"phase":        r.Phase,
			"language":     q.Question.Language,
			"starter_code": q.Question.StarterCode,
		})

		r.saveMessage("interviewer", "question", content)
		r.Conversation = append(r.Conversation, service.ChatMessage{Role: "assistant", Content: content})

	case "end_interview":
		// 候选人主动结束面试
		r.endInterview()
	}
}

// endInterview 结束面试并生成评估报告
func (r *InterviewRoom) endInterview() {
	r.InterviewSvc.End(r.InterviewID)

	// 生成评估报告
	reportSvc := service.NewReportService()
	report, err := reportSvc.Generate(r.InterviewID)
	if err != nil {
		log.Printf("报告生成失败: %v", err)
	}

	var reportData map[string]interface{}
	if report != nil {
		reportData = map[string]interface{}{
			"report_id":     report.ID,
			"overall_score": report.OverallScore,
			"summary":       report.Summary,
		}
	} else {
		reportData = map[string]interface{}{"summary": "面试已完成，报告生成中..."}
	}

	r.sendToClient("interview_end", map[string]interface{}{
		"reason":     "interview_completed",
		"total_time": "completed",
	})
	r.sendToClient("report_ready", reportData)
}

// sendToClient 向客户端发送 WebSocket 消息
func (r *InterviewRoom) sendToClient(msgType string, data map[string]interface{}) {
	msg := WSMessage{
		Type:      msgType,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}
	r.Conn.WriteJSON(msg)
}

// saveMessage 保存面试消息到数据库
func (r *InterviewRoom) saveMessage(role, msgType, content string) {
	msg := &model.InterviewMessage{
		InterviewID: r.InterviewID,
		Role:        role,
		Type:        msgType,
		Content:     content,
		CreatedAt:   time.Now(),
	}
	r.InterviewSvc.SaveMessage(msg)
}

// timer 面试倒计时协程，每10秒同步一次剩余时间，时间耗尽自动结束面试
func (r *InterviewRoom) timer(durationMinutes int) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	remaining := durationMinutes * 60
	for {
		select {
		case <-r.Done:
			return
		case <-ticker.C:
			remaining -= 10
			if remaining <= 0 {
				r.Mu.Lock()
				r.endInterview()
				r.Mu.Unlock()
				return
			}
			r.sendToClient("timer_sync", map[string]interface{}{
				"remaining_seconds": remaining,
			})
		}
	}
}

// currentQuestionID 获取当前题目的ID
func (r *InterviewRoom) currentQuestionID() uint {
	if r.QuestionIdx < len(r.Questions) {
		return r.Questions[r.QuestionIdx].QuestionID
	}
	return 0
}

// currentQuestionType 获取当前题目的类型
func (r *InterviewRoom) currentQuestionType() string {
	if r.QuestionIdx < len(r.Questions) {
		return r.Questions[r.QuestionIdx].Question.Type
	}
	return "knowledge"
}

// containsEndSignal 检查 AI 回复中是否包含面试结束信号
func containsEndSignal(text string) bool {
	return len(text) > 5 && (containsAny(text, "面试结束") || containsAny(text, "interview_end") || containsAny(text, "\"action\": \"end_interview\""))
}

// extractScore 从 AI 回复中提取评分（解析 JSON 格式的评分数据）
func extractScore(text string) float64 {
	// 简单的评分提取逻辑
	// 查找类似 {"action": "score", "score": 7.5, ...} 的模式
	if idx := indexOf(text, `"score"`); idx >= 0 {
		sub := text[idx:]
		// 在 "score": 之后查找数字
		for i := 0; i < len(sub); i++ {
			if sub[i] >= '0' && sub[i] <= '9' {
				var num float64
				for j := i; j < len(sub) && (sub[j] >= '0' && sub[j] <= '9' || sub[j] == '.'); j++ {
					fmt.Sscanf(sub[i:j+1], "%f", &num)
				}
				if num > 0 && num <= 10 {
					return num
				}
			}
		}
	}
	return 0
}

// containsAny 检查字符串中是否包含指定子串
func containsAny(s, substr string) bool {
	return len(s) >= len(substr) && search(s, substr)
}

// search 在字符串中搜索子串
func search(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// indexOf 返回子串在字符串中首次出现的位置，未找到返回 -1
func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// parseUint 将字符串解析为无符号整数
func parseUint(s string) (uint, error) {
	var v uint64
	_, err := fmt.Sscanf(s, "%d", &v)
	return uint(v), err
}
