# Go 第三方库学习项目

这是一个用于学习 Go 语言第三方库的项目，目前包含 GORM 和 Dig 两个库的学习代码。

## 目录结构

```
.
├── CLAUDE.md          # Claude Code 使用指南
├── go.mod             # Go 模块定义
├── README.md          # 项目说明
├── LICENSE            # MIT 开源协议
├── .env               # 环境配置文件（不被提交）
├── .env.example       # 环境配置模板
├── config/            # 配置加载模块
├── gorm/              # GORM 库学习代码
│   ├── gorm.go        # GORM 主代码（模型、CRUD、事务、关联等）
│   └── gorm_test.go   # GORM 单元测试
└── dig/               # Dig 库学习代码
    ├── dig.go         # Dig 主代码（依赖注入示例）
    └── dig_test.go    # Dig 单元测试
```

## 包含的库

### 1. GORM

GORM 是一个功能完善的 Go ORM 库，支持：
- CRUD 操作（创建、读取、更新、删除）
- 关联关系（一对一、一对多、多对多）
- 事务处理
- 钩子函数
- 自动迁移

详细接口说明和示例见 [gorm/gorm.go](gorm/gorm.go)，测试代码见 [gorm/gorm_test.go](gorm/gorm_test.go)

### 2. Dig

Dig 是 Uber 公司开发的依赖注入库，支持：
- 构造函数注入
- 接口注入
- 命名依赖（Name）
- 依赖分组（Group）
- 完整应用示例

详细接口说明和示例见 [dig/dig.go](dig/dig.go)，测试代码见 [dig/dig_test.go](dig/dig_test.go)

## 快速开始

### 安装依赖

```bash
go mod tidy
```

### 配置

项目使用 `.env` 文件存储配置。首次使用请复制配置模板：

```bash
cp .env.example .env
```

配置项说明：

| 配置项 | 说明 | 默认值 |
|--------|------|--------|
| DB_TYPE | 数据库类型 | sqlite |
| DB_PATH | 数据库路径 | :memory: |
| MYSQL_HOST | MySQL主机 | localhost |
| MYSQL_PORT | MySQL端口 | 3306 |
| MYSQL_USER | MySQL用户名 | root |
| MYSQL_PASSWORD | MySQL密码 | - |
| MYSQL_DATABASE | MySQL数据库名 | test |
| REDIS_HOST | Redis主机 | localhost |
| REDIS_PORT | Redis端口 | 6379 |
| APP_HOST | 应用主机 | 0.0.0.0 |
| APP_PORT | 应用端口 | 8080 |
| APP_DEBUG | 调试模式 | false |

**注意**：`.env` 文件包含敏感信息，已加入 `.gitignore`，不会被提交到版本库。

### 运行测试

```bash
# 运行所有测试
go test ./...

# 运行 GORM 测试
go test ./gorm/... -v

# 运行 Dig 测试
go test ./dig/... -v

# 运行单个测试
go test ./gorm/... -v -run TestGORM_Create
```

### 学习方式

1. 阅读各库的测试文件，了解接口用法
2. 运行测试查看输出结果
3. 修改测试代码进行实验
4. 查看官方文档获取更多细节

## 相关链接

- [GORM 官方文档](https://gorm.io/)
- [Dig 官方文档](https://github.com/uber-go/dig)

## 许可证

本项目使用 MIT 协议，详见 [LICENSE](LICENSE) 文件。
