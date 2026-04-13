package model

import "time"

// User 用户模型
type User struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Username     string    `json:"username" gorm:"uniqueIndex;size:50;not null"`
	Email        string    `json:"email" gorm:"uniqueIndex;size:100;not null"`
	PasswordHash string    `json:"-" gorm:"size:255;not null"` // 密码哈希值，JSON 序列化时隐藏
	AvatarURL    string    `json:"avatar_url" gorm:"size:500"`
	Bio          string    `json:"bio" gorm:"type:text"`       // 个人简介
	TargetRole   string    `json:"target_role" gorm:"size:50"` // 目标岗位
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Interview 面试会话模型
type Interview struct {
	ID                 uint       `json:"id" gorm:"primaryKey"`
	UserID             uint       `json:"user_id" gorm:"index;not null"`
	RoleType           string     `json:"role_type" gorm:"size:30;not null"`           // 岗位类型：go_backend、php_backend、frontend、fullstack
	Difficulty         string     `json:"difficulty" gorm:"size:10;not null"`          // 难度：junior、mid、senior
	InterviewerStyle   string     `json:"interviewer_style" gorm:"size:20;default:friendly"` // 面试官风格：friendly、serious、pressure
	DurationMinutes    int        `json:"duration_minutes" gorm:"not null"`            // 面试时长（分钟）
	Status             string     `json:"status" gorm:"size:20;not null;index"`        // 状态：created、in_progress、completed、cancelled
	CurrentPhase       string     `json:"current_phase" gorm:"size:30"`               // 当前阶段：intro、knowledge、coding、followup
	CurrentQuestionIdx int        `json:"current_question_index" gorm:"default:0"`    // 当前题目索引
	StartedAt          *time.Time `json:"started_at"`                                 // 面试开始时间
	EndedAt            *time.Time `json:"ended_at"`                                   // 面试结束时间
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	User               User       `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Questions          []Question `json:"questions,omitempty" gorm:"many2many:interview_questions;"`
}

// InterviewMessage 面试聊天消息模型
type InterviewMessage struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	InterviewID uint      `json:"interview_id" gorm:"index;not null"`
	Role        string    `json:"role" gorm:"size:20;not null"`       // 消息角色：interviewer（面试官）、candidate（候选人）、system（系统）
	Type        string    `json:"message_type" gorm:"size:20;not null"` // 消息类型：text、code、question、result
	Content     string    `json:"content" gorm:"type:text;not null"`  // 消息内容
	Metadata    string    `json:"metadata" gorm:"type:text"`          // 附加元数据（JSON 格式）
	CreatedAt   time.Time `json:"created_at"`
}

// Question 面试题目模型
type Question struct {
	ID                 uint      `json:"id" gorm:"primaryKey"`
	Title              string    `json:"title" gorm:"size:200;not null"`         // 题目标题
	Description        string    `json:"description" gorm:"type:text;not null"` // 题目描述
	Type               string    `json:"type" gorm:"size:30;not null"`          // 题目类型：knowledge、coding、system_design、bug_fix
	Difficulty         string    `json:"difficulty" gorm:"size:10;not null"`    // 难度：easy、medium、hard
	RoleType           string    `json:"role_type" gorm:"size:30;not null;index"` // 适用岗位类型
	Language           string    `json:"language" gorm:"size:20"`              // 编程语言（编程题使用）
	StarterCode        string    `json:"starter_code" gorm:"type:text"`        // 初始代码模板
	TestCases          string    `json:"test_cases" gorm:"type:text"`          // 测试用例（JSON 格式）
	ReferenceAnswer    string    `json:"reference_answer" gorm:"type:text"`    // 参考答案
	EvaluationCriteria string    `json:"evaluation_criteria" gorm:"type:text"` // 评分标准（JSON 格式）
	FollowUpHints      string    `json:"follow_up_hints" gorm:"type:text"`    // 追问提示（JSON 格式）
	TimesUsed          int       `json:"times_used" gorm:"default:0"`         // 被使用次数
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// InterviewQuestion 面试与题目的关联模型（含答题记录）
type InterviewQuestion struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	InterviewID     uint      `json:"interview_id" gorm:"index;not null"`
	QuestionID      uint      `json:"question_id" gorm:"not null"`
	OrderIndex      int       `json:"order_index" gorm:"not null"`    // 题目顺序
	UserAnswer      string    `json:"user_answer" gorm:"type:text"`   // 候选人的文字回答
	CodeSubmission  string    `json:"code_submission" gorm:"type:text"` // 候选人提交的代码
	ExecutionResult string    `json:"execution_result" gorm:"type:text"` // 代码执行结果（JSON 格式）
	AIEvaluation    string    `json:"ai_evaluation" gorm:"type:text"` // AI 评估结果（JSON 格式）
	Score           float64   `json:"score"`                          // 该题得分（0-10）
	TimeSpentSec    int       `json:"time_spent_seconds"`            // 该题耗时（秒）
	Question        Question  `json:"question,omitempty" gorm:"foreignKey:QuestionID"`
}

// Report 面试评估报告模型
type Report struct {
	ID                uint      `json:"id" gorm:"primaryKey"`
	InterviewID       uint      `json:"interview_id" gorm:"uniqueIndex;not null"`
	OverallScore      float64   `json:"overall_score" gorm:"not null"`    // 综合评分
	TechScore         float64   `json:"tech_score"`                       // 技术能力评分
	CodingScore       float64   `json:"coding_score"`                     // 编码能力评分
	DesignScore       float64   `json:"design_score"`                     // 系统设计评分
	CommunicationScore float64  `json:"communication_score"`             // 沟通表达评分
	Strengths         string    `json:"strengths" gorm:"type:text"`       // 优势分析（JSON 数组）
	Improvements      string    `json:"improvements" gorm:"type:text"`    // 改进建议（JSON 数组）
	Summary           string    `json:"summary" gorm:"type:text"`         // 面试总结
	RadarData         string    `json:"radar_data" gorm:"type:text"`      // 雷达图数据（JSON 格式）
	CreatedAt         time.Time `json:"created_at"`
	Interview         Interview `json:"interview,omitempty" gorm:"foreignKey:InterviewID"`
}

// Tag 标签模型（用于题目分类）
type Tag struct {
	ID       uint   `json:"id" gorm:"primaryKey"`
	Name     string `json:"name" gorm:"uniqueIndex;size:50;not null"` // 标签名称
	Category string `json:"category" gorm:"size:30;not null"`         // 标签分类：language、topic、skill
}

// QuestionTag 题目与标签的关联模型
type QuestionTag struct {
	QuestionID uint `json:"question_id" gorm:"not null"`
	TagID      uint `json:"tag_id" gorm:"not null"`
}
