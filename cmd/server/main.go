package main

import (
	"log"
	"os"

	"interview-pilot/internal/config"
	"interview-pilot/internal/handler"
	"interview-pilot/internal/middleware"
	"interview-pilot/internal/model"
	"interview-pilot/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载应用配置
	cfg := config.Load()

	// 确保数据目录存在
	os.MkdirAll("./data", 0755)

	// 初始化数据库
	if err := service.InitDB(&cfg.Database); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	log.Println("数据库初始化成功")

	// 初始化 AI 服务
	aiSvc := service.NewAIService(&cfg.AI)

	// 如果题库为空则自动填充种子数据
	seedQuestions()

	// 设置 Gin 运行模式
	gin.SetMode(cfg.Server.Mode)

	// 创建路由引擎
	r := gin.Default()

	// 注册全局中间件
	r.Use(middleware.CORSMiddleware())

	// API v1 路由组
	v1 := r.Group("/api/v1")
	{
		// 公开接口：注册和登录
		authHandler := handler.NewAuthHandler()
		v1.POST("/auth/register", authHandler.Register)
		v1.POST("/auth/login", authHandler.Login)

		// 需要认证的接口
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
		{
			// 用户相关接口
			userHandler := handler.NewUserHandler()
			protected.GET("/user/profile", userHandler.GetProfile)

			// 面试相关接口
			interviewHandler := handler.NewInterviewHandler()
			protected.POST("/interviews", interviewHandler.Create)
			protected.GET("/interviews", interviewHandler.List)
			protected.GET("/interviews/:id", interviewHandler.GetByID)
			protected.GET("/interviews/:id/report", interviewHandler.GetReport)

			// 题目相关接口
			questionHandler := handler.NewQuestionHandler()
			protected.GET("/questions", questionHandler.List)

			// 代码执行接口
			codeHandler := handler.NewCodeHandler()
			protected.POST("/code/execute", codeHandler.Execute)
		}
	}

	// WebSocket 面试通信接口
	wsHandler := handler.NewWebSocketHandler(aiSvc)
	r.GET("/ws/interview/:id", middleware.AuthMiddleware(cfg.JWT.Secret), wsHandler.HandleWebSocket)

	// 健康检查接口
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "InterviewPilot"})
	})

	// 托管前端静态文件
	r.Static("/assets", "./web/dist/assets")
	r.StaticFile("/", "./web/dist/index.html")
	r.NoRoute(func(c *gin.Context) {
		c.File("./web/dist/index.html")
	})

	// 启动 HTTP 服务
	addr := ":" + cfg.Server.Port
	log.Printf("InterviewPilot 服务启动中，监听端口 %s", addr)
	log.Printf("API 健康检查: http://localhost%s/api/health", addr)

	if err := r.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

// seedQuestions 检查题库是否为空，为空时填充种子题目数据
func seedQuestions() {
	questionSvc := service.NewQuestionService()
	questions, _, _ := questionSvc.List("", "", "", 1, 1)
	if len(questions) > 0 {
		return // 题库已有数据，跳过
	}

	log.Println("正在初始化题库...")

	seedGoQuestions()
	seedPHPQuestions()
	seedJSQuestions()

	log.Println("题库初始化完成")
}

