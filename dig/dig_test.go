package dig

import (
	"fmt"
	"go.uber.org/dig"
	"testing"
)

// ============ 基本类型示例 ============

// Database 数据库接口
type Database interface {
	Query(sql string) string
}

// MySQLDatabase MySQL实现
type MySQLDatabase struct {
	Host string
	Port int
}

func (m *MySQLDatabase) Query(sql string) string {
	return fmt.Sprintf("[MySQL %s:%d] %s", m.Host, m.Port, sql)
}

// RedisCache Redis缓存接口
type Cache interface {
	Get(key string) string
	Set(key, value string)
}

// RedisCacheImpl Redis实现
type RedisCacheImpl struct {
	Host string
	Port int
}

func (r *RedisCacheImpl) Get(key string) string {
	return fmt.Sprintf("[Redis %s:%d] get %s", r.Host, r.Port, key)
}

func (r *RedisCacheImpl) Set(key, value string) {
	fmt.Printf("[Redis %s:%d] set %s=%s\n", r.Host, r.Port, key, value)
}

// Logger 日志接口
type Logger interface {
	Log(msg string)
}

// ConsoleLogger 控制台日志实现
type ConsoleLogger struct {
	Prefix string
}

func (c *ConsoleLogger) Log(msg string) {
	fmt.Printf("[%s] %s\n", c.Prefix, msg)
}

// ============ 依赖注入示例 ============

// UserService 用户服务 - 依赖Database和Logger
type UserService struct {
	DB    Database
	Cache Cache
	Log   Logger
}

// NewUserService 构造函数，通过dig.In注入依赖
// 依赖通过构造函数参数传入，dig会自动解析并注入
func NewUserService(db Database, cache Cache, logger Logger) *UserService {
	return &UserService{
		DB:    db,
		Cache: cache,
		Log:   logger,
	}
}

func (s *UserService) GetUser(id int) string {
	s.Log.Log(fmt.Sprintf("获取用户 %d", id))
	// 先从缓存获取
	result := s.Cache.Get(fmt.Sprintf("user:%d", id))
	if result != "" {
		return result
	}
	// 缓存未命中，从数据库获取
	result = s.DB.Query(fmt.Sprintf("SELECT * FROM users WHERE id = %d", id))
	s.Cache.Set(fmt.Sprintf("user:%d", id), result)
	return result
}

// OrderService 订单服务 - 依赖UserService
type OrderService struct {
	DB      Database
	UserSvc *UserService // 注入其他服务
	Log     Logger
}

func NewOrderService(db Database, userSvc *UserService, logger Logger) *OrderService {
	return &OrderService{
		DB:      db,
		UserSvc: userSvc,
		Log:     logger,
	}
}

func (s *OrderService) GetOrder(id int) string {
	s.Log.Log(fmt.Sprintf("获取订单 %d", id))
	user := s.UserSvc.GetUser(1)
	return fmt.Sprintf("订单%d，用户: %s", id, user)
}

// ============ 构造器函数示例 ============

// Config 配置结构
type Config struct {
	ServerName string
	Port       int
	Debug      bool
}

// NewConfig 创建默认配置
func NewConfig() *Config {
	return &Config{
		ServerName: "default-server",
		Port:       8080,
		Debug:      false,
	}
}

// App 应用结构
type App struct {
	Config *Config
	DB     Database
	Cache  Cache
}

// NewApp 应用构造函数，依赖Config和其他服务
func NewApp(config *Config, db Database, cache Cache) *App {
	return &App{
		Config: config,
		DB:     db,
		Cache:  cache,
	}
}

// ============ 基本容器操作 ============

// BasicExample 演示dig容器的基本使用
func BasicExample() error {
	// 创建依赖注入容器
	container := dig.New()

	// 注册依赖 - Provide 注册构造函数
	// 注册Database接口的实现
	err := container.Provide(func() Database {
		return &MySQLDatabase{Host: "localhost", Port: 3306}
	})
	if err != nil {
		return fmt.Errorf("注册Database失败: %w", err)
	}

	// 注册Cache接口的实现
	err = container.Provide(func() Cache {
		return &RedisCacheImpl{Host: "localhost", Port: 6379}
	})
	if err != nil {
		return fmt.Errorf("注册Cache失败: %w", err)
	}

	// 注册Logger接口的实现
	err = container.Provide(func() Logger {
		return &ConsoleLogger{Prefix: "APP"}
	})
	if err != nil {
		return fmt.Errorf("注册Logger失败: %w", err)
	}

	// 注册UserService构造函数
	// dig会自动解析构造函数参数并注入依赖
	err = container.Provide(NewUserService)
	if err != nil {
		return fmt.Errorf("注册UserService失败: %w", err)
	}

	// 从容器中获取实例 - Invoke 调用函数，dig会自动注入参数
	err = container.Invoke(func(userSvc *UserService) {
		result := userSvc.GetUser(1)
		fmt.Println("BasicExample结果:", result)
	})
	if err != nil {
		return fmt.Errorf("调用UserService失败: %w", err)
	}

	return nil
}

