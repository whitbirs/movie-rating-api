# Movie Rating API

## 数据库选型与设计

选择 PostgreSQL 作为数据库系统，优点：
1. **JSON 支持**: 内置 JSONB 类型，适合存储结构化的票房数据，支持高效查询和索引
2. **扩展性**: 支持复杂查询、全文搜索和自定义函数，便于后续功能扩展

### 数据库 Schema 设计

#### movies 表：电影基本信息

- id: 主键，采用 m_ 前缀 + UUID 短格式，便于识别和调试
- title: 唯一索引
- release_date: DATE 类型，支持年份提取和范围查询
- box_office: JSONB 类型，存储票房数据，包含 revenue、currency、source、lastUpdated 等字段
- created_at 和 updated_at: 时间戳

索引设计：
- idx_movies_title
- idx_movies_genre
- idx_movies_distributor
- idx_movies_release_date
- idx_movies_year

#### ratings 表：用户评分信息

- 复合唯一约束 `(movie_title, rater_id)`: 实现 Upsert 语义
- rating: DECIMAL(2,1) 类型，CHECK 约束确保评分值在 0.5-5.0 范围内，且步长为 0.5
- 外键约束: 引用 movies.title，级联删除保证数据一致性

索引设计：
- idx_ratings_movie_title
- idx_ratings_rater_id

#### 触发器

为 `movies` 和 `ratings` 表创建 `update_updated_at` 触发器，自动维护 `updated_at` 字段。

### 数据迁移策略

使用 SQL 文件进行版本化迁移，在应用启动时自动执行。迁移文件位于 "migrations/"

## 后端服务选型与设计

### 技术选型

1. Go 语言
2. Gin web框架
3. sqlx 数据库框架

### 代码结构

```
cmd/
  main.go          # 主程序入口
handlers/
  movie.go         # 电影相关handler
  rating.go        # 评分相关handler
  health.go        # 健康检查handler
models/
  movie.go         # 电影数据实体
  rating.go        # 评分数据实体
  error.go         # 错误响应实体
database/
  db.go            # 数据库连接
  movie.go         # 电影数据repo
  rating.go        # 评分数据repo
middleware/
  auth.go          # 鉴权中间件
boxoffice/
  client.go        # 票房 API 客户端
migrations/
  001_initial_schema.sql  # 数据库迁移文件
```

### 核心功能

电影创建流程:

1. 接收请求并验证数据格式
2. 生成唯一 ID 并插入数据库
3. 同步调用票房 API（设置 5 秒超时）
4. 若票房 API 返回 200，合并数据到数据库（用户提供字段优先）
5. 若票房 API 失败，不阻塞创建流程，boxOffice 字段为 null
6. 返回 201 状态码和 Location 头

Upsert逻辑:
先查询后插入/更新的方式实现 Upsert。

鉴权机制:
- Bearer Token: 用于写操作（创建电影），从环境变量读取，在中间件中验证
- X-Rater-Id: 用于评分操作，从请求头读取，存储在 Gin 上下文中

### 错误处理

统一使用models.Error结构返回错误信息：
- 400: 请求参数错误
- 401: 未授权
- 403: 禁止访问
- 404: 资源不存在
- 201: 创建成功
- 200: 更新成功

## 项目优化点

1. 性能优化：对评分聚合结果进行缓存，减少数据库查询压力。票房API调用可以改为异步处理，避免阻塞主流程。
2. 可扩展性：当数据量增大时，可以考虑对评分表进行分表，按电影ID哈希分布。应用层已经无状态设计，支持水平扩展。
3. 安全性：当前使用静态Token，生产环境应改为JWT。添加限流机制防止恶意请求。
4. 单测：当前有E2E测试，可以补充单元测试覆盖核心业务逻辑，提高代码质量。

