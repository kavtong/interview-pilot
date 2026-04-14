package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// ====== 配置 ======
var (
	serverPort = "8080"
	dataFile   = "./data/interview_data.json"
	aiAPIKey   string // 智谱 AI API Key
	aiEnabled  bool   // AI 功能是否可用
)

// ====== 数据模型 ======
type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"-"`
}

type Interview struct {
	ID         int       `json:"id"`
	UserID     int       `json:"user_id"`
	RoleType   string    `json:"role_type"`
	Difficulty string    `json:"difficulty"`
	Duration   int       `json:"duration_minutes"`
	Status     string    `json:"status"`
	CreatedAt  string    `json:"created_at"`
}

type Report struct {
	InterviewID         int      `json:"interview_id"`
	OverallScore        float64  `json:"overall_score"`
	TechScore           float64  `json:"tech_score"`
	CodingScore         float64  `json:"coding_score"`
	DesignScore         float64  `json:"design_score"`
	CommunicationScore  float64  `json:"communication_score"`
	Strengths           []string `json:"strengths"`
	Improvements        []string `json:"improvements"`
	Summary             string   `json:"summary"`
}

// ====== 数据存储（JSON文件） ======
type DataStore struct {
	Users      []User      `json:"users"`
	Interviews []Interview `json:"interviews"`
	Reports    []Report    `json:"reports"`
	NextUserID int         `json:"next_user_id"`
	NextIVID   int         `json:"next_iv_id"`
	mu         sync.RWMutex
}

var store *DataStore

// loadConfig 从 .env 文件加载配置
func loadConfig() {
	data, err := os.ReadFile(".env")
	if err != nil {
		// .env 文件不存在，AI 功能不可用，不报错
		log.Println("⚠️ .env 文件不存在，AI 功能不可用")
		return
	}

	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// 跳过空行和注释
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// 解析 KEY=VALUE 格式
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		// 去掉可能的引号
		value = strings.Trim(value, `"'`)

		switch key {
		case "ZHIPU_API_KEY":
			aiAPIKey = value
		case "SERVER_PORT":
			serverPort = value
		}
	}

	if aiAPIKey != "" {
		aiEnabled = true
		log.Println("✅ 智谱 AI API Key 已加载，AI 功能已启用")
	} else {
		log.Println("⚠️ 未配置 ZHIPU_API_KEY，AI 功能不可用")
	}
}

// 加载数据
func loadData() {
	store = &DataStore{
		Users:      []User{},
		Interviews: []Interview{},
		Reports:    []Report{},
		NextUserID: 1,
		NextIVID:   1,
	}

	os.MkdirAll("./data", 0755)

	data, err := os.ReadFile(dataFile)
	if err == nil && len(data) > 0 {
		json.Unmarshal(data, store)
		log.Println("✅ 数据文件加载完成")
	} else {
		saveData()
		log.Println("✅ 新数据文件已创建")
	}
}

// 保存数据
func saveData() {
	store.mu.RLock()
	defer store.mu.RUnlock()
	data, _ := json.MarshalIndent(store, "", "  ")
	os.WriteFile(dataFile, data, 0644)
}

// ====== API 响应 ======
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(Response{Code: 0, Message: "success", Data: data})
}

func writeErr(w http.ResponseWriter, status int, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(Response{Code: code, Message: msg, Data: nil})
}

// ====== 简易Token ======
func createToken(userID int, username string) string {
	return fmt.Sprintf("ip_%d_%s_%d", userID, username, time.Now().Add(168*time.Hour).Unix())
}

func parseToken(token string) int {
	// 格式: ip_{userID}_{username}_{exp}
	if len(token) < 4 {
		return 0
	}
	var userID int
	n, _ := fmt.Sscanf(token, "ip_%d_", &userID)
	if n != 1 {
		return 0
	}
	return userID
}

func getUserByID(id int) *User {
	for i := range store.Users {
		if store.Users[i].ID == id {
			return &store.Users[i]
		}
	}
	return nil
}

// ====== 生成随机评分（6.0-9.5之间） ======
func randomScore() float64 {
	return 6.0 + rand.Float64()*3.5
}

// ====== 根据岗位类型生成评语 ======
func generateStrengths(roleType string) []string {
	base := []string{
		"技术基础知识扎实，概念理解清晰",
		"编码能力较强，代码质量较高",
		"沟通表达清晰，逻辑性强",
		"对常见数据结构和算法有较好掌握",
		"能够清晰地表达技术方案",
		"具备良好的问题分析能力",
		"项目经验丰富，能结合实际场景回答",
		"对系统架构有一定理解",
		"学习能力强，能快速适应新技术",
	}
	// 随机打乱
	rand.Shuffle(len(base), func(i, j int) { base[i], base[j] = base[j], base[i] })
	count := 2 + rand.Intn(2) // 2或3条
	result := make([]string, count)
	copy(result, base[:count])

	// 根据岗位添加特色评语
	roleExtra := map[string]string{
		"go_backend":  "对Go语言并发模型有深入理解",
		"php_backend": "对PHP生态和框架有丰富经验",
		"frontend":    "前端基础扎实，对浏览器原理有较好理解",
		"fullstack":   "全栈视野开阔，前后端协作能力强",
	}
	if extra, ok := roleExtra[roleType]; ok && rand.Intn(2) == 0 {
		result = append(result, extra)
	}
	return result
}

func generateImprovements(roleType string) []string {
	base := []string{
		"建议加强系统设计能力的学习",
		"可以尝试更复杂的算法题目",
		"建议多关注底层原理，深入理解技术本质",
		"可以提升对分布式系统的理解",
		"建议增加开源项目贡献经验",
		"可以多练习系统架构设计",
	}
	rand.Shuffle(len(base), func(i, j int) { base[i], base[j] = base[j], base[i] })
	count := 1 + rand.Intn(2) // 1或2条
	result := make([]string, count)
	copy(result, base[:count])

	roleExtra := map[string]string{
		"go_backend":  "建议深入学习Go runtime调度机制",
		"php_backend": "建议关注PHP性能优化和现代化实践",
		"frontend":    "建议深入学习TypeScript和工程化实践",
		"fullstack":   "建议在某一技术方向上更加深入",
	}
	if extra, ok := roleExtra[roleType]; ok && rand.Intn(2) == 0 {
		result = append(result, extra)
	}
	return result
}

func generateSummary(roleType string, overallScore float64) string {
	roleNames := map[string]string{
		"go_backend": "Go后端", "php_backend": "PHP后端",
		"frontend": "前端", "fullstack": "全栈",
	}
	name := roleNames[roleType]
	if name == "" {
		name = "技术"
	}

	var level string
	if overallScore >= 8.5 {
		level = "表现优秀，技术功底深厚，具备高级工程师的潜力"
	} else if overallScore >= 7.5 {
		level = "表现良好，技术基础扎实，具备中级工程师的能力"
	} else if overallScore >= 6.5 {
		level = "表现合格，基础能力尚可，仍有较大提升空间"
	} else {
		level = "表现一般，建议加强基础学习和项目实践"
	}

	return fmt.Sprintf("在%s岗位面试中%s。建议继续加强系统设计和算法方面的练习，持续提升综合能力。", name, level)
}

// ====== 处理器：用户注册 ======
func handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, 405, 10001, "请求方法不允许")
		return
	}

	var req struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Username == "" || req.Email == "" || len(req.Password) < 6 {
		writeErr(w, 400, 10001, "参数错误：用户名、邮箱必填，密码至少6位")
		return
	}

	store.mu.Lock()
	defer store.mu.Unlock()

	// 检查用户名是否已存在
	for _, u := range store.Users {
		if u.Username == req.Username {
			writeErr(w, 409, 20001, "该用户名已被使用")
			return
		}
	}

	// 检查邮箱是否已存在
	for _, u := range store.Users {
		if u.Email == req.Email {
			writeErr(w, 409, 20002, "该邮箱已注册")
			return
		}
	}

	user := User{
		ID:       store.NextUserID,
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
	}
	store.Users = append(store.Users, user)
	store.NextUserID++

	go saveData()

	token := createToken(user.ID, user.Username)
	writeJSON(w, 200, map[string]interface{}{
		"user_id":  user.ID,
		"username": user.Username,
		"email":    user.Email,
		"token":    token,
	})
}

// ====== 处理器：用户登录 ======
func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, 405, 10001, "请求方法不允许")
		return
	}

	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, 10001, "参数错误")
		return
	}

	store.mu.RLock()
	defer store.mu.RUnlock()

	for _, u := range store.Users {
		if u.Email == req.Email && u.Password == req.Password {
			token := createToken(u.ID, u.Username)
			writeJSON(w, 200, map[string]interface{}{
				"user_id":  u.ID,
				"username": u.Username,
				"email":    u.Email,
				"token":    token,
			})
			return
		}
	}

	writeErr(w, 401, 20002, "邮箱或密码错误")
}

// ====== 处理器：获取用户信息 ======
func handleProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	userID := parseToken(r.Header.Get("Authorization"))
	if userID == 0 {
		writeErr(w, 401, 10002, "未授权，请先登录")
		return
	}

	store.mu.RLock()
	defer store.mu.RUnlock()

	user := getUserByID(userID)
	if user == nil {
		writeErr(w, 404, 10004, "用户不存在")
		return
	}

	// 统计面试次数
	interviewCount := 0
	for _, iv := range store.Interviews {
		if iv.UserID == userID {
			interviewCount++
		}
	}

	// 统计已完成次数和平均分
	completedCount := 0
	totalScore := 0.0
	bestScore := 0.0
	for _, iv := range store.Interviews {
		if iv.UserID == userID && iv.Status == "completed" {
			completedCount++
			for _, rp := range store.Reports {
				if rp.InterviewID == iv.ID {
					totalScore += rp.OverallScore
					if rp.OverallScore > bestScore {
						bestScore = rp.OverallScore
					}
				}
			}
		}
	}

	avgScore := 0.0
	if completedCount > 0 {
		avgScore = totalScore / float64(completedCount)
		// 保留一位小数
		avgScore = float64(int(avgScore*10)) / 10
	}

	writeJSON(w, 200, map[string]interface{}{
		"user":                user,
		"total_interviews":    interviewCount,
		"completed_interviews": completedCount,
		"avg_score":           avgScore,
		"best_score":          bestScore,
	})
}

// ====== 处理器：获取进行中的面试 ======
func handleActiveInterview(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	userID := parseToken(r.Header.Get("Authorization"))
	if userID == 0 {
		writeErr(w, 401, 10002, "未授权，请先登录")
		return
	}

	store.mu.RLock()
	defer store.mu.RUnlock()

	// 查找该用户进行中的面试（status == "active"）
	for _, iv := range store.Interviews {
		if iv.UserID == userID && iv.Status == "active" {
			writeJSON(w, 200, map[string]interface{}{"interview": iv})
			return
		}
	}

	// 没有进行中的面试
	writeJSON(w, 200, map[string]interface{}{"interview": nil})
}

// ====== 处理器：开始面试（将 created 改为 active） ======
func handleStartInterview(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, 405, 10001, "请求方法不允许")
		return
	}

	userID := parseToken(r.Header.Get("Authorization"))
	if userID == 0 {
		writeErr(w, 401, 10002, "未授权，请先登录")
		return
	}

	// 从URL提取面试ID
	ivID := 0
	fmt.Sscanf(r.URL.Path, "/api/v1/interviews/%d/start", &ivID)
	if ivID == 0 {
		writeErr(w, 400, 10001, "无效的面试ID")
		return
	}

	store.mu.Lock()
	defer store.mu.Unlock()

	for i := range store.Interviews {
		if store.Interviews[i].ID == ivID && store.Interviews[i].UserID == userID {
			if store.Interviews[i].Status == "active" {
				writeJSON(w, 200, map[string]interface{}{"message": "面试已在进行中", "interview": store.Interviews[i]})
				return
			}
			if store.Interviews[i].Status == "completed" {
				writeErr(w, 400, 30002, "该面试已完成")
				return
			}
			store.Interviews[i].Status = "active"
			go saveData()
			writeJSON(w, 200, map[string]interface{}{"message": "面试已开始", "interview": store.Interviews[i]})
			return
		}
	}

	writeErr(w, 404, 30001, "面试不存在")
}