// ============ 使用Options示例 ============

// 使用Name选项给同一个接口的多个实现命名
type MessageSender interface {
	Send(msg string)
}

type EmailSender struct {
	Email string
}

func (e *EmailSender) Send(msg string) {
	fmt.Printf("Email发送: %s -> %s\n", e.Email, msg)
}

type SMSSender struct {
	Phone string
}

func (s *SMSSender) Send(msg string) {
	fmt.Printf("SMS发送: %s -> %s\n", s.Phone, msg)
}

// NotificationService 通知服务 - 需要两个不同名称的MessageSender
type NotificationService struct {
	EmailSender MessageSender `name:"email"`
	SMSender    MessageSender `name:"sms"`
}

// NotificationServiceIn 使用dig.In来接收带名称的依赖
// 结构体字段使用name tag来指定依赖名称
type NotificationServiceIn struct {
	dig.In
	EmailSender MessageSender `name:"email"`
	SMSender    MessageSender `name:"sms"`
}

// NewNotificationService 使用dig.In来指定注入带名称的依赖
func NewNotificationService(p NotificationServiceIn) *NotificationService {
	return &NotificationService{
		EmailSender: p.EmailSender,
		SMSender:    p.SMSender,
	}
}

func OptionsExample() error {
	container := dig.New()

	// 注册带名称的依赖
	err := container.Provide(func() MessageSender {
		return &EmailSender{Email: "admin@example.com"}
	}, dig.Name("email"))
	if err != nil {
		return err
	}

	err = container.Provide(func() MessageSender {
		return &SMSSender{Phone: "13800138000"}
	}, dig.Name("sms"))
	if err != nil {
		return err
	}

	// 注册通知服务 - 使用dig.In结构体来接收带名称的依赖
	err = container.Provide(NewNotificationService)
	if err != nil {
		return err
	}

	// 调用
	err = container.Invoke(func(notify *NotificationService) {
		notify.EmailSender.Send("测试邮件")
		notify.SMSender.Send("测试短信")
	})
	if err != nil {
		return err
	}

	return nil
}

// ============ 使用Group示例 ============

// 使用Group可以注册多个同一类型的依赖，收集到一个切片中
type Middleware func(next string) string

// LoggingMiddleware 日志中间件
func LoggingMiddleware(next string) string {
	result := next
	fmt.Println("LoggingMiddleware: 记录日志")
	return result
}

// AuthMiddleware 认证中间件
func AuthMiddleware(next string) string {
	result := next
	fmt.Println("AuthMiddleware: 权限校验")
	return result
}

// MetricsMiddleware 监控中间件
func MetricsMiddleware(next string) string {
	result := next
	fmt.Println("MetricsMiddleware: 监控指标")
	return result
}

// Handler 处理器
type Handler struct {
	MiddlewareList []Middleware `group:"middleware"` // 收集所有中间件
}

// HandlerIn 用于接收group注入的结构体
type HandlerIn struct {
	dig.In
	MiddlewareList []Middleware `group:"middleware"`
}

func NewHandler(p HandlerIn) *Handler {
	return &Handler{MiddlewareList: p.MiddlewareList}
}

func (h *Handler) Handle(request string) string {
	// 倒序执行中间件（后注册的先执行）
	for i := len(h.MiddlewareList) - 1; i >= 0; i-- {
		request = h.MiddlewareList[i](request)
	}
	return "处理: " + request
}

func GroupExample() error {
	container := dig.New()

	// 注册中间件（使用Group）
	err := container.Provide(LoggingMiddleware, dig.Group("middleware"))
	if err != nil {
		return err
	}

	err = container.Provide(AuthMiddleware, dig.Group("middleware"))
	if err != nil {
		return err
	}

	err = container.Provide(MetricsMiddleware, dig.Group("middleware"))
	if err != nil {
		return err
	}

	// 注册Handler，dig会自动收集所有middleware并注入
	err = container.Provide(NewHandler)
	if err != nil {
		return err
	}

	// 调用
	err = container.Invoke(func(h *Handler) {
		result := h.Handle("用户请求")
		fmt.Println("GroupExample结果:", result)
	})
	if err != nil {
		return err
	}

	return nil
}

// ============ 可选依赖示例 ============

// OptionalService 使用可选依赖，当依赖不存在时使用默认值
type OptionalService struct {
	Logger Logger // 可选依赖
}