// seedGoQuestions 填充 Go 后端岗位的种子题目
func seedGoQuestions() {
	questionSvc := service.NewQuestionService()

	questions := []model.Question{
		{
			Title:       "Go中goroutine和线程的区别",
			Description: "请解释Go语言中goroutine和操作系统线程的主要区别，以及goroutine的优势。",
			Type:        "knowledge",
			Difficulty:  "mid",
			RoleType:    "go_backend",
			Language:    "",
			StarterCode: "",
			TestCases:   "",
			ReferenceAnswer: "goroutine是Go语言特有的轻量级线程，由Go运行时管理。主要区别：1) 创建成本：goroutine初始栈只有2KB，线程通常1-8MB；2) 调度：goroutine使用M:N调度模型，多个goroutine映射到少量OS线程；3) 上下文切换：goroutine切换只需保存少量寄存器，不需要系统调用；4) 通信：goroutine推荐使用channel通信，线程使用共享内存+锁。",
			EvaluationCriteria: "",
			FollowUpHints:      `["能说出goroutine更轻量","理解M:N调度模型","了解GMP模型","知道channel的使用场景"]`,
		},
		{
			Title:       "Go channel的底层实现",
			Description: "请描述Go语言中channel的底层实现原理，包括有缓冲和无缓冲channel的区别。",
			Type:        "knowledge",
			Difficulty:  "mid",
			RoleType:    "go_backend",
			Language:    "",
			StarterCode: "",
			TestCases:   "",
			ReferenceAnswer: "channel底层是hchan结构体，包含：buf(环形缓冲区)、dataqsize(缓冲区大小)、sendx/recvx(收发索引)、lock(互斥锁)、sendq/recvq(等待队列)。无缓冲channel：发送和接收必须同时准备好，直接在sendq/recvq之间传递数据。有缓冲channel：数据先放入环形缓冲区，缓冲区满时发送方阻塞，空时接收方阻塞。",
			EvaluationCriteria: "",
			FollowUpHints:      `["了解hchan结构","理解环形缓冲区","知道sendq/recvq的作用","能说出select的实现"]`,
		},
		{
			Title:       "Go接口和类型断言",
			Description: "请解释Go语言中interface的特性，以及类型断言和类型switch的使用场景。",
			Type:        "knowledge",
			Difficulty:  "mid",
			RoleType:    "go_backend",
			Language:    "",
			StarterCode: "",
			TestCases:   "",
			ReferenceAnswer: "Go的interface是一组方法签名的集合，实现接口不需要显式声明(鸭子类型)。空interface可以存储任意值。类型断言：value.(Type)用于获取接口背后的具体类型值。类型switch：switch v := value.(type) 可以处理多种类型。注意：类型断言失败会panic，安全方式是value, ok := value.(Type)。",
			EvaluationCriteria: "",
			FollowUpHints:      `["理解鸭子类型","知道空interface","能正确使用类型断言","了解interface的底层结构iface/eface"]`,
		},
		{
			Title:       "实现LRU缓存",
			Description: "请实现一个LRU(最近最少使用)缓存，支持Get和Put操作，要求O(1)时间复杂度。",
			Type:        "coding",
			Difficulty:  "mid",
			RoleType:    "go_backend",
			Language:    "go",
			StarterCode: `package main

import "fmt"

type LRUCache struct {
    // TODO: 实现你的数据结构
}

func Constructor(capacity int) LRUCache {
    // TODO: 初始化
    return LRUCache{}
}

func (c *LRUCache) Get(key int) int {
    // TODO: 获取值
    return -1
}

func (c *LRUCache) Put(key int, value int) {
    // TODO: 存入值
}

func main() {
    cache := Constructor(2)
    cache.Put(1, 1)
    cache.Put(2, 2)
    fmt.Println(cache.Get(1)) // 返回 1
    cache.Put(3, 3)           // 淘汰 key=2
    fmt.Println(cache.Get(2)) // 返回 -1
}`,
			TestCases: `[{"input":"Put(1,1),Put(2,2),Get(1),Put(3,3),Get(2)","expected":"1,-1"}]`,
			ReferenceAnswer:    "使用双向链表+哈希表实现。Get:哈希表查找O(1)，找到后移到链表头部O(1)。Put:哈希表查找O(1)，存在则更新值并移到头部O(1)，不存在则创建新节点放到头部O(1)，超出容量则删除链表尾部O(1)。",
			EvaluationCriteria: "",
			FollowUpHints:      `["使用了双向链表+哈希表","Get和Put都是O(1)","处理了边界情况","代码结构清晰"]`,
		},
		{
			Title:       "实现并发安全的计数器",
			Description: "请实现一个支持并发安全的计数器，要求支持Increment、Decrement和GetValue操作，并编写测试验证并发安全性。",
			Type:        "coding",
			Difficulty:  "mid",
			RoleType:    "go_backend",
			Language:    "go",
			StarterCode: `package main

import (
    "fmt"
    "sync"
)

type Counter struct {
    // TODO: 实现你的并发安全计数器
}

func NewCounter() *Counter {
    // TODO: 初始化
    return &Counter{}
}

func (c *Counter) Increment() {
    // TODO: 原子递增
}

func (c *Counter) Decrement() {
    // TODO: 原子递减
}

func (c *Counter) GetValue() int {
    // TODO: 获取当前值
    return 0
}

func main() {
    counter := NewCounter()
    var wg sync.WaitGroup
    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            counter.Increment()
        }()
    }
    wg.Wait()
    fmt.Println("Counter:", counter.GetValue()) // 应该输出 1000
}`,
			TestCases:   `[{"input":"1000 goroutines Increment","expected":"1000"}]`,
			ReferenceAnswer: "方案1：使用sync.Mutex保护计数器。方案2：使用sync/atomic包的atomic.AddInt64实现无锁计数。方案3：使用sync.RWMutex，读操作用RLock提高并发读性能。推荐方案2，性能最好。",
			EvaluationCriteria: "",
			FollowUpHints:      `["使用了互斥锁或原子操作","并发测试通过","考虑了性能优化","代码有注释"]`,
		},
	}

	for _, q := range questions {
		questionSvc.Create(&q)
	}
}

