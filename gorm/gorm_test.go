package gorm

import (
	"fmt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"testing"
	"time"
)

// ============ 模型定义 ============

// User 用户模型 - 演示基本的GORM模型定义
type User struct {
	ID        uint      // 主键，默认使用ID作为主键名
	Name      string    // 用户名，默认为空字符串
	Email     string    `gorm:"uniqueIndex"` // 邮箱，唯一索引
	Age       int       // 年龄
	Active    bool      // 是否激活
	CreatedAt time.Time // 创建时间，GORM自动管理
	UpdatedAt time.Time // 更新时间，GORM自动管理
}

// TableName 自定义表名
func (User) TableName() string {
	return "users"
}

// Product 产品模型 - 演示带指针类型和默认值
type Product struct {
	ID        uint
	Code      string
	Price     float64
	Name      string `gorm:"default:unknown"` // 默认值
	IsActive  *bool  // 指针类型，可以区分"未设置"和"零值"
}

// Category 分类模型 - 用于演示一对一关联
type Category struct {
	ID   uint
	Name string
}

// Article 文章模型 - 演示一对一关联
type Article struct {
	ID         uint
	Title      string
	Content    string
	CategoryID uint
	Category   Category // 一对一关联：一个文章属于一个分类
}

// Tag 标签模型 - 用于演示多对多关联
type Tag struct {
	ID   uint
	Name string `gorm:"uniqueIndex"`
}

// Post 文章模型 - 演示多对多关联
type Post struct {
	ID    uint
	Title string
	Tags  []Tag `gorm:"many2many:post_tags;"` // 多对多关联
}

// ============ 数据库连接 ============

// newTestDB 创建一个用于测试的SQLite内存数据库
func newTestDB() (*gorm.DB, error) {
	// 使用SQLite内存数据库，方便测试
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	// 自动迁移数据库结构
	err = db.AutoMigrate(&User{}, &Product{}, &Category{}, &Article{}, &Tag{}, &Post{})
	if err != nil {
		return nil, fmt.Errorf("数据库迁移失败: %w", err)
	}

	return db, nil
}

// ============ CRUD 操作示例 ============

// CreateUser 演示创建单条记录
func CreateUser(db *gorm.DB, name, email string, age int) (*User, error) {
	user := User{
		Name:  name,
		Email: email,
		Age:   age,
		Active: true,
	}

	// Create 方法用于创建记录
	result := db.Create(&user)
	if result.Error != nil {
		return nil, fmt.Errorf("创建用户失败: %w", result.Error)
	}

	fmt.Printf("创建用户成功, ID: %d, RowsAffected: %d\n", user.ID, result.RowsAffected)
	return &user, nil
}

// CreateUsers 演示批量创建记录
func CreateUsers(db *gorm.DB, users []User) error {
	// Create 支持传入切片批量创建
	result := db.Create(&users)
	if result.Error != nil {
		return fmt.Errorf("批量创建用户失败: %w", result.Error)
	}

	fmt.Printf("批量创建用户成功, RowsAffected: %d\n", result.RowsAffected)
	return nil
}

// CreateInBatches 演示分批批量创建（适用于大数据量）
func CreateInBatches(db *gorm.DB, users []User, batchSize int) error {
	// CreateInBatches 分批创建，每批batchSize条
	result := db.CreateInBatches(users, batchSize)
	if result.Error != nil {
		return fmt.Errorf("分批创建用户失败: %w", result.Error)
	}

	fmt.Printf("分批创建用户成功, RowsAffected: %d\n", result.RowsAffected)
	return nil
}

// GetUserByID 根据ID查询用户
func GetUserByID(db *gorm.DB, id uint) (*User, error) {
	var user User

	// First 按主键升序获取第一条记录
	// 也可以使用 Take (无排序) 或 Last (按主键降序)
	result := db.First(&user, id)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %w", result.Error)
	}

	return &user, nil
}

// GetUserByEmail 根据邮箱查询用户
func GetUserByEmail(db *gorm.DB, email string) (*User, error) {
	var user User

	// Where 条件查询
	result := db.Where("email = ?", email).First(&user)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %w", result.Error)
	}

	return &user, nil
}

// GetAllUsers 获取所有用户
func GetAllUsers(db *gorm.DB) ([]User, error) {
	var users []User

	// Find 获取所有记录
	result := db.Find(&users)
	if result.Error != nil {
		return nil, fmt.Errorf("查询用户列表失败: %w", result.Error)
	}

	return users, nil
}