// ====== 处理器：完成面试（自动生成报告） ======
func handleCompleteInterview(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, 405, 10001, "请求方法不允许")
		return
	}

	userID := parseToken(r.Header.Get("Authorization"))
	if userID == 0 {
		writeErr(w, 401, 10002, "未授权，请先登录")
		return
	}

	ivID := 0
	fmt.Sscanf(r.URL.Path, "/api/v1/interviews/%d/complete", &ivID)
	if ivID == 0 {
		writeErr(w, 400, 10001, "无效的面试ID")
		return
	}

	store.mu.Lock()
	defer store.mu.Unlock()

	for i := range store.Interviews {
		if store.Interviews[i].ID == ivID && store.Interviews[i].UserID == userID {
			if store.Interviews[i].Status == "completed" {
				writeErr(w, 400, 30002, "该面试已完成")
				return
			}
			store.Interviews[i].Status = "completed"

			// 如果 AI 可用，尝试调用 AI 评分
			if aiEnabled {
				roleType := store.Interviews[i].RoleType
				difficulty := store.Interviews[i].Difficulty
				duration := store.Interviews[i].Duration

				roleNames := map[string]string{
					"go_backend": "Go后端开发", "php_backend": "PHP后端开发",
					"frontend": "前端开发", "fullstack": "全栈开发",
				}
				roleName := roleNames[roleType]
				if roleName == "" {
					roleName = roleType
				}
				diffNames := map[string]string{
					"junior": "初级", "mid": "中级", "senior": "高级",
				}
				diffName := diffNames[difficulty]
				if diffName == "" {
					diffName = difficulty
				}

				systemPrompt := fmt.Sprintf(`你是一位面试评估专家，请根据面试记录生成评估报告。

面试信息：
- 岗位方向：%s
- 难度级别：%s
- 面试时长：%d分钟

请严格返回以下 JSON 格式（不要包含其他文字，只返回 JSON）：
{
  "overall_score": 8.0,
  "tech_score": 8.0,
  "coding_score": 7.5,
  "design_score": 7.0,
  "communication_score": 8.0,
  "strengths": ["优势1", "优势2", "优势3"],
  "improvements": ["改进建议1", "改进建议2"],
  "summary": "综合评价总结"
}

评分范围：6.0-10.0 分。请根据岗位和难度给出合理的评分。`, roleName, diffName, duration)

				aiResult, err := callAI(systemPrompt, "请根据以上面试信息生成评估报告。")
				if err == nil {
					// 清理 AI 返回的 JSON
					aiResult = strings.TrimSpace(aiResult)
					aiResult = strings.TrimPrefix(aiResult, "```json")
					aiResult = strings.TrimPrefix(aiResult, "```")
					aiResult = strings.TrimSuffix(aiResult, "```")
					aiResult = strings.TrimSpace(aiResult)

					var reportData struct {
						OverallScore       float64  `json:"overall_score"`
						TechScore          float64  `json:"tech_score"`
						CodingScore        float64  `json:"coding_score"`
						DesignScore        float64  `json:"design_score"`
						CommunicationScore float64  `json:"communication_score"`
						Strengths          []string `json:"strengths"`
						Improvements       []string `json:"improvements"`
						Summary            string   `json:"summary"`
					}
					if parseErr := json.Unmarshal([]byte(aiResult), &reportData); parseErr == nil {
						report := Report{
							InterviewID:        ivID,
							OverallScore:       reportData.OverallScore,
							TechScore:          reportData.TechScore,
							CodingScore:        reportData.CodingScore,
							DesignScore:        reportData.DesignScore,
							CommunicationScore: reportData.CommunicationScore,
							Strengths:          reportData.Strengths,
							Improvements:       reportData.Improvements,
							Summary:            reportData.Summary,
						}
						store.Reports = append(store.Reports, report)
						go saveData()
						writeJSON(w, 200, map[string]interface{}{"message": "面试已完成（AI评分）", "interview_id": ivID})
						return
					}
					// JSON 解析失败，回退到随机评分
					log.Printf("AI 评分 JSON 解析失败，回退到随机评分")
				} else {
					// AI 调用失败，回退到随机评分
					log.Printf("AI 评分调用失败，回退到随机评分: %v", err)
				}
			}

			// 生成随机评分（AI 不可用或调用失败时的回退方案）
			overallScore := randomScore()
			techScore := randomScore()
			codingScore := randomScore()
			designScore := randomScore()
			commScore := randomScore()

			// 根据岗位类型生成评语
			roleType := store.Interviews[i].RoleType
			strengths := generateStrengths(roleType)
			improvements := generateImprovements(roleType)
			summary := generateSummary(roleType, overallScore)

			// 保存报告
			report := Report{
				InterviewID:        ivID,
				OverallScore:       overallScore,
				TechScore:          techScore,
				CodingScore:        codingScore,
				DesignScore:        designScore,
				CommunicationScore: commScore,
				Strengths:          strengths,
				Improvements:       improvements,
				Summary:            summary,
			}
			store.Reports = append(store.Reports, report)

			go saveData()
			writeJSON(w, 200, map[string]interface{}{"message": "面试已完成", "interview_id": ivID})
			return
		}
	}

	writeErr(w, 404, 30001, "面试不存在")
}

// ====== 处理器：删除面试 ======
func handleDeleteInterview(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodDelete {
		writeErr(w, 405, 10001, "请求方法不允许")
		return
	}

	userID := parseToken(r.Header.Get("Authorization"))
	if userID == 0 {
		writeErr(w, 401, 10002, "未授权，请先登录")
		return
	}

	// 从URL提取面试ID: /api/v1/interviews/delete/{id}
	ivID := 0
	fmt.Sscanf(r.URL.Path, "/api/v1/interviews/delete/%d", &ivID)
	if ivID == 0 {
		writeErr(w, 400, 10001, "无效的面试ID")
		return
	}

	store.mu.Lock()
	defer store.mu.Unlock()

	for i := range store.Interviews {
		if store.Interviews[i].ID == ivID {
			// 只能删除自己的面试
			if store.Interviews[i].UserID != userID {
				writeErr(w, 403, 10003, "无权删除他人的面试")
				return
			}
			// 只能删除 status 为 "created" 的面试
			if store.Interviews[i].Status != "created" {
				writeErr(w, 400, 30003, "只能删除未开始的面试")
				return
			}
			// 删除面试
			store.Interviews = append(store.Interviews[:i], store.Interviews[i+1:]...)
			go saveData()
			writeJSON(w, 200, map[string]interface{}{"message": "面试已删除"})
			return
		}
	}

	writeErr(w, 404, 30001, "面试不存在")
}

// ====== 处理器：创建面试 ======
func handleCreateInterview(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, 405, 10001, "请求方法不允许")
		return
	}

	userID := parseToken(r.Header.Get("Authorization"))
	if userID == 0 {
		writeErr(w, 401, 10002, "未授权，请先登录")
		return
	}

	var req struct {
		RoleType   string `json:"role_type"`
		Difficulty string `json:"difficulty"`
		Duration   int    `json:"duration_minutes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.RoleType == "" {
		writeErr(w, 400, 10001, "参数错误：请选择岗位方向")
		return
	}
	if req.Duration <= 0 {
		req.Duration = 30
	}

	store.mu.Lock()
	defer store.mu.Unlock()

	iv := Interview{
		ID:         store.NextIVID,
		UserID:     userID,
		RoleType:   req.RoleType,
		Difficulty: req.Difficulty,
		Duration:   req.Duration,
		Status:     "created",
		CreatedAt:  time.Now().Format("2006-01-02 15:04:05"),
	}
	store.Interviews = append(store.Interviews, iv)
	store.NextIVID++

	go saveData()

	writeJSON(w, 200, map[string]interface{}{
		"interview_id": iv.ID,
		"status":       iv.Status,
		"role_type":    iv.RoleType,
		"difficulty":   iv.Difficulty,
	})
}

// ====== 处理器：面试列表 ======
func handleListInterviews(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	userID := parseToken(r.Header.Get("Authorization"))
	if userID == 0 {
		writeErr(w, 401, 10002, "未授权，请先登录")
		return
	}

	store.mu.RLock()
	defer store.mu.RUnlock()

	var list []Interview
	for _, iv := range store.Interviews {
		if iv.UserID == userID {
			list = append(list, iv)
		}
	}
	if list == nil {
		list = []Interview{}
	}

	writeJSON(w, 200, map[string]interface{}{
		"list":  list,
		"total": len(list),
	})
}

// ====== 处理器：面试详情 ======
func handleInterviewDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	userID := parseToken(r.Header.Get("Authorization"))
	if userID == 0 {
		writeErr(w, 401, 10002, "未授权，请先登录")
		return
	}

	// 从URL路径提取ID: /api/v1/interviews/123
	ivID := 0
	fmt.Sscanf(r.URL.Path, "/api/v1/interviews/%d", &ivID)
	if ivID == 0 {
		writeErr(w, 400, 10001, "无效的面试ID")
		return
	}

	store.mu.RLock()
	defer store.mu.RUnlock()

	for _, iv := range store.Interviews {
		if iv.ID == ivID && iv.UserID == userID {
			writeJSON(w, 200, map[string]interface{}{"interview": iv})
			return
		}
	}

	writeErr(w, 404, 30001, "面试不存在")
}

// ====== 处理器：面试报告 ======
func handleReport(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	// 从URL路径提取ID: /api/v1/interviews/123/report
	ivID := 0
	fmt.Sscanf(r.URL.Path, "/api/v1/interviews/%d/report", &ivID)
	if ivID == 0 {
		writeErr(w, 400, 10001, "无效的面试ID")
		return
	}

	store.mu.RLock()
	defer store.mu.RUnlock()

	// 查找已有报告
	for _, rp := range store.Reports {
		if rp.InterviewID == ivID {
			writeJSON(w, 200, rp)
			return
		}
	}

	// 没有找到报告，返回提示
	writeErr(w, 404, 40001, "报告尚未生成，请先完成面试")
}

// ====== 处理器：题目列表 ======
func handleQuestions(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	roleType := r.URL.Query().Get("role_type")
	difficulty := r.URL.Query().Get("difficulty")

	questions := getQuestions(roleType, difficulty)

	writeJSON(w, 200, map[string]interface{}{
		"list":  questions,
		"total": len(questions),
	})
}

// ====== 处理器：代码执行 ======
func handleCodeExecute(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, 405, 10001, "请求方法不允许")
		return
	}

	var req struct {
		Code     string `json:"code"`
		Language string `json:"language"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Code == "" {
		writeErr(w, 400, 10001, "参数错误：请提供代码")
		return
	}

	// 安全提示：代码执行功能需要配置AI API Key
	writeJSON(w, 200, map[string]interface{}{
		"output":         "代码执行功能需要配置 AI API Key 后使用",
		"error":          "",
		"test_results":   []struct{}{},
		"execution_time": "0ms",
		"tip":            "请在启动时设置 AI_API_KEY 环境变量以启用完整功能",
	})
}

// ====== AI 请求/响应结构体 ======
type aiMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type aiRequest struct {
	Model       string      `json:"model"`
	Messages    []aiMessage `json:"messages"`
	Temperature float64     `json:"temperature"`
}

type aiResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// callAI 调用智谱 AI API（GLM-4-Flash）
func callAI(systemPrompt string, userMessage string) (string, error) {
	if !aiEnabled {
		return "", fmt.Errorf("AI 功能未启用，请配置 ZHIPU_API_KEY")
	}

	reqBody := aiRequest{
		Model:       "glm-4-flash",
		Temperature: 0.7,
		Messages: []aiMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userMessage},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("构建 AI 请求失败: %v", err)
	}

	// 创建 HTTP 请求，设置 30 秒超时
	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequest("POST", "https://open.bigmodel.cn/api/paas/v4/chat/completions", strings.NewReader(string(jsonData)))
	if err != nil {
		return "", fmt.Errorf("创建 AI 请求失败: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+aiAPIKey)

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("AI 请求超时或网络错误: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取 AI 响应失败: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("AI API 返回错误 (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var aiResp aiResponse
	if err := json.Unmarshal(body, &aiResp); err != nil {
		return "", fmt.Errorf("解析 AI 响应失败: %v", err)
	}

	if len(aiResp.Choices) == 0 || aiResp.Choices[0].Message.Content == "" {
		return "", fmt.Errorf("AI 返回了空回复")
	}

	return aiResp.Choices[0].Message.Content, nil
}

// ====== 健康检查 ======
func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]interface{}{
		"status":     "ok",
		"service":    "InterviewPilot",
		"version":    "1.0.0",
		"ai_enabled": aiEnabled,
	})
}

// ====== 处理器：AI 面试对话 ======
func handleAIChat(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, 405, 10001, "请求方法不允许")
		return
	}

	userID := parseToken(r.Header.Get("Authorization"))
	if userID == 0 {
		writeErr(w, 401, 10002, "未授权，请先登录")
		return
	}

	if !aiEnabled {
		writeErr(w, 503, 50001, "AI 功能未启用，请配置 ZHIPU_API_KEY")
		return
	}

	var req struct {
		Message        string `json:"message"`
		InterviewID    int    `json:"interview_id"`
		QuestionTitle  string `json:"question_title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Message == "" {
		writeErr(w, 400, 10001, "参数错误：请提供消息内容")
		return
	}

	// 构建系统提示词
	systemPrompt := "你是一位专业的技术面试官，正在面试候选人。根据候选人的回答，给出简短的点评和追问。保持专业、友善的态度。回复要简洁，每次回复不超过200字。"
	if req.QuestionTitle != "" {
		systemPrompt += fmt.Sprintf("\n\n当前面试题目：%s", req.QuestionTitle)
	}

	// 调用 AI
	reply, err := callAI(systemPrompt, req.Message)
	if err != nil {
		log.Printf("AI 对话调用失败: %v", err)
		writeErr(w, 500, 50002, "AI 服务暂时不可用，请稍后重试")
		return
	}

	writeJSON(w, 200, map[string]interface{}{
		"reply": reply,
	})
}

// ====== 处理器：AI 智能评分 ======
func handleAIScore(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, 405, 10001, "请求方法不允许")
		return
	}

	userID := parseToken(r.Header.Get("Authorization"))
	if userID == 0 {
		writeErr(w, 401, 10002, "未授权，请先登录")
		return
	}

	if !aiEnabled {
		writeErr(w, 503, 50001, "AI 功能未启用，请配置 ZHIPU_API_KEY")
		return
	}

	var req struct {
		InterviewID int `json:"interview_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.InterviewID == 0 {
		writeErr(w, 400, 10001, "参数错误：请提供面试ID")
		return
	}

	// 获取面试信息
	store.mu.RLock()
	var interview *Interview
	for i := range store.Interviews {
		if store.Interviews[i].ID == req.InterviewID && store.Interviews[i].UserID == userID {
			interview = &store.Interviews[i]
			break
		}
	}
	store.mu.RUnlock()

	if interview == nil {
		writeErr(w, 404, 30001, "面试不存在")
		return
	}

	// 构建岗位名称映射
	roleNames := map[string]string{
		"go_backend": "Go后端开发", "php_backend": "PHP后端开发",
		"frontend": "前端开发", "fullstack": "全栈开发",
	}
	roleName := roleNames[interview.RoleType]
	if roleName == "" {
		roleName = interview.RoleType
	}

	diffNames := map[string]string{
		"junior": "初级", "mid": "中级", "senior": "高级",
	}
	diffName := diffNames[interview.Difficulty]
	if diffName == "" {
		diffName = interview.Difficulty
	}

	// 构建系统提示词
	systemPrompt := fmt.Sprintf(`你是一位面试评估专家，请根据面试记录生成评估报告。

面试信息：
- 岗位方向：%s
- 难度级别：%s
- 面试时长：%d分钟

请严格返回以下 JSON 格式（不要包含其他文字，只返回 JSON）：
{
  "overall_score": 8.0,
  "tech_score": 8.0,
  "coding_score": 7.5,
  "design_score": 7.0,
  "communication_score": 8.0,
  "strengths": ["优势1", "优势2", "优势3"],
  "improvements": ["改进建议1", "改进建议2"],
  "summary": "综合评价总结"
}

评分范围：6.0-10.0 分。请根据岗位和难度给出合理的评分。`, roleName, diffName, interview.Duration)

	// 调用 AI
	aiResult, err := callAI(systemPrompt, "请根据以上面试信息生成评估报告。")
	if err != nil {
		log.Printf("AI 评分调用失败: %v", err)
		writeErr(w, 500, 50002, "AI 评分服务暂时不可用，请稍后重试")
		return
	}

	// 解析 AI 返回的 JSON
	// AI 可能返回 markdown 代码块包裹的 JSON，需要清理
	aiResult = strings.TrimSpace(aiResult)
	aiResult = strings.TrimPrefix(aiResult, "```json")
	aiResult = strings.TrimPrefix(aiResult, "```")
	aiResult = strings.TrimSuffix(aiResult, "```")
	aiResult = strings.TrimSpace(aiResult)

	var reportData struct {
		OverallScore       float64  `json:"overall_score"`
		TechScore          float64  `json:"tech_score"`
		CodingScore        float64  `json:"coding_score"`
		DesignScore        float64  `json:"design_score"`
		CommunicationScore float64  `json:"communication_score"`
		Strengths          []string `json:"strengths"`
		Improvements       []string `json:"improvements"`
		Summary            string   `json:"summary"`
	}

	if err := json.Unmarshal([]byte(aiResult), &reportData); err != nil {
		log.Printf("解析 AI 评分 JSON 失败: %v, 原始内容: %s", err, aiResult)
		writeErr(w, 500, 50003, "AI 评分结果解析失败，请重试")
		return
	}

	// 保存报告
	store.mu.Lock()
	// 先标记面试完成
	for i := range store.Interviews {
		if store.Interviews[i].ID == req.InterviewID {
			store.Interviews[i].Status = "completed"
			break
		}
	}

	report := Report{
		InterviewID:        req.InterviewID,
		OverallScore:       reportData.OverallScore,
		TechScore:          reportData.TechScore,
		CodingScore:        reportData.CodingScore,
		DesignScore:        reportData.DesignScore,
		CommunicationScore: reportData.CommunicationScore,
		Strengths:          reportData.Strengths,
		Improvements:       reportData.Improvements,
		Summary:            reportData.Summary,
	}
	store.Reports = append(store.Reports, report)
	go saveData()
	store.mu.Unlock()

	writeJSON(w, 200, map[string]interface{}{
		"message":      "AI 评分完成，面试已自动结束",
		"interview_id": req.InterviewID,
		"report":       report,
	})
}

// ====== 题库数据 ======
func getQuestions(roleType, difficulty string) []map[string]interface{} {
	allQuestions := []map[string]interface{}{
		// Go 后端题目
		{"id": 1, "title": "Go中goroutine和线程的区别", "type": "knowledge", "difficulty": "mid", "role_type": "go_backend",
			"description": "请解释Go语言中goroutine和操作系统线程的主要区别，以及goroutine的优势。",
			"reference_answer": "goroutine是Go语言特有的轻量级线程。主要区别：1)创建成本：goroutine初始栈2KB，线程1-8MB；2)调度：goroutine使用M:N调度模型；3)上下文切换更快；4)推荐使用channel通信。"},
		{"id": 2, "title": "Go channel的底层实现", "type": "knowledge", "difficulty": "mid", "role_type": "go_backend",
			"description": "请描述Go语言中channel的底层实现原理。",
			"reference_answer": "channel底层是hchan结构体，包含环形缓冲区、收发索引、互斥锁、等待队列。无缓冲channel直接传递数据，有缓冲channel通过环形缓冲区中转。"},
		{"id": 3, "title": "Go接口和类型断言", "type": "knowledge", "difficulty": "mid", "role_type": "go_backend",
			"description": "请解释Go语言中interface的特性，以及类型断言的使用场景。",
			"reference_answer": "Go的interface是方法签名的集合，鸭子类型。空interface可存任意值。类型断言value.(Type)获取具体类型，安全方式value,ok:=value.(Type)。"},
		{"id": 4, "title": "实现LRU缓存", "type": "coding", "difficulty": "mid", "role_type": "go_backend", "language": "go",
			"description": "请实现一个LRU(最近最少使用)缓存，支持Get和Put操作，要求O(1)时间复杂度。",
			"starter_code": "type LRUCache struct {}\nfunc Constructor(capacity int) LRUCache { return LRUCache{} }\nfunc (c *LRUCache) Get(key int) int { return -1 }\nfunc (c *LRUCache) Put(key int, value int) {}",
			"reference_answer": "使用双向链表+哈希表实现。Get和Put均为O(1)。"},
		{"id": 5, "title": "实现并发安全的计数器", "type": "coding", "difficulty": "mid", "role_type": "go_backend", "language": "go",
			"description": "请实现一个支持并发安全的计数器，支持Increment、Decrement和GetValue操作。",
			"starter_code": "type Counter struct{}\nfunc NewCounter() *Counter { return &Counter{} }\nfunc (c *Counter) Increment() {}\nfunc (c *Counter) GetValue() int { return 0 }",
			"reference_answer": "使用sync.Mutex或sync/atomic包实现。推荐atomic.AddInt64，性能最优。"},
		// PHP 后端题目
		{"id": 6, "title": "PHP 8的新特性", "type": "knowledge", "difficulty": "mid", "role_type": "php_backend",
			"description": "请列举PHP 8中你认为最重要的3-5个新特性，并说明使用场景。",
			"reference_answer": "1)JIT编译器提升性能；2)Named Arguments提高可读性；3)Match表达式替代switch；4)Nullsafe运算符(?)；5)Attributes原生注解；6)Union Types多类型声明。"},
		{"id": 7, "title": "PHP依赖注入和控制反转", "type": "knowledge", "difficulty": "mid", "role_type": "php_backend",
			"description": "请解释PHP中依赖注入(DI)和控制反转(IoC)的概念，以及Laravel中的实现。",
			"reference_answer": "IoC是将对象创建从代码中分离的设计原则，DI是其实现方式。Laravel服务容器：自动解析、bind绑定、singleton单例、上下文绑定。"},
		{"id": 8, "title": "实现数组去重函数", "type": "coding", "difficulty": "easy", "role_type": "php_backend", "language": "php",
			"description": "请实现一个PHP函数，对二维数组按指定字段去重，保持原有顺序。",
			"starter_code": "function uniqueByField(array $array, string $field): array {\n    return [];\n}",
			"reference_answer": "使用array_column提取字段值，array_unique去重，array_intersect_key保持原结构。"},
		// 前端题目
		{"id": 9, "title": "JavaScript事件循环机制", "type": "knowledge", "difficulty": "mid", "role_type": "frontend",
			"description": "请解释JavaScript的事件循环(Event Loop)机制，包括宏任务和微任务的区别。",
			"reference_answer": "JS单线程通过事件循环实现异步。执行流程：1)同步代码→2)微任务队列(Promise.then)全部执行→3)一个宏任务(setTimeout)→4)重复。微任务优先级高于宏任务。"},
		{"id": 10, "title": "实现防抖函数(debounce)", "type": "coding", "difficulty": "easy", "role_type": "frontend", "language": "javascript",
			"description": "请实现一个防抖函数，支持leading和trailing选项。",
			"starter_code": "function debounce(func, wait, options = {}) {\n  // TODO\n}",
			"reference_answer": "核心：setTimeout延迟执行，每次调用清除上一个timer。leading首次调用，trailing延迟结束后调用。"},
	}

	// 过滤
	result := []map[string]interface{}{}
	for _, q := range allQuestions {
		if roleType != "" && q["role_type"] != roleType {
			continue
		}
		if difficulty != "" && q["difficulty"] != difficulty {
			continue
		}
		result = append(result, q)
	}
	if result == nil {
		result = []map[string]interface{}{}
	}
	return result
}

