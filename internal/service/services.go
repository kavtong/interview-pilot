package service

import (
	"encoding/json"
	"fmt"
	"time"

	"interview-pilot/internal/config"
	"interview-pilot/internal/model"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 全局数据库实例
var DB *gorm.DB

// jwtSecret JWT 签名密钥
var jwtSecret = "interview-pilot-secret-key-2026"

// SetJWTSecret 设置 JWT 签名密钥
func SetJWTSecret(secret string) {
	jwtSecret = secret
}

// generateToken 生成 JWT 令牌
func generateToken(userID uint, username string) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  float64(userID),
		"username": username,
		"exp":      time.Now().Add(time.Hour * 168).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtSecret))
}

// InitDB 初始化数据库连接并自动迁移表结构
func InitDB(cfg *config.DatabaseConfig) error {
	var err error
	DB, err = gorm.Open(sqlite.Open(cfg.DSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return fmt.Errorf("数据库连接失败: %w", err)
	}

	// 自动迁移所有数据表
	err = DB.AutoMigrate(
		&model.User{},
		&model.Interview{},
		&model.InterviewMessage{},
		&model.Question{},
		&model.InterviewQuestion{},
		&model.Report{},
		&model.Tag{},
		&model.QuestionTag{},
	)
	if err != nil {
		return fmt.Errorf("数据库迁移失败: %w", err)
	}

	return nil
}

// UserService 用户服务
type UserService struct{}

// NewUserService 创建用户服务实例
func NewUserService() *UserService {
	return &UserService{}
}

// Register 用户注册，创建用户并生成 JWT 令牌
func (s *UserService) Register(username, email, password string) (*model.User, string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", fmt.Errorf("密码加密失败: %w", err)
	}

	user := &model.User{
		Username:     username,
		Email:        email,
		PasswordHash: string(hashedPassword),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := DB.Create(user).Error; err != nil {
		return nil, "", fmt.Errorf("创建用户失败: %w", err)
	}

	token, err := generateToken(user.ID, user.Username)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

// Login 用户登录，验证邮箱和密码后生成 JWT 令牌
func (s *UserService) Login(email, password string) (*model.User, string, error) {
	var user model.User
	if err := DB.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, "", fmt.Errorf("邮箱或密码错误")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, "", fmt.Errorf("邮箱或密码错误")
	}

	token, err := generateToken(user.ID, user.Username)
	if err != nil {
		return nil, "", err
	}

	return &user, token, nil
}

// GetProfile 根据用户ID获取用户信息
func (s *UserService) GetProfile(userID uint) (*model.User, error) {
	var user model.User
	if err := DB.First(&user, userID).Error; err != nil {
		return nil, fmt.Errorf("用户不存在")
	}
	return &user, nil
}

// GetInterviewHistory 获取用户的面试历史记录（分页）
func (s *UserService) GetInterviewHistory(userID uint, page, size int) ([]model.Interview, int64, error) {
	var interviews []model.Interview
	var total int64

	DB.Model(&model.Interview{}).Where("user_id = ?", userID).Count(&total)
	offset := (page - 1) * size
	err := DB.Where("user_id = ?", userID).Order("created_at DESC").Offset(offset).Limit(size).Find(&interviews).Error
	return interviews, total, err
}

// InterviewService 面试服务
type InterviewService struct{}

// NewInterviewService 创建面试服务实例
func NewInterviewService() *InterviewService {
	return &InterviewService{}
}

// Create 创建新的面试会话，并自动选题
func (s *InterviewService) Create(userID uint, roleType, difficulty, style string, duration int) (*model.Interview, error) {
	interview := &model.Interview{
		UserID:           userID,
		RoleType:         roleType,
		Difficulty:       difficulty,
		InterviewerStyle: style,
		DurationMinutes:  duration,
		Status:           "created",
		CurrentPhase:     "intro",
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if err := DB.Create(interview).Error; err != nil {
		return nil, fmt.Errorf("创建面试失败: %w", err)
	}

	// 根据岗位和难度筛选题目
	questions, err := s.selectQuestions(roleType, difficulty)
	if err != nil {
		return nil, err
	}

	// 创建面试与题目的关联记录
	for i, q := range questions {
		iq := &model.InterviewQuestion{
			InterviewID: interview.ID,
			QuestionID:  q.ID,
			OrderIndex:  i,
		}
		DB.Create(iq)
	}

	return interview, nil
}

// selectQuestions 根据岗位类型和难度筛选面试题目
func (s *InterviewService) selectQuestions(roleType, difficulty string) ([]model.Question, error) {
	var questions []model.Question

	// 获取知识类题目（最多3道）
	var knowledgeQs []model.Question
	DB.Where("role_type = ? AND difficulty = ? AND type = ?", roleType, difficulty, "knowledge").
		Order("RANDOM()").Limit(3).Find(&knowledgeQs)

	// 获取编程类题目（最多2道）
	var codingQs []model.Question
	DB.Where("role_type = ? AND difficulty = ? AND type = ?", roleType, difficulty, "coding").
		Order("RANDOM()").Limit(2).Find(&codingQs)

	questions = append(questions, knowledgeQs...)
	questions = append(questions, codingQs...)

	if len(questions) == 0 {
		// 兜底：如果精确匹配无结果，则获取该岗位的任意题目
		DB.Where("role_type = ?", roleType).Order("RANDOM()").Limit(5).Find(&questions)
	}

	return questions, nil
}

// GetByID 根据ID获取面试详情（含关联题目）
func (s *InterviewService) GetByID(id uint) (*model.Interview, error) {
	var interview model.Interview
	if err := DB.Preload("Questions").First(&interview, id).Error; err != nil {
		return nil, fmt.Errorf("面试不存在")
	}
	return &interview, nil
}

// GetByUserID 获取用户的面试列表（分页）
func (s *InterviewService) GetByUserID(userID uint, page, size int) ([]model.Interview, int64, error) {
	var interviews []model.Interview
	var total int64
	DB.Model(&model.Interview{}).Where("user_id = ?", userID).Count(&total)
	offset := (page - 1) * size
	err := DB.Where("user_id = ?", userID).Order("created_at DESC").Offset(offset).Limit(size).Find(&interviews).Error
	return interviews, total, err
}

// Start 开始面试，将状态更新为进行中
func (s *InterviewService) Start(id uint) error {
	now := time.Now()
	return DB.Model(&model.Interview{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":       "in_progress",
		"current_phase": "intro",
		"started_at":   &now,
		"updated_at":   time.Now(),
	}).Error
}

// End 结束面试，将状态更新为已完成
func (s *InterviewService) End(id uint) error {
	now := time.Now()
	return DB.Model(&model.Interview{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":     "completed",
		"ended_at":   &now,
		"updated_at": time.Now(),
	}).Error
}

// UpdatePhase 更新面试当前阶段和题目索引
func (s *InterviewService) UpdatePhase(id uint, phase string, questionIdx int) error {
	return DB.Model(&model.Interview{}).Where("id = ?", id).Updates(map[string]interface{}{
		"current_phase":        phase,
		"current_question_index": questionIdx,
		"updated_at":           time.Now(),
	}).Error
}

// SaveMessage 保存面试聊天消息
func (s *InterviewService) SaveMessage(msg *model.InterviewMessage) error {
	return DB.Create(msg).Error
}

// GetMessages 获取面试的所有聊天消息（按时间升序）
func (s *InterviewService) GetMessages(interviewID uint) ([]model.InterviewMessage, error) {
	var messages []model.InterviewMessage
	err := DB.Where("interview_id = ?", interviewID).Order("created_at ASC").Find(&messages).Error
	return messages, err
}

// UpdateInterviewQuestion 更新面试题目的答题记录（评分、答案等）
func (s *InterviewService) UpdateInterviewQuestion(iq *model.InterviewQuestion) error {
	return DB.Save(iq).Error
}

// GetInterviewQuestions 获取面试的所有题目（含题目详情，按顺序排列）
func (s *InterviewService) GetInterviewQuestions(interviewID uint) ([]model.InterviewQuestion, error) {
	var iqs []model.InterviewQuestion
	err := DB.Preload("Question").Where("interview_id = ?", interviewID).Order("order_index ASC").Find(&iqs).Error
	return iqs, err
}

// QuestionService 题目服务
type QuestionService struct{}

// NewQuestionService 创建题目服务实例
func NewQuestionService() *QuestionService {
	return &QuestionService{}
}

// List 获取题目列表，支持按岗位、难度、类型筛选（分页）
func (s *QuestionService) List(roleType, difficulty, qType string, page, size int) ([]model.Question, int64, error) {
	var questions []model.Question
	var total int64

	query := DB.Model(&model.Question{})
	if roleType != "" {
		query = query.Where("role_type = ?", roleType)
	}
	if difficulty != "" {
		query = query.Where("difficulty = ?", difficulty)
	}
	if qType != "" {
		query = query.Where("type = ?", qType)
	}

	query.Count(&total)
	offset := (page - 1) * size
	err := query.Order("created_at DESC").Offset(offset).Limit(size).Find(&questions).Error
	return questions, total, err
}

// GetByID 根据ID获取题目详情
func (s *QuestionService) GetByID(id uint) (*model.Question, error) {
	var q model.Question
	if err := DB.First(&q, id).Error; err != nil {
		return nil, fmt.Errorf("题目不存在")
	}
	return &q, nil
}

// Create 创建新题目
func (s *QuestionService) Create(q *model.Question) error {
	return DB.Create(q).Error
}

// ReportService 面试报告服务
type ReportService struct{}

// NewReportService 创建报告服务实例
func NewReportService() *ReportService {
	return &ReportService{}
}

// Generate 根据面试记录生成评估报告
func (s *ReportService) Generate(interviewID uint) (*model.Report, error) {
	interview, err := NewInterviewService().GetByID(interviewID)
	if err != nil {
		return nil, err
	}

	iqs, err := NewInterviewService().GetInterviewQuestions(interviewID)
	if err != nil {
		return nil, err
	}

	// 计算各维度得分
	var techTotal, codingTotal, commTotal float64
	var count int

	for _, iq := range iqs {
		if iq.Score > 0 {
			count++
			if iq.Question.Type == "knowledge" || iq.Question.Type == "system_design" {
				techTotal += iq.Score
			} else if iq.Question.Type == "coding" {
				codingTotal += iq.Score
			}
			commTotal += iq.Score * 0.8 // 沟通表达得分由其他得分推导
		}
	}

	techScore := techTotal
	codingScore := codingTotal
	commScore := commTotal / float64(count)
	designScore := techScore * 0.7
	overallScore := (techScore + codingScore + commScore + designScore) / 4

	// 将所有得分限制在 0-10 范围内
	overallScore = clamp(overallScore, 0, 10)
	techScore = clamp(techScore, 0, 10)
	codingScore = clamp(codingScore, 0, 10)
	designScore = clamp(designScore, 0, 10)
	commScore = clamp(commScore, 0, 10)

	radarData, _ := json.Marshal(map[string]float64{
		"technical":    techScore,
		"coding":       codingScore,
		"design":       designScore,
		"communication": commScore,
	})

	report := &model.Report{
		InterviewID:        interviewID,
		OverallScore:       overallScore,
		TechScore:          techScore,
		CodingScore:        codingScore,
		DesignScore:        designScore,
		CommunicationScore: commScore,
		Strengths:          generateStrengths(techScore, codingScore, commScore),
		Improvements:       generateImprovements(techScore, codingScore, commScore),
		Summary:            generateSummary(overallScore, interview.RoleType),
		RadarData:          string(radarData),
		CreatedAt:          time.Now(),
	}

	if err := DB.Create(report).Error; err != nil {
		return nil, fmt.Errorf("创建报告失败: %w", err)
	}

	return report, nil
}

// GetByInterviewID 根据面试ID获取评估报告
func (s *ReportService) GetByInterviewID(interviewID uint) (*model.Report, error) {
	var report model.Report
	if err := DB.Where("interview_id = ?", interviewID).First(&report).Error; err != nil {
		return nil, fmt.Errorf("报告不存在")
	}
	return &report, nil
}

// clamp 将数值限制在指定范围内
func clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

// generateStrengths 根据各维度得分生成优势分析
func generateStrengths(tech, coding, comm float64) string {
	strengths := []string{}
	if tech >= 7 {
		strengths = append(strengths, "技术基础知识扎实，概念理解清晰")
	}
	if coding >= 7 {
		strengths = append(strengths, "编码能力较强，代码质量较高")
	}
	if comm >= 7 {
		strengths = append(strengths, "沟通表达清晰，逻辑性强")
	}
	if tech >= 5 && coding >= 5 {
		strengths = append(strengths, "综合能力均衡，有良好的发展潜力")
	}
	if len(strengths) == 0 {
		strengths = append(strengths, "有基本的技术素养，建议继续深入学习")
	}
	result, _ := json.Marshal(strengths)
	return string(result)
}

// generateImprovements 根据各维度得分生成改进建议
func generateImprovements(tech, coding, comm float64) string {
	improvements := []string{}
	if tech < 6 {
		improvements = append(improvements, "建议加强核心基础知识的学习，如数据结构、算法、系统设计等")
	}
	if coding < 6 {
		improvements = append(improvements, "建议多练习编程题，提升代码实现能力和调试技巧")
	}
	if comm < 6 {
		improvements = append(improvements, "建议练习技术表达的清晰度，学会用结构化方式回答问题")
	}
	if len(improvements) == 0 {
		improvements = append(improvements, "整体表现不错，可以挑战更高难度的面试")
	}
	result, _ := json.Marshal(improvements)
	return string(result)
}

// generateSummary 根据综合评分和岗位类型生成面试总结
func generateSummary(score float64, roleType string) string {
	roleNames := map[string]string{
		"go_backend":    "Go后端",
		"php_backend":   "PHP后端",
		"frontend":      "前端",
		"fullstack":     "全栈",
	}
	roleName := roleNames[roleType]
	if roleName == "" {
		roleName = roleType
	}

	if score >= 8 {
		return fmt.Sprintf("表现优秀！你在%s岗位的面试中展现了出色的技术能力和问题解决能力，建议继续保持并关注更深层次的技术挑战。", roleName)
	} else if score >= 6 {
		return fmt.Sprintf("表现良好。你在%s岗位面试中展现了不错的基础能力，部分领域还有提升空间，建议针对薄弱环节进行专项练习。", roleName)
	} else if score >= 4 {
		return fmt.Sprintf("表现一般。建议你在%s岗位的核心技术领域进行系统学习，多进行模拟练习来提升面试表现。", roleName)
	}
	return fmt.Sprintf("还需要更多准备。建议系统学习%s岗位的核心知识，从基础开始逐步提升。", roleName)
}