// GetUsersByCondition 条件查询示例
func GetUsersByCondition(db *gorm.DB, minAge int) ([]User, error) {
	var users []User

	// Where 条件
	// 支持多种格式:
	// - db.Where("age > ?", 25)
	// - db.Where("age >", 25)
	// - db.Where(&User{Age: 25}) // 结构体（只查非零字段）
	// - db.Where(map[string]interface{}{"age": 25}) // Map

	result := db.Where("age > ?", minAge).Find(&users)
	if result.Error != nil {
		return nil, fmt.Errorf("条件查询失败: %w", result.Error)
	}

	return users, nil
}

// GetUsersBySlice 演示 IN 查询
func GetUsersBySlice(db *gorm.DB, names []string) ([]User, error) {
	var users []User

	// IN 查询
	result := db.Where("name IN ?", names).Find(&users)
	if result.Error != nil {
		return nil, fmt.Errorf("IN查询失败: %w", result.Error)
	}

	return users, nil
}

// GetUsersWithSelect 演示只查询特定字段
func GetUsersWithSelect(db *gorm.DB) ([]User, error) {
	var users []User

	// Select 指定要查询的字段
	result := db.Select("id", "name", "email").Find(&users)
	if result.Error != nil {
		return nil, fmt.Errorf("查询失败: %w", result.Error)
	}

	return users, nil
}

// GetUsersOrdered 演示排序和分页
func GetUsersOrdered(db *gorm.DB, page, pageSize int) ([]User, error) {
	var users []User

	// Order 排序，-表示降序
	// Limit 限制返回数量
	// Offset 跳过数量（用于分页）
	result := db.Order("age DESC").Limit(pageSize).Offset((page - 1) * pageSize).Find(&users)
	if result.Error != nil {
		return nil, fmt.Errorf("分页查询失败: %w", result.Error)
	}

	return users, nil
}

// UpdateUserByID 更新单条记录
func UpdateUserByID(db *gorm.DB, id uint, name string) error {
	// Update 更新单字段
	result := db.Model(&User{}).Where("id = ?", id).Update("name", name)
	if result.Error != nil {
		return fmt.Errorf("更新用户失败: %w", result.Error)
	}

	fmt.Printf("更新用户成功, RowsAffected: %d\n", result.RowsAffected)
	return nil
}

// UpdateUserByStruct 使用结构体更新（只更新非零字段）
func UpdateUserByStruct(db *gorm.DB, user *User) error {
	// Updates 使用结构体更新，只更新非零字段
	result := db.Model(user).Updates(user)
	if result.Error != nil {
		return fmt.Errorf("更新用户失败: %w", result.Error)
	}

	return nil
}

// UpdateUserByMap 使用Map更新
func UpdateUserByMap(db *gorm.DB, id uint, updates map[string]interface{}) error {
	// Updates 使用Map更新，会更新所有提供的字段（包括零值）
	result := db.Model(&User{}).Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		return fmt.Errorf("更新用户失败: %w", result.Error)
	}

	return nil
}

// UpdateWithSelect 只更新指定字段
func UpdateWithSelect(db *gorm.DB, id uint, name string) error {
	// Select 只更新指定的字段
	result := db.Model(&User{}).Where("id = ?", id).Select("name").Updates(map[string]interface{}{"name": name, "age": 0})
	if result.Error != nil {
		return fmt.Errorf("更新用户失败: %w", result.Error)
	}

	return nil
}

// DeleteUserByID 删除用户
func DeleteUserByID(db *gorm.DB, id uint) error {
	// Delete 删除记录
	result := db.Delete(&User{}, id)
	if result.Error != nil {
		return fmt.Errorf("删除用户失败: %w", result.Error)
	}

	fmt.Printf("删除用户成功, RowsAffected: %d\n", result.RowsAffected)
	return nil
}

// DeleteUsersByCondition 条件删除
func DeleteUsersByCondition(db *gorm.DB, age int) error {
	result := db.Where("age < ?", age).Delete(&User{})
	if result.Error != nil {
		return fmt.Errorf("删除用户失败: %w", result.Error)
	}

	fmt.Printf("条件删除成功, RowsAffected: %d\n", result.RowsAffected)
	return nil
}

// ============ 事务示例 ============