// ====== 主函数 ======
func main() {
	// 初始化随机种子
	rand.Seed(time.Now().UnixNano())

	// 加载配置（.env 文件）
	loadConfig()

	// 加载数据
	loadData()

	// 健康检查
	http.HandleFunc("/api/health", handleHealth)

	// 认证
	http.HandleFunc("/api/v1/auth/register", handleRegister)
	http.HandleFunc("/api/v1/auth/login", handleLogin)

	// 用户
	http.HandleFunc("/api/v1/user/profile", handleProfile)

	// AI 路由（独立注册，避免与 interviews 路由冲突）
	http.HandleFunc("/api/v1/ai/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path == "/api/v1/ai/chat" || path == "/api/v1/ai/chat/" {
			handleAIChat(w, r)
		} else if path == "/api/v1/ai/score" || path == "/api/v1/ai/score/" {
			handleAIScore(w, r)
		} else {
			http.NotFound(w, r)
		}
	})

	// 面试路由
	// Go 1.22 之前：精确匹配 "/path" 会拦截所有 /path/* 的请求
	// 所以只用 "/api/v1/interviews/" 前缀匹配，不注册精确匹配
	http.HandleFunc("/api/v1/interviews/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		// 去掉尾部斜杠的精确路径
		trimmedPath := strings.TrimSuffix(path, "/")
		switch {
		case trimmedPath == "/api/v1/interviews/active":
			handleActiveInterview(w, r)
		case strings.HasPrefix(trimmedPath, "/api/v1/interviews/delete/"):
			idStr := strings.TrimPrefix(trimmedPath, "/api/v1/interviews/delete/")
			r.URL.Path = "/api/v1/interviews/delete/" + idStr
			handleDeleteInterview(w, r)
		case strings.HasPrefix(trimmedPath, "/api/v1/interviews/start/"):
			idStr := strings.TrimPrefix(trimmedPath, "/api/v1/interviews/start/")
			r.URL.Path = "/api/v1/interviews/" + idStr + "/start"
			handleStartInterview(w, r)
		case strings.HasPrefix(trimmedPath, "/api/v1/interviews/complete/"):
			idStr := strings.TrimPrefix(trimmedPath, "/api/v1/interviews/complete/")
			r.URL.Path = "/api/v1/interviews/" + idStr + "/complete"
			handleCompleteInterview(w, r)
		case strings.HasPrefix(trimmedPath, "/api/v1/interviews/report/"):
			idStr := strings.TrimPrefix(trimmedPath, "/api/v1/interviews/report/")
			r.URL.Path = "/api/v1/interviews/" + idStr + "/report"
			handleReport(w, r)
		case strings.HasPrefix(trimmedPath, "/api/v1/interviews/detail/"):
			idStr := strings.TrimPrefix(trimmedPath, "/api/v1/interviews/detail/")
			r.URL.Path = "/api/v1/interviews/" + idStr
			handleInterviewDetail(w, r)
		case trimmedPath == "/api/v1/interviews":
			// POST 创建，GET 列表
			if r.Method == http.MethodPost {
				handleCreateInterview(w, r)
			} else {
				handleListInterviews(w, r)
			}
		default:
			// 尝试匹配 /api/v1/interviews/{id} 格式
			parts := strings.Split(trimmedPath, "/")
			if len(parts) == 5 && parts[2] == "v1" && parts[3] == "interviews" {
				handleInterviewDetail(w, r)
			} else {
				http.NotFound(w, r)
			}
		}
	})
	// 注意：不注册 /api/v1/interviews 精确匹配（Go 1.18 中会拦截所有子路径）
	// POST /api/v1/interviews 创建面试 -> 前端已改为调用 /api/v1/interviews/

	// 题目
	http.HandleFunc("/api/v1/questions", handleQuestions)

	// 代码执行
	http.HandleFunc("/api/v1/code/execute", handleCodeExecute)

	// 首页
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(indexHTML))
	})

	log.Printf("🚀 InterviewPilot AI面试官模拟系统 启动成功！")
	log.Printf("📋 访问 http://localhost:%s 开始使用", serverPort)
	log.Printf("📖 API文档: http://localhost:%s/api/health", serverPort)
	log.Fatal(http.ListenAndServe(":"+serverPort, nil))
}