// seedPHPQuestions 填充 PHP 后端岗位的种子题目
func seedPHPQuestions() {
	questionSvc := service.NewQuestionService()

	questions := []model.Question{
		{
			Title:       "PHP 8的新特性",
			Description: "请列举PHP 8中你认为最重要的3-5个新特性，并说明它们的使用场景。",
			Type:        "knowledge",
			Difficulty:  "mid",
			RoleType:    "php_backend",
			Language:    "",
			StarterCode: "",
			TestCases:   "",
			ReferenceAnswer: "1) JIT编译器：提升计算密集型操作性能；2) Named Arguments：函数调用时使用命名参数，提高可读性；3) Match表达式：替代switch，更简洁；4) Nullsafe运算符(?)：链式调用中安全处理null；5) Attributes(注解)：替代PHPDoc注解，支持原生反射；6) Union Types：支持多类型声明；7) Fiber：新的纤程(Fiber)API用于协程。",
			EvaluationCriteria: "",
			FollowUpHints:      `["能说出3个以上新特性","理解JIT的作用","知道Attributes的用途","了解Fiber/协程"]`,
		},
		{
			Title:       "PHP依赖注入和控制反转",
			Description: "请解释PHP中依赖注入(DI)和控制反转(IoC)的概念，以及Laravel中是如何实现的。",
			Type:        "knowledge",
			Difficulty:  "mid",
			RoleType:    "php_backend",
			Language:    "",
			StarterCode: "",
			TestCases:   "",
			ReferenceAnswer: "控制反转(IoC)是一种设计原则，将对象的创建和依赖管理从代码中分离出来。依赖注入(DI)是IoC的一种实现方式。Laravel的服务容器就是IoC容器：1) 自动解析：通过类型提示自动注入依赖；2) 绑定：bind()注册接口到实现；3) 单例：singleton()确保只创建一个实例；4) 上下文绑定：when()->needs()->give()。",
			EvaluationCriteria: "",
			FollowUpHints:      `["理解IoC和DI的关系","知道Laravel服务容器","能说出自动解析原理","了解上下文绑定"]`,
		},
		{
			Title:       "实现一个简单的数组去重函数",
			Description: "请实现一个PHP函数，对二维数组按指定字段去重，并保持原有顺序。",
			Type:        "coding",
			Difficulty:  "easy",
			RoleType:    "php_backend",
			Language:    "php",
			StarterCode: `<?php

/**
 * 二维数组按指定字段去重
 * @param array $array 二维数组
 * @param string $field 去重字段
 * @return array 去重后的数组
 */
function uniqueByField(array $array, string $field): array {
    // TODO: 实现去重逻辑
    return [];
}

// 测试
$data = [
    ['id' => 1, 'name' => 'Alice'],
    ['id' => 2, 'name' => 'Bob'],
    ['id' => 1, 'name' => 'Alice'],
    ['id' => 3, 'name' => 'Charlie'],
];

$result = uniqueByField($data, 'id');
print_r($result);
// 预期输出: 保留id=1,2,3的三条记录`,
			TestCases:   `[{"input":"[['id'=>1,'name'=>'A'],['id'=>2,'name'=>'B'],['id'=>1,'name'=>'A']]","expected":"count=2"}]`,
			ReferenceAnswer: "使用array_column提取指定字段值，结合array_unique去重，再用array_intersect_key保持原数组结构。或使用foreach遍历，用临时数组记录已出现的字段值。",
			EvaluationCriteria: "",
			FollowUpHints:      `["正确去重","保持原有顺序","处理了边界情况","代码简洁"]`,
		},
	}

	for _, q := range questions {
		questionSvc.Create(&q)
	}
}