// TransferMoney 演示事务操作 - 转账示例
func TransferMoney(db *gorm.DB, fromID, toID uint, amount float64) error {
	// Transaction 自动处理提交和回滚
	return db.Transaction(func(tx *gorm.DB) error {
		// 从from账户扣款
		if err := tx.Model(&User{}).Where("id = ?", fromID).Update("age", gorm.Expr("age - ?", amount)).Error; err != nil {
			return err // 自动回滚
		}

		// 向to账户充值
		if err := tx.Model(&User{}).Where("id = ?", toID).Update("age", gorm.Expr("age + ?", amount)).Error; err != nil {
			return err // 自动回滚
		}

		return nil // 提交事务
	})
}

// ManualTransaction 演示手动控制事务
func ManualTransaction(db *gorm.DB) error {
	// Begin 开始事务
	tx := db.Begin()

	// ... 执行操作 ...

	// Commit 提交事务
	if err := tx.Commit().Error; err != nil {
		return err
	}

	// 如果出错，使用 Rollback 回滚
	// tx.Rollback()

	return nil
}

// ============ 关联示例 ============

// CreateArticleWithCategory 创建文章并关联分类
func CreateArticleWithCategory(db *gorm.DB, title, content, categoryName string) (*Article, error) {
	var category Category

	// 先查询分类是否存在
	result := db.Where("name = ?", categoryName).First(&category)
	if result.Error != nil {
		// 不存在则创建
		category = Category{Name: categoryName}
		if err := db.Create(&category).Error; err != nil {
			return nil, err
		}
	}

	article := Article{
		Title:      title,
		Content:    content,
		CategoryID: category.ID,
	}

	if err := db.Create(&article).Error; err != nil {
		return nil, err
	}

	return &article, nil
}

// GetArticleWithCategory 获取文章并预加载分类
func GetArticleWithCategory(db *gorm.DB, id uint) (*Article, error) {
	var article Article

	// Preload 预加载关联对象
	result := db.Preload("Category").First(&article, id)
	if result.Error != nil {
		return nil, result.Error
	}

	return &article, nil
}

// CreatePostWithTags 创建文章并关联标签
func CreatePostWithTags(db *gorm.DB, title string, tagNames []string) (*Post, error) {
	var tags []Tag

	// 查询或创建标签
	for _, name := range tagNames {
		var tag Tag
		result := db.Where("name = ?", name).First(&tag)
		if result.Error == gorm.ErrRecordNotFound {
			tag = Tag{Name: name}
			db.Create(&tag)
		}
		tags = append(tags, tag)
	}

	post := Post{
		Title: title,
		Tags:  tags,
	}

	if err := db.Create(&post).Error; err != nil {
		return nil, err
	}

	return &post, nil
}

// GetPostWithTags 获取文章并预加载标签
func GetPostWithTags(db *gorm.DB, id uint) (*Post, error) {
	var post Post

	// Preload 预加载多对多关联
	result := db.Preload("Tags").First(&post, id)
	if result.Error != nil {
		return nil, result.Error
	}

	return &post, nil
}

// ============ 钩子示例 ============

// BeforeCreate 创建前钩子
func (u *User) BeforeCreate(tx *gorm.DB) error {
	// 可以在创建前做一些处理
	fmt.Printf("[钩子] 准备创建用户: %s\n", u.Name)
	return nil
}

// AfterCreate 创建后钩子
func (u *User) AfterCreate(tx *gorm.DB) error {
	fmt.Printf("[钩子] 用户创建完成: %s, ID: %d\n", u.Name, u.ID)
	return nil
}

// ============ 测试代码 ============

func TestGORM_Create(t *testing.T) {
	db, err := newTestDB()
	if err != nil {
		t.Fatal(err)
	}

	// 创建单个用户
	user, err := CreateUser(db, "张三", "zhangsan@example.com", 25)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("创建的用户: ID=%d, Name=%s", user.ID, user.Name)

	// 批量创建用户
	users := []User{
		{Name: "李四", Email: "lisi@example.com", Age: 30},
		{Name: "王五", Email: "wangwu@example.com", Age: 28},
	}
	err = CreateUsers(db, users)
	if err != nil {
		t.Fatal(err)
	}

	// 分批创建
	largeBatch := make([]User, 100)
	for i := 0; i < 100; i++ {
		largeBatch[i] = User{
			Name:  fmt.Sprintf("用户%d", i),
			Email: fmt.Sprintf("user%d@example.com", i),
			Age:   20 + i%50,
		}
	}
	err = CreateInBatches(db, largeBatch, 50)
	if err != nil {
		t.Fatal(err)
	}
}