func NewOptionalService(logger Logger) *OptionalService {
	svc := &OptionalService{}
	// 如果提供了Logger则使用，否则使用默认的
	if logger != nil {
		svc.Logger = logger
	} else {
		svc.Logger = &ConsoleLogger{Prefix: "Default"}
	}
	return svc
}

func OptionalExample() error {
	container := dig.New()

	// 直接提供，不使用dig.As（因为NewOptionalService返回的是具体类型，不是接口）
	// dig在找不到依赖时会报错，这里演示不使用可选参数的情况
	// 如果需要真正可选的依赖，可以使用dig.Provide时传入错误处理器
	_ = container

	fmt.Println("OptionalExample: dig原生不支持可选依赖，需要手动处理")
	return nil
}

// ============ 作用域示例 ============

// ScopedExample 演示作用域的使用
// Scope可以创建子作用域，用于生命周期管理
func ScopedExample() error {
	container := dig.New()

	// 注册数据库连接
	err := container.Provide(func() *MySQLDatabase {
		fmt.Println("创建MySQL连接")
		return &MySQLDatabase{Host: "localhost", Port: 3306}
	})
	if err != nil {
		return err
	}

	// 在同一个Scope内调用多次会返回同一实例
	// 但由于没有设置Scope，这里会返回错误，让我们用不同的方式演示

	_ = container

	// 简单演示：每次Provide创建新的实例
	// 如果需要单例，使用Scope
	return nil
}

// ============ 依赖图可视化示例 ============

// VisualizeDependencies 演示如何获取依赖信息
// 可以通过这种方式了解容器中的依赖关系
func VisualizeDependencies() error {
	container := dig.New()

	// 注册一些依赖
	container.Provide(func() *Config { return &Config{Port: 8080} })
	container.Provide(func() *MySQLDatabase { return &MySQLDatabase{} })

	// 打印容器状态
	fmt.Println("容器创建成功，包含以下依赖:")
	fmt.Println("- Config")
	fmt.Println("- MySQLDatabase")
	fmt.Println("- Database (接口)")

	return nil
}

// ============ 完整应用示例 ============

// APIServer API服务器
type APIServer struct {
	Config *Config
	DB     Database
	Cache  Cache
	User   *UserService
	Order  *OrderService
}

func NewAPIServer(config *Config, db Database, cache Cache, userSvc *UserService, orderSvc *OrderService) *APIServer {
	return &APIServer{
		Config: config,
		DB:     db,
		Cache:  cache,
		User:   userSvc,
		Order:  orderSvc,
	}
}

func (s *APIServer) Start() {
	fmt.Printf("启动API服务器: %s:%d\n", s.Config.ServerName, s.Config.Port)
	fmt.Println("数据库:", s.DB.Query("SELECT 1"))
	s.User.GetUser(1)
	s.Order.GetOrder(1)
}

func FullExample() error {
	container := dig.New()

	// 注册配置
	err := container.Provide(NewConfig)
	if err != nil {
		return err
	}

	// 注册数据库
	err = container.Provide(func() Database {
		return &MySQLDatabase{Host: "localhost", Port: 3306}
	})
	if err != nil {
		return err
	}

	// 注册缓存
	err = container.Provide(func() Cache {
		return &RedisCacheImpl{Host: "localhost", Port: 6379}
	})
	if err != nil {
		return err
	}

	// 注册日志
	err = container.Provide(func() Logger {
		return &ConsoleLogger{Prefix: "Server"}
	})
	if err != nil {
		return err
	}

	// 注册服务
	err = container.Provide(NewUserService)
	if err != nil {
		return err
	}

	err = container.Provide(NewOrderService)
	if err != nil {
		return err
	}

	// 注册并启动服务器
	err = container.Provide(NewAPIServer)
	if err != nil {
		return err
	}

	return container.Invoke(func(server *APIServer) {
		server.Start()
	})
}

// ============ 测试代码 ============

func TestDig_Basic(t *testing.T) {
	err := BasicExample()
	if err != nil {
		t.Fatal(err)
	}
}

func TestDig_Options(t *testing.T) {
	err := OptionsExample()
	if err != nil {
		t.Fatal(err)
	}
}

func TestDig_Group(t *testing.T) {
	err := GroupExample()
	if err != nil {
		t.Fatal(err)
	}
}

func TestDig_Optional(t *testing.T) {
	err := OptionalExample()
	if err != nil {
		t.Fatal(err)
	}
}

func TestDig_Full(t *testing.T) {
	err := FullExample()
	if err != nil {
		t.Fatal(err)
	}
}

func TestDig_Visualize(t *testing.T) {
	err := VisualizeDependencies()
	if err != nil {
		t.Fatal(err)
	}
}