// seedJSQuestions 填充前端岗位的种子题目
func seedJSQuestions() {
	questionSvc := service.NewQuestionService()

	questions := []model.Question{
		{
			Title:       "JavaScript事件循环机制",
			Description: "请解释JavaScript的事件循环(Event Loop)机制，包括宏任务和微任务的区别。",
			Type:        "knowledge",
			Difficulty:  "mid",
			RoleType:    "frontend",
			Language:    "",
			StarterCode: "",
			TestCases:   "",
			ReferenceAnswer: "JS是单线程语言，通过事件循环实现异步。执行流程：1) 执行同步代码(调用栈)；2) 调用栈清空后，检查微任务队列(Promise.then, MutationObserver)，全部执行；3) 取一个宏任务(setTimeout, setInterval, I/O)执行；4) 重复步骤2-3。微任务优先级高于宏任务。注意：async/await中await后面的代码相当于微任务。",
			EvaluationCriteria: "",
			FollowUpHints:      `["理解调用栈","知道微任务和宏任务的区别","能正确分析代码执行顺序","了解requestAnimationFrame的位置"]`,
		},
		{
			Title:       "实现防抖函数(debounce)",
			Description: "请实现一个防抖函数，支持leading和trailing选项。",
			Type:        "coding",
			Difficulty:  "easy",
			RoleType:    "frontend",
			Language:    "javascript",
			StarterCode: `function debounce(func, wait, options = {}) {
    // TODO: 实现防抖函数
    // options.leading: 是否在延迟开始前调用
    // options.trailing: 是否在延迟结束后调用
}

// 测试
function log(msg) {
    console.log(Date.now() + ': ' + msg);
}

const debouncedLog = debounce(log, 100);
debouncedLog('a');
debouncedLog('b');
debouncedLog('c');
// 100ms后应该只输出一次 'c'`,
			TestCases:   `[{"input":"debounce(fn, 100), call 3 times in 50ms","expected":"fn called 1 time after 100ms"}]`,
			ReferenceAnswer: "核心逻辑：使用setTimeout延迟执行，每次调用清除上一个timer。leading:用lastCallTime判断是否是首次调用。trailing:在timer到期时执行。返回的函数应该保持this和arguments。",
			EvaluationCriteria: "",
			FollowUpHints:      `["正确实现延迟调用","支持leading/trailing","保持了this和arguments","处理了cancel功能"]`,
		},
	}

	for _, q := range questions {
		questionSvc.Create(&q)
	}
}