func TestGORM_Query(t *testing.T) {
	db, err := newTestDB()
	if err != nil {
		t.Fatal(err)
	}

	// 先创建一些测试数据
	CreateUser(db, "张三", "zhangsan@example.com", 25)
	CreateUser(db, "李四", "lisi@example.com", 30)
	CreateUser(db, "王五", "wangwu@example.com", 28)

	// 根据ID查询
	user, err := GetUserByID(db, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("根据ID查询: %+v", user)

	// 根据邮箱查询
	user, err = GetUserByEmail(db, "lisi@example.com")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("根据邮箱查询: %+v", user)

	// 查询所有用户
	allUsers, err := GetAllUsers(db)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("所有用户数量: %d", len(allUsers))

	// 条件查询
	filteredUsers, err := GetUsersByCondition(db, 26)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("年龄大于26的用户数量: %d", len(filteredUsers))

	// IN查询
	namedUsers, err := GetUsersBySlice(db, []string{"张三", "李四"})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("IN查询结果: %d", len(namedUsers))

	// 排序分页
	pagedUsers, err := GetUsersOrdered(db, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("分页查询结果: %d", len(pagedUsers))
}

func TestGORM_Update(t *testing.T) {
	db, err := newTestDB()
	if err != nil {
		t.Fatal(err)
	}

	// 创建测试用户
	user, _ := CreateUser(db, "测试用户", "test@example.com", 20)
	userID := user.ID

	// 更新单字段
	err = UpdateUserByID(db, userID, "新名字")
	if err != nil {
		t.Fatal(err)
	}

	// 验证更新
	user, _ = GetUserByID(db, userID)
	t.Logf("更新后的名字: %s", user.Name)

	// 使用Map更新
	err = UpdateUserByMap(db, userID, map[string]interface{}{
		"age":    30,
		"active": false,
	})
	if err != nil {
		t.Fatal(err)
	}

	// 验证更新
	user, _ = GetUserByID(db, userID)
	t.Logf("更新后的用户: %+v", user)
}

func TestGORM_Delete(t *testing.T) {
	db, err := newTestDB()
	if err != nil {
		t.Fatal(err)
	}

	// 创建测试用户
	user, _ := CreateUser(db, "待删除", "delete@example.com", 20)
	userID := user.ID

	// 删除用户
	err = DeleteUserByID(db, userID)
	if err != nil {
		t.Fatal(err)
	}

	// 验证删除
	_, err = GetUserByID(db, userID)
	if err == nil {
		t.Fatal("用户应该已被删除")
	}
	t.Log("删除成功")
}

func TestGORM_Transaction(t *testing.T) {
	db, err := newTestDB()
	if err != nil {
		t.Fatal(err)
	}

	// 创建测试用户
	user1, _ := CreateUser(db, "用户A", "usera@example.com", 100)
	user2, _ := CreateUser(db, "用户B", "userb@example.com", 100)

	// 模拟转账（这里用age字段代替balance）
	err = TransferMoney(db, user1.ID, user2.ID, 50)
	if err != nil {
		t.Fatal(err)
	}

	// 验证结果
	u1, _ := GetUserByID(db, user1.ID)
	u2, _ := GetUserByID(db, user2.ID)
	t.Logf("用户A年龄: %d, 用户B年龄: %d", u1.Age, u2.Age)
}

func TestGORM_Association(t *testing.T) {
	db, err := newTestDB()
	if err != nil {
		t.Fatal(err)
	}

	// 创建文章和分类
	article, err := CreateArticleWithCategory(db, "GORM教程", "内容...", "技术")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("创建文章: %s, 分类: %s", article.Title, article.Category.Name)

	// 获取文章并预加载分类
	loadedArticle, err := GetArticleWithCategory(db, article.ID)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("预加载分类: %s", loadedArticle.Category.Name)

	// 创建文章和标签（多对多）
	post, err := CreatePostWithTags(db, "Go学习笔记", []string{"Go", "编程", "教程"})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("创建文章: %s, 标签数量: %d", post.Title, len(post.Tags))

	// 获取文章并预加载标签
	loadedPost, err := GetPostWithTags(db, post.ID)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("预加载标签: %v", loadedPost.Tags)
}
