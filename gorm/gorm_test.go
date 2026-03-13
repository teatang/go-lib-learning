package gorm

import (
	"fmt"
	"testing"
)

// ============ 测试代码 ============

func TestGORM_Create(t *testing.T) {
	db, err := NewDB()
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
	for i := range largeBatch {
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
	db, err := NewDB()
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
	db, err := NewDB()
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
	err = UpdateUserByMap(db, userID, map[string]any{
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
	db, err := NewDB()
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
	db, err := NewDB()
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
	db, err := NewDB()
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
