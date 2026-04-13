package handler

import (
	"interview-pilot/internal/pkg/response"
	"interview-pilot/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	userService *service.UserService
}

// NewAuthHandler 创建认证处理器实例
func NewAuthHandler() *AuthHandler {
	return &AuthHandler{
		userService: service.NewUserService(),
	}
}

// Register 处理用户注册请求
func (h *AuthHandler) Register(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	user, token, err := h.userService.Register(req.Username, req.Email, req.Password)
	if err != nil {
		response.Error(c, http.StatusConflict, 20001, err.Error())
		return
	}

	response.Success(c, gin.H{
		"user_id":  user.ID,
		"username": user.Username,
		"email":    user.Email,
		"token":    token,
	})
}

// Login 处理用户登录请求
func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	user, token, err := h.userService.Login(req.Email, req.Password)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, 20002, err.Error())
		return
	}

	response.Success(c, gin.H{
		"user_id":  user.ID,
		"username": user.Username,
		"email":    user.Email,
		"token":    token,
	})
}

// InterviewHandler 面试处理器
type InterviewHandler struct {
	interviewService *service.InterviewService
}

// NewInterviewHandler 创建面试处理器实例
func NewInterviewHandler() *InterviewHandler {
	return &InterviewHandler{
		interviewService: service.NewInterviewService(),
	}
}

// Create 处理创建面试请求
func (h *InterviewHandler) Create(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req struct {
		RoleType         string `json:"role_type" binding:"required"`
		Difficulty       string `json:"difficulty" binding:"required"`
		InterviewerStyle string `json:"interviewer_style"`
		DurationMinutes  int    `json:"duration_minutes" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 未指定面试官风格时默认为友好型
	if req.InterviewerStyle == "" {
		req.InterviewerStyle = "friendly"
	}

	interview, err := h.interviewService.Create(userID, req.RoleType, req.Difficulty, req.InterviewerStyle, req.DurationMinutes)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"interview_id": interview.ID,
		"status":       interview.Status,
		"role_type":    interview.RoleType,
		"difficulty":   interview.Difficulty,
	})
}

// List 获取当前用户的面试列表（分页）
func (h *InterviewHandler) List(c *gin.Context) {
	userID := c.GetUint("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	if page < 1 {
		page = 1
	}
	if size < 1 || size > 50 {
		size = 10
	}

	interviews, total, err := h.interviewService.GetByUserID(userID, page, size)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"list":  interviews,
		"total": total,
		"page":  page,
		"size":  size,
	})
}

// GetByID 根据ID获取面试详情（含聊天记录）
func (h *InterviewHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的面试ID")
		return
	}

	interview, err := h.interviewService.GetByID(uint(id))
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	messages, _ := h.interviewService.GetMessages(interview.ID)

	response.Success(c, gin.H{
		"interview": interview,
		"messages":  messages,
	})
}

// GetReport 获取面试评估报告
func (h *InterviewHandler) GetReport(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的面试ID")
		return
	}

	reportService := service.NewReportService()
	report, err := reportService.GetByInterviewID(uint(id))
	if err != nil {
		response.NotFound(c, "报告不存在")
		return
	}

	response.Success(c, report)
}

// QuestionHandler 题目处理器
type QuestionHandler struct {
	questionService *service.QuestionService
}

// NewQuestionHandler 创建题目处理器实例
func NewQuestionHandler() *QuestionHandler {
	return &QuestionHandler{
		questionService: service.NewQuestionService(),
	}
}

// List 获取题目列表（支持按岗位、难度、类型筛选，分页）
func (h *QuestionHandler) List(c *gin.Context) {
	roleType := c.Query("role_type")
	difficulty := c.Query("difficulty")
	qType := c.Query("type")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	if page < 1 {
		page = 1
	}
	if size < 1 || size > 50 {
		size = 10
	}

	questions, total, err := h.questionService.List(roleType, difficulty, qType, page, size)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"list":  questions,
		"total": total,
		"page":  page,
		"size":  size,
	})
}

// CodeHandler 代码执行处理器
type CodeHandler struct {
	runner *service.CodeRunnerService
}

// NewCodeHandler 创建代码执行处理器实例
func NewCodeHandler() *CodeHandler {
	return &CodeHandler{
		runner: service.NewCodeRunnerService(),
	}
}

// Execute 处理代码执行请求
func (h *CodeHandler) Execute(c *gin.Context) {
	var req service.CodeExecutionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	result, err := h.runner.Execute(req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 40003, err.Error())
		return
	}

	response.Success(c, result)
}

// UserHandler 用户处理器
type UserHandler struct {
	userService *service.UserService
}

// NewUserHandler 创建用户处理器实例
func NewUserHandler() *UserHandler {
	return &UserHandler{
		userService: service.NewUserService(),
	}
}

// GetProfile 获取当前用户信息及面试统计
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := c.GetUint("user_id")
	user, err := h.userService.GetProfile(userID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	// 获取面试总数
	_, total, _ := h.userService.GetInterviewHistory(userID, 1, 1)

	response.Success(c, gin.H{
		"user":          user,
		"total_interviews": total,
	})
}