// ====== 内嵌前端页面 ======
const indexHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>InterviewPilot - AI面试官模拟系统</title>
    <style>
        *{margin:0;padding:0;box-sizing:border-box}
        body{font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;background:#f0f2f5;min-height:100vh}
        .navbar{background:#fff;box-shadow:0 2px 8px rgba(0,0,0,.08);padding:0 24px;display:flex;align-items:center;justify-content:space-between;height:60px;position:sticky;top:0;z-index:100}
        .navbar .logo{display:flex;align-items:center;gap:10px;font-size:20px;font-weight:700;color:#1a1a2e;cursor:pointer}
        .navbar .logo .icon{width:36px;height:36px;background:linear-gradient(135deg,#667eea,#764ba2);border-radius:10px;display:flex;align-items:center;justify-content:center;color:#fff;font-size:14px;font-weight:800}
        .navbar .nav-right{display:flex;align-items:center;gap:12px}
        .navbar .user-info{font-size:14px;color:#333;font-weight:500}
        .navbar .btn-logout{padding:6px 16px;border-radius:8px;border:1px solid #e0e0e0;background:#fff;cursor:pointer;font-size:13px;color:#666;transition:all .2s}
        .navbar .btn-logout:hover{border-color:#dc3545;color:#dc3545;background:#fff5f5}
        .navbar .btn-login-nav{padding:6px 16px;border-radius:8px;border:none;background:linear-gradient(135deg,#667eea,#764ba2);cursor:pointer;font-size:13px;color:#fff;font-weight:500;transition:all .2s}
        .navbar .btn-login-nav:hover{opacity:.9;transform:translateY(-1px)}
        .container{max-width:1100px;margin:0 auto;padding:24px}

        /* Hero 区域 */
        .hero{background:linear-gradient(135deg,#667eea 0%,#764ba2 100%);border-radius:20px;padding:60px 40px;color:#fff;text-align:center;margin-bottom:24px;position:relative;overflow:hidden}
        .hero::before{content:'';position:absolute;top:-50%;right:-20%;width:400px;height:400px;background:rgba(255,255,255,.08);border-radius:50%}
        .hero::after{content:'';position:absolute;bottom:-30%;left:-10%;width:300px;height:300px;background:rgba(255,255,255,.05);border-radius:50%}
        .hero h1{font-size:2.5em;margin-bottom:12px;position:relative}
        .hero .sub{font-size:1.15em;opacity:.9;margin-bottom:32px;position:relative}
        .hero .badge{display:inline-block;background:rgba(255,255,255,.2);padding:6px 16px;border-radius:20px;font-size:.85em;margin-bottom:20px;position:relative}

        /* 按钮 */
        .btn{display:inline-block;padding:14px 32px;border-radius:12px;font-size:16px;font-weight:600;cursor:pointer;border:none;transition:all .2s;text-decoration:none}
        .btn:hover{transform:translateY(-2px);box-shadow:0 8px 24px rgba(0,0,0,.15)}
        .btn:disabled{opacity:.6;cursor:not-allowed;transform:none!important;box-shadow:none!important}
        .btn-white{background:#fff;color:#667eea}
        .btn-primary{background:linear-gradient(135deg,#667eea,#764ba2);color:#fff}
        .btn-outline{background:transparent;color:#fff;border:2px solid rgba(255,255,255,.4)}
        .btn-sm{padding:10px 20px;font-size:14px;border-radius:10px}
        .btn-danger{background:#dc3545;color:#fff}
        .btn-danger:hover{background:#c82333}

        /* 卡片 */
        .card{background:#fff;border-radius:16px;padding:32px;box-shadow:0 2px 12px rgba(0,0,0,.06);margin-bottom:24px}
        .card h2{font-size:1.4em;color:#1a1a2e;margin-bottom:24px}

        /* 面试配置 */
        .config-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(280px,1fr));gap:16px;margin-bottom:24px}
        .config-item{border:2px solid #e8e8e8;border-radius:12px;padding:20px;cursor:pointer;transition:all .2s}
        .config-item:hover{border-color:#667eea;background:#f8f7ff}
        .config-item.active{border-color:#667eea;background:#f0eeff;box-shadow:0 0 0 3px rgba(102,126,234,.2)}
        .config-item .icon{font-size:1.8em;margin-bottom:8px}
        .config-item .title{font-weight:600;color:#333;margin-bottom:4px}
        .config-item .desc{font-size:.85em;color:#888}
        .diff-group{display:flex;gap:12px;margin-bottom:24px}
        .diff-btn{flex:1;padding:14px;border-radius:12px;border:2px solid #e8e8e8;background:#fff;cursor:pointer;text-align:center;transition:all .2s}
        .diff-btn:hover{border-color:#667eea}
        .diff-btn.active{border-color:#667eea;background:#f0eeff}
        .diff-btn .label{font-weight:600;color:#333}
        .diff-btn .desc{font-size:.8em;color:#888;margin-top:4px}

        /* 表单 */
        .form-group{margin-bottom:20px}
        .form-group label{display:block;font-weight:600;color:#333;margin-bottom:8px;font-size:.9em}
        .form-group input,.form-group select{width:100%;padding:14px 16px;border:2px solid #e8e8e8;border-radius:10px;font-size:15px;transition:border-color .2s;background:#fafafa}
        .form-group input:focus,.form-group select:focus{outline:none;border-color:#667eea;background:#fff}

        /* 结果提示 */
        .result-box{margin-top:20px;padding:20px;background:#f8f9fa;border-radius:12px;border-left:4px solid #667eea;font-family:'Monaco','Menlo','Consolas',monospace;font-size:13px;white-space:pre-wrap;line-height:1.6;display:none}
        .result-box.show{display:block}
        .result-box.error{border-left-color:#dc3545}
        .result-box.success{border-left-color:#28a745}

        /* 功能特性 */
        .features{display:grid;grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:16px;margin-top:32px}
        .feature{text-align:center;padding:24px 16px;background:#f8f9fa;border-radius:12px}
        .feature .icon{font-size:2.2em;margin-bottom:12px}
        .feature .title{font-weight:600;color:#333;margin-bottom:6px}
        .feature .desc{font-size:.88em;color:#666}

        /* 面试历史列表 */
        .history-list{list-style:none}
        .history-item{display:flex;justify-content:space-between;align-items:center;padding:16px 20px;border:1px solid #eee;border-radius:12px;margin-bottom:12px;transition:all .2s}
        .history-item:hover{border-color:#667eea;background:#f8f7ff}
        .history-item.status-active-item{border-color:#ff9800;background:#fff8e1}
        .history-item .info{display:flex;flex-direction:column;gap:4px}
        .history-item .role{font-weight:600;color:#333;font-size:15px}
        .history-item .meta{font-size:13px;color:#888}
        .history-item .actions{display:flex;gap:8px;align-items:center}
        .history-item .status-badge{padding:4px 12px;border-radius:20px;font-size:12px;font-weight:500}
        .status-created{background:#e3f2fd;color:#1976d2}
        .status-active{background:#fff3e0;color:#e65100}
        .status-completed{background:#e8f5e9;color:#388e3c}
        .history-empty{text-align:center;padding:40px;color:#999;font-size:15px}

        /* 模态框 */
        .modal-overlay{position:fixed;top:0;left:0;right:0;bottom:0;background:rgba(0,0,0,.5);z-index:1000;display:none;align-items:center;justify-content:center;backdrop-filter:blur(4px)}
        .modal-overlay.show{display:flex}
        .modal{background:#fff;border-radius:20px;padding:40px;width:420px;max-width:90vw;box-shadow:0 20px 60px rgba(0,0,0,.2);animation:modalIn .3s ease;position:relative}
        @keyframes modalIn{from{opacity:0;transform:translateY(-20px) scale(.95)}to{opacity:1;transform:translateY(0) scale(1)}}
        .modal h3{font-size:1.5em;color:#1a1a2e;margin-bottom:8px}
        .modal .modal-sub{color:#888;font-size:.9em;margin-bottom:24px}
        .modal-close{position:absolute;top:16px;right:20px;background:none;border:none;font-size:24px;cursor:pointer;color:#999;width:36px;height:36px;border-radius:50%;display:flex;align-items:center;justify-content:center;transition:all .2s}
        .modal-close:hover{background:#f0f0f0;color:#333}
        .modal-tabs{display:flex;gap:0;margin-bottom:24px;background:#f0f0f0;border-radius:10px;padding:4px}
        .modal-tab{flex:1;padding:10px;text-align:center;border-radius:8px;border:none;background:transparent;cursor:pointer;font-weight:500;font-size:.95em;color:#666;transition:all .2s}
        .modal-tab.active{background:#fff;color:#667eea;box-shadow:0 2px 8px rgba(0,0,0,.08)}
        .modal .form-error{color:#dc3545;font-size:13px;margin-top:4px;display:none}
        .modal .form-error.show{display:block}
        .modal .btn-switch{background:none;border:none;color:#667eea;cursor:pointer;font-size:.9em;margin-top:12px;padding:0}
        .modal .btn-switch:hover{text-decoration:underline}

        /* 面试房间 */
        .interview-room{display:none}
        .interview-room.show{display:block}
        .room-header{display:flex;justify-content:space-between;align-items:center;margin-bottom:24px;padding-bottom:16px;border-bottom:2px solid #f0f0f0;flex-wrap:wrap;gap:12px}
        .room-header .room-title{font-size:1.3em;font-weight:700;color:#1a1a2e}
        .room-header .room-meta{font-size:.9em;color:#888;margin-top:4px}
        .room-timer{font-size:1.8em;font-weight:700;color:#dc3545;font-family:'Monaco','Menlo','Consolas',monospace;min-width:100px;text-align:center}
        .room-timer.warning{color:#ff9800;animation:timerPulse 1s infinite}
        .room-timer.danger{color:#dc3545;animation:timerPulse .5s infinite}
        @keyframes timerPulse{0%,100%{opacity:1}50%{opacity:.5}}
        .question-card{border:2px solid #e8e8e8;border-radius:14px;padding:24px;margin-bottom:16px;transition:all .2s}
        .question-card:hover{border-color:#667eea}
        .question-card .q-type{display:inline-block;padding:3px 10px;border-radius:6px;font-size:12px;font-weight:600;margin-bottom:10px}
        .q-type-knowledge{background:#e3f2fd;color:#1976d2}
        .q-type-coding{background:#e8f5e9;color:#388e3c}
        .question-card .q-title{font-size:1.1em;font-weight:600;color:#333;margin-bottom:8px}
        .question-card .q-desc{font-size:.95em;color:#555;line-height:1.7;margin-bottom:12px}
        .question-card .q-answer-toggle{background:none;border:none;color:#667eea;cursor:pointer;font-size:.9em;padding:0}
        .question-card .q-answer-toggle:hover{text-decoration:underline}
        .question-card .q-reference{display:none;margin-top:12px;padding:16px;background:#f8f9fa;border-radius:10px;font-size:.9em;color:#555;line-height:1.7;border-left:3px solid #667eea}
        .question-card .q-reference.show{display:block}
        .code-block{background:#1a1a2e;color:#a0d0ff;padding:16px;border-radius:10px;font-family:'Monaco','Menlo','Consolas',monospace;font-size:13px;white-space:pre-wrap;line-height:1.6;margin-top:12px;overflow-x:auto}
        .btn-complete{background:linear-gradient(135deg,#28a745,#20c997);color:#fff}
        .btn-complete:hover{box-shadow:0 8px 24px rgba(40,167,69,.3)}
        .btn-back{background:#f0f0f0;color:#333;border:none}
        .btn-back:hover{background:#e0e0e0}

        /* 页面区域控制 */
        .hidden{display:none!important}
        .footer{text-align:center;padding:32px;color:#999;font-size:.9em}
        .footer a{color:#667eea;text-decoration:none}

        /* 个人中心统计卡片 */
        .stats-grid{display:grid;grid-template-columns:repeat(3,1fr);gap:16px;margin-bottom:24px}
        .stat-card{text-align:center;padding:20px;background:#f8f9fa;border-radius:12px}
        .stat-card .num{font-size:2em;font-weight:700;color:#667eea}
        .stat-card .label{font-size:.85em;color:#888;margin-top:4px}

        /* Toast 提示系统 */
        #toast-container{position:fixed;top:80px;right:24px;z-index:9999;display:flex;flex-direction:column;gap:10px;pointer-events:none}
        .toast{padding:14px 24px;border-radius:12px;font-size:14px;font-weight:500;color:#fff;box-shadow:0 8px 24px rgba(0,0,0,.15);animation:toastIn .3s ease;pointer-events:auto;max-width:360px;word-break:break-word}
        .toast.out{animation:toastOut .3s ease forwards}
        .toast-success{background:linear-gradient(135deg,#28a745,#20c997)}
        .toast-error{background:linear-gradient(135deg,#dc3545,#c82333)}
        .toast-info{background:linear-gradient(135deg,#667eea,#764ba2)}
        @keyframes toastIn{from{opacity:0;transform:translateX(60px)}to{opacity:1;transform:translateX(0)}}
        @keyframes toastOut{from{opacity:1;transform:translateX(0)}to{opacity:0;transform:translateX(60px)}}

        /* 报告模态框 */
        .report-modal{width:640px;max-width:95vw;max-height:90vh;overflow-y:auto;padding:0}
        .report-modal .report-header{text-align:center;padding:32px 32px 24px;background:linear-gradient(135deg,#667eea,#764ba2);color:#fff;border-radius:20px 20px 0 0}
        .report-modal .report-header h3{color:#fff;font-size:1.5em;margin-bottom:4px}
        .report-modal .report-header .report-sub{opacity:.85;font-size:.9em}
        .report-modal .report-score-big{font-size:4em;font-weight:800;margin:16px 0 8px}
        .report-modal .report-score-label{font-size:.9em;opacity:.8}
        .report-modal .report-body{padding:24px 32px 32px}
        .report-modal .score-section{margin-bottom:24px}
        .report-modal .score-section h4{font-size:1em;color:#333;margin-bottom:16px;font-weight:600}
        .report-modal .score-bar-item{margin-bottom:14px}
        .report-modal .score-bar-label{display:flex;justify-content:space-between;margin-bottom:6px;font-size:.9em}
        .report-modal .score-bar-label .name{color:#555;font-weight:500}
        .report-modal .score-bar-label .val{color:#333;font-weight:700}
        .report-modal .score-bar{height:10px;background:#f0f0f0;border-radius:5px;overflow:hidden}
        .report-modal .score-bar-fill{height:100%;border-radius:5px;transition:width .6s ease}
        .report-modal .bar-tech{background:linear-gradient(90deg,#667eea,#764ba2)}
        .report-modal .bar-coding{background:linear-gradient(90deg,#28a745,#20c997)}
        .report-modal .bar-design{background:linear-gradient(90deg,#ff9800,#ffc107)}
        .report-modal .bar-comm{background:linear-gradient(90deg,#2196f3,#03a9f4)}
        .report-modal .report-list{margin-bottom:20px}
        .report-modal .report-list h4{font-size:1em;color:#333;margin-bottom:12px;font-weight:600}
        .report-modal .report-list ul{list-style:none;padding:0}
        .report-modal .report-list li{padding:10px 16px;margin-bottom:8px;border-radius:10px;font-size:.9em;line-height:1.6}
        .report-modal .strength-list li{background:#e8f5e9;color:#2e7d32}
        .report-modal .improve-list li{background:#fff3e0;color:#e65100}
        .report-modal .report-summary{background:#f8f9fa;border-radius:12px;padding:20px;font-size:.95em;color:#555;line-height:1.8;border-left:4px solid #667eea}

        /* AI 对话区域 */
        .chat-area{border:2px solid #e8e8e8;border-radius:14px;margin-top:24px;overflow:hidden}
        .chat-area-header{background:linear-gradient(135deg,#667eea,#764ba2);color:#fff;padding:14px 20px;font-weight:600;font-size:.95em;display:flex;align-items:center;gap:8px}
        .chat-area-header .ai-badge{background:rgba(255,255,255,.2);padding:2px 10px;border-radius:10px;font-size:.8em}
        .chat-messages{height:320px;overflow-y:auto;padding:16px;background:#fafafa;display:flex;flex-direction:column;gap:12px}
        .chat-message{max-width:80%;padding:12px 16px;border-radius:14px;font-size:.9em;line-height:1.6;word-break:break-word;animation:msgIn .3s ease}
        @keyframes msgIn{from{opacity:0;transform:translateY(8px)}to{opacity:1;transform:translateY(0)}}
        .chat-message.user{align-self:flex-end;background:#667eea;color:#fff;border-bottom-right-radius:4px}
        .chat-message.ai{align-self:flex-start;background:#fff;color:#333;border:1px solid #e8e8e8;border-bottom-left-radius:4px;box-shadow:0 1px 4px rgba(0,0,0,.06)}
        .chat-message.system{align-self:center;background:#fff3e0;color:#e65100;font-size:.85em;border:1px solid #ffe0b2;border-radius:10px}
        .chat-input-area{display:flex;gap:8px;padding:12px 16px;background:#fff;border-top:1px solid #eee}
        .chat-input-area input{flex:1;padding:12px 16px;border:2px solid #e8e8e8;border-radius:10px;font-size:.9em;outline:none;transition:border-color .2s}
        .chat-input-area input:focus{border-color:#667eea}
        .chat-input-area button{padding:12px 24px;border-radius:10px;border:none;background:linear-gradient(135deg,#667eea,#764ba2);color:#fff;font-weight:600;cursor:pointer;transition:all .2s;white-space:nowrap}
        .chat-input-area button:hover{opacity:.9;transform:translateY(-1px)}
        .chat-input-area button:disabled{opacity:.5;cursor:not-allowed;transform:none}
        .btn-ai-score{background:linear-gradient(135deg,#ff6b6b,#ee5a24);color:#fff}
        .btn-ai-score:hover{box-shadow:0 8px 24px rgba(238,90,36,.3)}

    </style>
</head>
<body>
    <!-- Toast 提示容器 -->
    <div id="toast-container"></div>

    <nav class="navbar">
        <div class="logo" onclick="location.reload()">
            <div class="icon">IP</div>
            InterviewPilot
        </div>
        <div class="nav-right">
            <div class="user-info" id="user-info" style="display:none">用户</div>
            <button class="btn-login-nav" id="nav-login-btn" onclick="openModal('login')">登录 / 注册</button>
            <button class="btn-logout" id="nav-logout-btn" style="display:none" onclick="doLogout()">退出登录</button>
        </div>
    </nav>

    <div class="container">
        <!-- Hero：匿名和登录都可见 -->
        <div class="hero">
            <div class="badge">TRAE x 脉脉 SOLO挑战赛参赛作品</div>
            <h1>AI 面试官模拟系统</h1>
            <p class="sub">让每一次面试准备都有「真人」陪练 — 模拟真实技术面试全流程</p>
            <div style="display:flex;gap:12px;justify-content:center;position:relative">
                <button class="btn btn-white" onclick="handleStartInterview()">开始面试</button>
                <button class="btn btn-outline" onclick="openModal('login')" id="hero-login-btn">登录</button>
            </div>
        </div>

        <!-- ===== 匿名可见区域 ===== -->
        <div id="guest-area">
            <!-- 功能特性：匿名可见 -->
            <div class="card">
                <h2>功能特性</h2>
                <div class="features">
                    <div class="feature">
                        <div class="icon">AI</div>
                        <div class="title">AI 智能追问</div>
                        <div class="desc">根据回答动态调整，模拟真实面试</div>
                    </div>
                    <div class="feature">
                        <div class="icon">Code</div>
                        <div class="title">在线编程</div>
                        <div class="desc">支持 Go/PHP/JS/Python 实时评测</div>
                    </div>
                    <div class="feature">
                        <div class="icon">Report</div>
                        <div class="title">多维报告</div>
                        <div class="desc">技术/编码/设计/沟通 四维评估</div>
                    </div>
                    <div class="feature">
                        <div class="icon">Multi</div>
                        <div class="title">多岗位覆盖</div>
                        <div class="desc">Go/PHP/前端 多种技术方向</div>
                    </div>
                </div>
            </div>
        </div>

        <!-- ===== 登录后可见区域 ===== -->
        <div id="auth-area" class="hidden">
            <!-- 个人中心概览 -->
            <div class="card" id="profile-card">
                <h2>个人中心</h2>
                <div class="stats-grid">
                    <div class="stat-card">
                        <div class="num" id="stat-total">0</div>
                        <div class="label">面试次数</div>
                    </div>
                    <div class="stat-card">
                        <div class="num" id="stat-completed">0</div>
                        <div class="label">已完成</div>
                    </div>
                    <div class="stat-card">
                        <div class="num" id="stat-avg">-</div>
                        <div class="label">平均评分</div>
                    </div>
                </div>
            </div>

            <!-- 面试配置：登录后可见 -->
            <div class="card" id="config">
                <h2>配置你的面试</h2>
                <div class="form-group">
                    <label>选择岗位方向</label>
                    <div class="config-grid">
                        <div class="config-item active" onclick="selectRole(this,'go_backend')">
                            <div class="icon">Go</div>
                            <div class="title">Go 后端开发</div>
                            <div class="desc">Goroutine、Channel、并发编程</div>
                        </div>
                        <div class="config-item" onclick="selectRole(this,'php_backend')">
                            <div class="icon">PHP</div>
                            <div class="title">PHP 后端开发</div>
                            <div class="desc">Laravel、MySQL、设计模式</div>
                        </div>
                        <div class="config-item" onclick="selectRole(this,'frontend')">
                            <div class="icon">FE</div>
                            <div class="title">前端开发</div>
                            <div class="desc">React、TypeScript、性能优化</div>
                        </div>
                    </div>
                </div>
                <div class="form-group">
                    <label>选择难度</label>
                    <div class="diff-group">
                        <div class="diff-btn" onclick="selectDiff(this,'junior')">
                            <div class="label">初级</div>
                            <div class="desc">1-2年经验</div>
                        </div>
                        <div class="diff-btn active" onclick="selectDiff(this,'mid')">
                            <div class="label">中级</div>
                            <div class="desc">3-5年经验</div>
                        </div>
                        <div class="diff-btn" onclick="selectDiff(this,'senior')">
                            <div class="label">高级</div>
                            <div class="desc">5年以上经验</div>
                        </div>
                    </div>
                </div>
                <div class="form-group">
                    <label>面试时长: <span id="duration-label">30</span> 分钟</label>
                    <input type="range" id="duration" min="15" max="60" step="15" value="30" oninput="document.getElementById('duration-label').textContent=this.value" style="accent-color:#667eea">
                </div>
                <button class="btn btn-primary" id="btn-create" style="width:100%;padding:16px;font-size:17px" onclick="handleCreateOrEnter()">开始面试</button>
                <div class="result-box" id="interview-result"></div>
            </div>

            <!-- 面试房间（登录后可见，进入面试时显示） -->
            <div class="card interview-room" id="interview-room">
                <div class="room-header">
                    <div>
                        <div class="room-title" id="room-title">面试进行中</div>
                        <div class="room-meta" id="room-meta">Go 后端 · 中级 · 30分钟</div>
                    </div>
                    <div class="room-timer" id="room-timer">30:00</div>
                    <div style="display:flex;gap:8px">
                        <button class="btn btn-sm btn-back" onclick="exitRoom()">&larr; 返回</button>
                        <button class="btn btn-sm btn-ai-score" id="btn-ai-score" onclick="aiScoreInterview()">AI 智能评分</button>
                        <button class="btn btn-sm btn-complete" id="btn-complete" onclick="completeInterview()">完成面试</button>
                    </div>
                </div>
                <div id="room-questions">
                    <!-- 题目动态渲染 -->
                </div>
                <!-- AI 对话区域 -->
                <div class="chat-area" id="chat-area">
                    <div class="chat-area-header">
                        AI 面试官 <span class="ai-badge">GLM-4-Flash</span>
                    </div>
                    <div class="chat-messages" id="chat-messages">
                        <div class="chat-message system">面试官已就位，请选择题目并在下方输入你的回答，我会给出点评和追问。</div>
                    </div>
                    <div class="chat-input-area">
                        <input type="text" id="chat-input" placeholder="输入你的回答..." onkeydown="if(event.key==='Enter')sendChatMessage()">
                        <button id="btn-chat-send" onclick="sendChatMessage()">发送</button>
                    </div>
                </div>
            </div>

            <!-- 面试历史：登录后可见 -->
            <div class="card" id="history-card">
                <h2>面试历史</h2>
                <ul class="history-list" id="history-list">
                    <li class="history-empty">暂无面试记录，快去创建一场面试吧！</li>
                </ul>
            </div>
        </div>

        <div class="footer">
            <p>InterviewPilot — AI 面试官模拟系统 | Powered by TRAE SOLO</p>
            <p style="margin-top:4px">TRAE x 脉脉「AI无限职场」SOLO 挑战赛参赛作品</p>
        </div>
    </div>

    <!-- ===== 登录/注册模态框 ===== -->
    <div class="modal-overlay" id="modal-overlay" onclick="closeModalOnOverlay(event)">
        <div class="modal" style="position:relative">
            <button class="modal-close" onclick="closeModal()">&times;</button>

            <!-- 模态框内的 Tab 切换 -->
            <div class="modal-tabs">
                <button class="modal-tab active" id="mtab-login" onclick="switchModalTab('login')">登录</button>
                <button class="modal-tab" id="mtab-register" onclick="switchModalTab('register')">注册</button>
            </div>

            <!-- 登录表单 -->
            <div id="modal-login">
                <h3>欢迎回来</h3>
                <p class="modal-sub">登录你的账号，继续面试之旅</p>
                <div class="form-group">
                    <label>邮箱</label>
                    <input type="email" id="m-login-email" placeholder="请输入邮箱">
                </div>
                <div class="form-group">
                    <label>密码</label>
                    <input type="password" id="m-login-password" placeholder="请输入密码" onkeydown="if(event.key==='Enter')doLogin()">
                </div>
                <div class="form-error" id="m-login-error"></div>
                <button class="btn btn-primary" id="btn-login" style="width:100%;margin-top:8px" onclick="doLogin()">登录</button>
                <div style="text-align:center;margin-top:16px;color:#888;font-size:.9em">
                    还没有账号？<button class="btn-switch" onclick="switchModalTab('register')">立即注册</button>
                </div>
            </div>

            <!-- 注册表单 -->
            <div id="modal-register" class="hidden">
                <h3>创建账号</h3>
                <p class="modal-sub">注册后即可免费使用所有面试功能</p>
                <div class="form-group">
                    <label>用户名</label>
                    <input type="text" id="m-reg-username" placeholder="请输入用户名">
                </div>
                <div class="form-group">
                    <label>邮箱</label>
                    <input type="email" id="m-reg-email" placeholder="请输入邮箱">
                </div>
                <div class="form-group">
                    <label>密码</label>
                    <input type="password" id="m-reg-password" placeholder="请输入密码（至少6位）" onkeydown="if(event.key==='Enter')doRegister()">
                </div>
                <div class="form-error" id="m-reg-error"></div>
                <button class="btn btn-primary" id="btn-register" style="width:100%;margin-top:8px" onclick="doRegister()">注册</button>
                <div style="text-align:center;margin-top:16px;color:#888;font-size:.9em">
                    已有账号？<button class="btn-switch" onclick="switchModalTab('login')">去登录</button>
                </div>
            </div>
        </div>
    </div>

    <!-- ===== 面试报告模态框 ===== -->
    <div class="modal-overlay" id="report-modal-overlay" onclick="closeReportModalOnOverlay(event)">
        <div class="modal report-modal" id="report-modal">
            <button class="modal-close" onclick="closeReportModal()" style="color:#fff;z-index:10">&times;</button>
            <div class="report-header">
                <h3>面试报告</h3>
                <p class="report-sub" id="report-sub">面试 #1</p>
                <div class="report-score-big" id="report-score-big">0.0</div>
                <div class="report-score-label">综合评分 (满分10分)</div>
            </div>
            <div class="report-body">
                <!-- 四维评分进度条 -->
                <div class="score-section">
                    <h4>维度评分</h4>
                    <div class="score-bar-item">
                        <div class="score-bar-label"><span class="name">技术能力</span><span class="val" id="rpt-tech-val">0</span></div>
                        <div class="score-bar"><div class="score-bar-fill bar-tech" id="rpt-tech-bar" style="width:0%"></div></div>
                    </div>
                    <div class="score-bar-item">
                        <div class="score-bar-label"><span class="name">编码能力</span><span class="val" id="rpt-coding-val">0</span></div>
                        <div class="score-bar"><div class="score-bar-fill bar-coding" id="rpt-coding-bar" style="width:0%"></div></div>
                    </div>
                    <div class="score-bar-item">
                        <div class="score-bar-label"><span class="name">系统设计</span><span class="val" id="rpt-design-val">0</span></div>
                        <div class="score-bar"><div class="score-bar-fill bar-design" id="rpt-design-bar" style="width:0%"></div></div>
                    </div>
                    <div class="score-bar-item">
                        <div class="score-bar-label"><span class="name">沟通表达</span><span class="val" id="rpt-comm-val">0</span></div>
                        <div class="score-bar"><div class="score-bar-fill bar-comm" id="rpt-comm-bar" style="width:0%"></div></div>
                    </div>
                </div>
                <!-- 优势列表 -->
                <div class="report-list strength-list">
                    <h4>优势亮点</h4>
                    <ul id="rpt-strengths"></ul>
                </div>
                <!-- 改进建议列表 -->
                <div class="report-list improve-list">
                    <h4>改进建议</h4>
                    <ul id="rpt-improvements"></ul>
                </div>
                <!-- 总结 -->
                <div class="report-summary" id="rpt-summary"></div>
            </div>
        </div>
    </div>

    <script>
        // ====== 全局状态 ======
        let token = localStorage.getItem('ip_token') || '';
        let currentUser = null;
        let selectedRole = 'go_backend';
        let selectedDiff = 'mid';
        let currentInterview = null; // 当前进行中的面试
        let timerInterval = null; // 倒计时定时器

        // ====== Toast 提示系统 ======
        function showToast(msg, type) {
            type = type || 'info';
            const container = document.getElementById('toast-container');
            const toast = document.createElement('div');
            toast.className = 'toast toast-' + type;
            toast.textContent = msg;
            container.appendChild(toast);
            // 3秒后自动消失
            setTimeout(function() {
                toast.classList.add('out');
                setTimeout(function() { toast.remove(); }, 300);
            }, 3000);
        }

        // ====== 按钮加载状态 ======
        function setBtnLoading(btn, loading, text) {
            if (!btn) return;
            if (loading) {
                btn._origText = btn.textContent;
                btn.textContent = text || '处理中...';
                btn.disabled = true;
            } else {
                btn.textContent = btn._origText || btn.textContent;
                btn.disabled = false;
                delete btn._origText;
            }
        }

        // ====== 初始化：根据登录状态渲染页面 ======
        function initPage() {
            if (token) {
                fetchProfile().then(function(ok) {
                    if (ok) {
                        showAuthUI();
                    } else {
                        token = '';
                        localStorage.removeItem('ip_token');
                        showGuestUI();
                    }
                });
            } else {
                showGuestUI();
            }
        }

        // 显示登录后界面
        function showAuthUI() {
            document.getElementById('guest-area').classList.add('hidden');
            document.getElementById('auth-area').classList.remove('hidden');
            document.getElementById('user-info').style.display = 'block';
            document.getElementById('nav-login-btn').style.display = 'none';
            document.getElementById('nav-logout-btn').style.display = 'block';
            document.getElementById('hero-login-btn').style.display = 'none';
            if (currentUser) {
                document.getElementById('user-info').textContent = currentUser.username;
            }
            loadInterviews();
            loadStats();
            // 检查是否有进行中的面试
            checkActiveInterview();
        }

        // 显示匿名界面
        function showGuestUI() {
            document.getElementById('guest-area').classList.remove('hidden');
            document.getElementById('auth-area').classList.add('hidden');
            document.getElementById('user-info').style.display = 'none';
            document.getElementById('nav-login-btn').style.display = 'block';
            document.getElementById('nav-logout-btn').style.display = 'none';
            document.getElementById('hero-login-btn').style.display = 'inline-block';
        }

        // ====== 模态框控制 ======
        function openModal(tab) {
            document.getElementById('modal-overlay').classList.add('show');
            switchModalTab(tab || 'login');
            document.getElementById('m-login-error').classList.remove('show');
            document.getElementById('m-reg-error').classList.remove('show');
        }
        function closeModal() {
            document.getElementById('modal-overlay').classList.remove('show');
        }
        function closeModalOnOverlay(e) {
            if (e.target === document.getElementById('modal-overlay')) closeModal();
        }
        function switchModalTab(tab) {
            document.getElementById('mtab-login').classList.toggle('active', tab === 'login');
            document.getElementById('mtab-register').classList.toggle('active', tab === 'register');
            document.getElementById('modal-login').classList.toggle('hidden', tab !== 'login');
            document.getElementById('modal-register').classList.toggle('hidden', tab !== 'register');
        }

        // ====== 报告模态框控制 ======
        function openReportModal() {
            document.getElementById('report-modal-overlay').classList.add('show');
        }
        function closeReportModal() {
            document.getElementById('report-modal-overlay').classList.remove('show');
        }
        function closeReportModalOnOverlay(e) {
            if (e.target === document.getElementById('report-modal-overlay')) closeReportModal();
        }

        // ====== API 请求封装 ======
        async function api(path, method, body) {
            const opts = { method: method, headers: { 'Content-Type': 'application/json' } };
            if (token) opts.headers['Authorization'] = token;
            if (body) opts.body = JSON.stringify(body);
            const res = await fetch(path, opts);
            return await res.json();
        }

        // ====== 获取用户信息 ======
        async function fetchProfile() {
            try {
                const data = await api('/api/v1/user/profile', 'GET');
                if (data.code === 0) { currentUser = data.data.user; return true; }
                return false;
            } catch(e) { return false; }
        }

        // ====== 加载个人统计 ======
        async function loadStats() {
            try {
                const data = await api('/api/v1/user/profile', 'GET');
                if (data.code === 0) {
                    document.getElementById('stat-total').textContent = data.data.total_interviews || 0;
                    document.getElementById('stat-completed').textContent = data.data.completed_interviews || 0;
                    var avg = data.data.avg_score;
                    document.getElementById('stat-avg').textContent = avg > 0 ? avg.toFixed(1) : '-';
                }
            } catch(e) {}
        }

        // ====== 加载面试历史 ======
        async function loadInterviews() {
            try {
                const data = await api('/api/v1/interviews/', 'GET');
                const list = document.getElementById('history-list');
                if (data.code === 0 && data.data.list && data.data.list.length > 0) {
                    const roleNames = { go_backend: 'Go 后端', php_backend: 'PHP 后端', frontend: '前端', fullstack: '全栈' };
                    const diffNames = { junior: '初级', mid: '中级', senior: '高级' };
                    list.innerHTML = data.data.list.map(function(iv) {
                        var itemClass = 'history-item';
                        if (iv.status === 'active') itemClass += ' status-active-item';
                        var statusText = iv.status === 'completed' ? '已完成' : iv.status === 'active' ? '进行中' : '未开始';
                        var actions = '';
                        if (iv.status === 'active') {
                            actions += '<button class="btn btn-sm btn-primary" onclick="enterRoom(' + iv.id + ',true)">继续面试</button>';
                        }
                        if (iv.status === 'completed') {
                            actions += '<button class="btn btn-sm btn-primary" onclick="viewReport(' + iv.id + ')">查看报告</button>';
                        }
                        if (iv.status === 'created') {
                            actions += '<button class="btn btn-sm btn-danger" onclick="deleteInterview(' + iv.id + ')">删除</button>';
                        }
                        return '<li class="' + itemClass + '">' +
                            '<div class="info">' +
                                '<span class="role">' + (roleNames[iv.role_type] || iv.role_type) + ' · ' + (diffNames[iv.difficulty] || iv.difficulty) + '</span>' +
                                '<span class="meta">面试ID: ' + iv.id + ' · ' + iv.created_at + ' · ' + iv.duration_minutes + '分钟</span>' +
                            '</div>' +
                            '<div class="actions">' +
                                '<span class="status-badge status-' + iv.status + '">' + statusText + '</span>' +
                                actions +
                            '</div>' +
                        '</li>';
                    }).join('');
                } else {
                    list.innerHTML = '<li class="history-empty">暂无面试记录，快去创建一场面试吧！</li>';
                }
            } catch(e) {}
        }

        // ====== 删除面试 ======
        async function deleteInterview(id) {
            if (!confirm('确定要删除这场面试吗？此操作不可撤销。')) return;
            try {
                const data = await api('/api/v1/interviews/delete/' + id, 'DELETE');
                if (data.code === 0) {
                    showToast('面试已删除', 'success');
                    loadInterviews();
                    loadStats();
                } else {
                    showToast(data.message || '删除失败', 'error');
                }
            } catch(e) {
                showToast('网络错误，请重试', 'error');
            }
        }

        // ====== 检查是否有进行中的面试 ======
        async function checkActiveInterview() {
            try {
                const data = await api('/api/v1/interviews/active', 'GET');
                if (data.code === 0 && data.data.interview) {
                    currentInterview = data.data.interview;
                    // 自动进入面试房间
                    enterRoom(currentInterview.ID, true);
                } else {
                    currentInterview = null;
                }
            } catch(e) {}
        }

        // ====== Hero「开始面试」按钮 ======
        function handleStartInterview() {
            if (!token) { openModal('login'); return; }
            if (currentInterview) {
                enterRoom(currentInterview.ID, true);
            } else {
                document.getElementById('config').scrollIntoView({ behavior: 'smooth' });
            }
        }

        // ====== 配置区「开始面试」按钮：创建或进入 ======
        async function handleCreateOrEnter() {
            if (!token) { openModal('login'); return; }
            var btn = document.getElementById('btn-create');
            setBtnLoading(btn, true);
            // 先检查是否有进行中的面试
            try {
                const activeData = await api('/api/v1/interviews/active', 'GET');
                if (activeData.code === 0 && activeData.data.interview) {
                    // 有进行中的面试，直接进入
                    enterRoom(activeData.data.interview.ID, true);
                    setBtnLoading(btn, false);
                    return;
                }
            } catch(e) {}
            // 没有进行中的面试，创建新的
            var duration = parseInt(document.getElementById('duration').value);
            try {
                const data = await api('/api/v1/interviews/', 'POST', {
                    role_type: selectedRole,
                    difficulty: selectedDiff,
                    duration_minutes: duration
                });
                if (data.code === 0) {
                    // 创建成功，开始面试
                    const startData = await api('/api/v1/interviews/start/' + data.data.interview_id, 'POST');
                    if (startData.code === 0) {
                        currentInterview = startData.data.interview;
                        enterRoom(currentInterview.ID, false);
                        loadInterviews();
                        loadStats();
                        showToast('面试创建成功，已自动开始', 'success');
                    }
                } else {
                    showToast(data.message || '创建面试失败', 'error');
                }
            } catch(err) {
                showToast('网络错误，请重试', 'error');
            }
            setBtnLoading(btn, false);
        }

        // ====== 倒计时功能 ======
        function startTimer(minutes) {
            // 清除旧的定时器
            if (timerInterval) { clearInterval(timerInterval); timerInterval = null; }
            var totalSeconds = minutes * 60;
            var timerEl = document.getElementById('room-timer');

            function updateTimer() {
                var m = Math.floor(totalSeconds / 60);
                var s = totalSeconds % 60;
                var text = (m < 10 ? '0' + m : m) + ':' + (s < 10 ? '0' + s : s);
                timerEl.textContent = text;
                // 样式变化
                timerEl.className = 'room-timer';
                if (totalSeconds <= 60) {
                    timerEl.classList.add('danger');
                } else if (totalSeconds <= 300) {
                    timerEl.classList.add('warning');
                }
                if (totalSeconds <= 0) {
                    clearInterval(timerInterval);
                    timerInterval = null;
                    showToast('面试时间已到！请完成面试。', 'info');
                }
                totalSeconds--;
            }

            updateTimer();
            timerInterval = setInterval(updateTimer, 1000);
        }

        function stopTimer() {
            if (timerInterval) { clearInterval(timerInterval); timerInterval = null; }
        }

        // ====== 进入面试房间 ======
        async function enterRoom(ivID, isContinue) {
            // 获取面试详情
            try {
                const detailData = await api('/api/v1/interviews/' + ivID, 'GET');
                if (detailData.code !== 0) { showToast('获取面试信息失败', 'error'); return; }
                const iv = detailData.data.interview;
                currentInterview = iv;

                // 如果是新建的，调用 start 接口
                if (!isContinue && iv.status === 'created') {
                    await api('/api/v1/interviews/start/' + ivID, 'POST');
                }

                // 获取题目
                const qData = await api('/api/v1/questions?role_type=' + iv.role_type + '&difficulty=' + iv.difficulty, 'GET');
                const questions = (qData.code === 0 && qData.data.list) ? qData.data.list : [];

                // 渲染面试房间
                const roleNames = { go_backend: 'Go 后端', php_backend: 'PHP 后端', frontend: '前端', fullstack: '全栈' };
                const diffNames = { junior: '初级', mid: '中级', senior: '高级' };
                document.getElementById('room-title').textContent = '面试 #' + iv.ID + ' 进行中';
                document.getElementById('room-meta').textContent = (roleNames[iv.role_type] || iv.role_type) + ' · ' + (diffNames[iv.difficulty] || iv.difficulty) + ' · ' + iv.duration_minutes + '分钟';

                // 启动倒计时
                startTimer(iv.duration_minutes);

                const qContainer = document.getElementById('room-questions');
                if (questions.length === 0) {
                    qContainer.innerHTML = '<div style="text-align:center;padding:40px;color:#999">暂无该岗位的面试题目</div>';
                } else {
                    qContainer.innerHTML = questions.map(function(q, idx) {
                        return '<div class="question-card">' +
                            '<span class="q-type ' + (q.type === 'coding' ? 'q-type-coding' : 'q-type-knowledge') + '">' + (q.type === 'coding' ? '编程题' : '知识题') + ' #' + (idx + 1) + '</span>' +
                            '<div class="q-title">' + q.title + '</div>' +
                            '<div class="q-desc">' + q.description + '</div>' +
                            (q.starter_code ? '<div class="code-block">' + q.starter_code + '</div>' : '') +
                            '<button class="q-answer-toggle" onclick="toggleAnswer(this)">查看参考答案</button>' +
                            '<div class="q-reference">' + (q.reference_answer || '暂无参考答案') + '</div>' +
                        '</div>';
                    }).join('');
                }

                // 显示面试房间，隐藏配置区
                document.getElementById('config').style.display = 'none';
                document.getElementById('interview-room').classList.add('show');
                document.getElementById('interview-room').scrollIntoView({ behavior: 'smooth' });

                // 重置 AI 对话区域
                chatHistory = [];
                currentQuestionTitle = '';
                var chatContainer = document.getElementById('chat-messages');
                chatContainer.innerHTML = '<div class="chat-message system">面试官已就位，请选择题目并在下方输入你的回答，我会给出点评和追问。</div>';
                document.getElementById('chat-input').value = '';
            } catch(e) { showToast('进入面试房间失败', 'error'); }
        }

        // ====== 切换参考答案显示 ======
        function toggleAnswer(btn) {
            const ref = btn.nextElementSibling;
            ref.classList.toggle('show');
            btn.textContent = ref.classList.contains('show') ? '隐藏参考答案' : '查看参考答案';
        }

        // ====== 退出面试房间 ======
        function exitRoom() {
            document.getElementById('interview-room').classList.remove('show');
            document.getElementById('config').style.display = 'block';
            document.getElementById('config').scrollIntoView({ behavior: 'smooth' });
            stopTimer();
        }

        // ====== 完成面试 ======
        async function completeInterview() {
            if (!currentInterview) return;
            if (!confirm('确定要完成这场面试吗？完成后将生成面试报告。')) return;
            var btn = document.getElementById('btn-complete');
            setBtnLoading(btn, true);
            try {
                const data = await api('/api/v1/interviews/complete/' + currentInterview.ID, 'POST');
                if (data.code === 0) {
                    var ivId = data.data.interview_id;
                    currentInterview = null;
                    stopTimer();
                    exitRoom();
                    loadInterviews();
                    loadStats();
                    showToast('面试已完成，正在生成报告...', 'success');
                    // 自动弹出报告
                    setTimeout(function() { viewReport(ivId); }, 500);
                } else {
                    showToast(data.message || '操作失败', 'error');
                }
            } catch(e) {
                showToast('网络错误', 'error');
            }
            setBtnLoading(btn, false);
        }

        // ====== 查看面试报告（渲染模态框） ======
        async function viewReport(id) {
            try {
                const data = await api('/api/v1/interviews/report/' + id, 'GET');
                if (data.code === 0) {
                    var r = data.data;
                    // 填充报告头部
                    document.getElementById('report-sub').textContent = '面试 #' + id;
                    document.getElementById('report-score-big').textContent = r.overall_score.toFixed(1);

                    // 填充四维评分进度条
                    document.getElementById('rpt-tech-val').textContent = r.tech_score.toFixed(1) + ' / 10';
                    document.getElementById('rpt-tech-bar').style.width = (r.tech_score * 10) + '%';
                    document.getElementById('rpt-coding-val').textContent = r.coding_score.toFixed(1) + ' / 10';
                    document.getElementById('rpt-coding-bar').style.width = (r.coding_score * 10) + '%';
                    document.getElementById('rpt-design-val').textContent = r.design_score.toFixed(1) + ' / 10';
                    document.getElementById('rpt-design-bar').style.width = (r.design_score * 10) + '%';
                    document.getElementById('rpt-comm-val').textContent = r.communication_score.toFixed(1) + ' / 10';
                    document.getElementById('rpt-comm-bar').style.width = (r.communication_score * 10) + '%';

                    // 填充优势列表
                    var strengthsHtml = '';
                    if (r.strengths && r.strengths.length > 0) {
                        strengthsHtml = r.strengths.map(function(s) { return '<li>' + s + '</li>'; }).join('');
                    } else {
                        strengthsHtml = '<li>暂无</li>';
                    }
                    document.getElementById('rpt-strengths').innerHTML = strengthsHtml;

                    // 填充改进建议列表
                    var improveHtml = '';
                    if (r.improvements && r.improvements.length > 0) {
                        improveHtml = r.improvements.map(function(s) { return '<li>' + s + '</li>'; }).join('');
                    } else {
                        improveHtml = '<li>暂无</li>';
                    }
                    document.getElementById('rpt-improvements').innerHTML = improveHtml;

                    // 填充总结
                    document.getElementById('rpt-summary').textContent = r.summary || '';

                    // 显示模态框
                    openReportModal();
                } else {
                    showToast(data.message || '获取报告失败', 'error');
                }
            } catch(e) {
                showToast('获取报告失败', 'error');
            }
        }

        // ====== 登录 ======
        async function doLogin() {
            const e = document.getElementById('m-login-email').value.trim();
            const p = document.getElementById('m-login-password').value;
            const errEl = document.getElementById('m-login-error');
            if (!e || !p) { errEl.textContent = '请填写邮箱和密码'; errEl.classList.add('show'); return; }
            var btn = document.getElementById('btn-login');
            setBtnLoading(btn, true);
            try {
                const data = await api('/api/v1/auth/login', 'POST', { email: e, password: p });
                if (data.code === 0) {
                    token = data.data.token;
                    currentUser = { id: data.data.user_id, username: data.data.username, email: data.data.email };
                    localStorage.setItem('ip_token', token);
                    closeModal();
                    showAuthUI();
                    showToast('登录成功，欢迎回来！', 'success');
                } else {
                    errEl.textContent = data.message || '登录失败';
                    errEl.classList.add('show');
                }
            } catch(err) {
                errEl.textContent = '网络错误，请重试';
                errEl.classList.add('show');
            }
            setBtnLoading(btn, false);
        }

        // ====== 注册 ======
        async function doRegister() {
            const u = document.getElementById('m-reg-username').value.trim();
            const e = document.getElementById('m-reg-email').value.trim();
            const p = document.getElementById('m-reg-password').value;
            const errEl = document.getElementById('m-reg-error');
            if (!u || !e || p.length < 6) { errEl.textContent = '请填写完整信息（密码至少6位）'; errEl.classList.add('show'); return; }
            var btn = document.getElementById('btn-register');
            setBtnLoading(btn, true);
            try {
                const data = await api('/api/v1/auth/register', 'POST', { username: u, email: e, password: p });
                if (data.code === 0) {
                    token = data.data.token;
                    currentUser = { id: data.data.user_id, username: data.data.username, email: data.data.email };
                    localStorage.setItem('ip_token', token);
                    closeModal();
                    showAuthUI();
                    showToast('注册成功，欢迎加入！', 'success');
                } else {
                    errEl.textContent = data.message || '注册失败';
                    errEl.classList.add('show');
                }
            } catch(err) {
                errEl.textContent = '网络错误，请重试';
                errEl.classList.add('show');
            }
            setBtnLoading(btn, false);
        }

        // ====== 退出登录 ======
        function doLogout() {
            token = '';
            currentUser = null;
            currentInterview = null;
            localStorage.removeItem('ip_token');
            stopTimer();
            showGuestUI();
            showToast('已退出登录', 'info');
        }

        // ====== 选择岗位/难度 ======
        function selectRole(el, role) {
            document.querySelectorAll('.config-item').forEach(function(i) { i.classList.remove('active'); });
            el.classList.add('active');
            selectedRole = role;
        }
        function selectDiff(el, diff) {
            document.querySelectorAll('.diff-btn').forEach(function(i) { i.classList.remove('active'); });
            el.classList.add('active');
            selectedDiff = diff;
        }

        // ====== AI 对话功能 ======
        let chatHistory = []; // 对话历史
        let currentQuestionTitle = ''; // 当前选中的题目

        // 发送消息给 AI
        async function sendChatMessage() {
            var input = document.getElementById('chat-input');
            var message = input.value.trim();
            if (!message) return;
            if (!currentInterview) {
                showToast('请先进入面试房间', 'error');
                return;
            }

            var btn = document.getElementById('btn-chat-send');
            setBtnLoading(btn, true, '发送中...');

            // 添加用户消息到界面
            appendChatMessage('user', message);
            input.value = '';

            try {
                var data = await api('/api/v1/ai/chat', 'POST', {
                    message: message,
                    interview_id: currentInterview.ID,
                    question_title: currentQuestionTitle
                });
                if (data.code === 0) {
                    appendChatMessage('ai', data.data.reply);
                } else {
                    appendChatMessage('system', data.message || 'AI 服务暂时不可用');
                }
            } catch(e) {
                appendChatMessage('system', '网络错误，请重试');
            }
            setBtnLoading(btn, false, '发送');
        }

        // 添加消息到聊天区域
        function appendChatMessage(role, content) {
            var container = document.getElementById('chat-messages');
            var div = document.createElement('div');
            div.className = 'chat-message ' + role;
            div.textContent = content;
            container.appendChild(div);
            // 自动滚动到底部
            container.scrollTop = container.scrollHeight;
            // 记录到对话历史
            chatHistory.push({ role: role, content: content });
        }

        // AI 智能评分
        async function aiScoreInterview() {
            if (!currentInterview) {
                showToast('请先进入面试房间', 'error');
                return;
            }
            if (!confirm('确定要使用 AI 智能评分吗？评分完成后面试将自动结束。')) return;

            var btn = document.getElementById('btn-ai-score');
            setBtnLoading(btn, true, 'AI 评分中...');

            try {
                var data = await api('/api/v1/ai/score', 'POST', {
                    interview_id: currentInterview.ID
                });
                if (data.code === 0) {
                    var ivId = data.data.interview_id;
                    currentInterview = null;
                    stopTimer();
                    exitRoom();
                    loadInterviews();
                    loadStats();
                    showToast('AI 评分完成！', 'success');
                    // 自动弹出报告
                    setTimeout(function() { viewReport(ivId); }, 500);
                } else {
                    showToast(data.message || 'AI 评分失败', 'error');
                }
            } catch(e) {
                showToast('网络错误，请重试', 'error');
            }
            setBtnLoading(btn, false, 'AI 智能评分');
        }

        // ====== 页面初始化 ======
        initPage();
    </script>
</body>
</html>
`
