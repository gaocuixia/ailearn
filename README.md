# 单词复习应用

一个基于Go语言和Gin框架开发的单词复习应用，支持根据艾宾浩斯遗忘曲线生成复习计划和题目。

## 功能特性

- 支持单词复习计划管理
- 自动生成多种类型的复习题目：
  - 选择正确的中文含义
  - 选择正确的英文单词
  - 选择正确的发音
- 支持JSON文件存储数据

## 技术栈

- Go 1.21+
- Gin Web框架
- 纯JSON文件存储（无需数据库）

## 项目结构

```
├── data.json           # 单词数据存储文件
├── go.mod              # Go模块依赖
├── go.sum              # 依赖校验和
├── main.go             # 应用入口
├── model/              # 数据模型
│   └── models.go
└── service/            # 业务逻辑
    ├── json_word_service.go  # JSON存储实现
    └── word_service.go       # 数据库存储实现
```

## 快速开始

### 构建应用

```bash
export GOROOT=/usr/local/opt/go/libexec  # 设置正确的Go安装路径
CGO_ENABLED=0 go build -o wordsapp
```

### 运行应用

```bash
./wordsapp
```

应用将在 `http://localhost:8080` 启动。

## API接口

### 获取待复习单词

```
GET /pending_review_words?user_id=1
```

**请求参数：**
- `user_id`：用户ID（必填）

**响应示例：**
```json
{
  "words": [
    {
      "word_id": 1,
      "word_name": "apple",
      "explains": "苹果",
      "pronounce_us": "ˈæpl",
      "created_at": "2025-12-29T17:00:00Z",
      "updated_at": "2025-12-29T17:00:00Z"
    }
  ],
  "questions": [
    {
      "question_type": "choose_cn",
      "stem": "apple",
      "options": [
        {"option_id": 1, "content": "苹果"},
        {"option_id": 2, "content": "香蕉"}
      ],
      "correct_index": 0
    }
  ]
}
```

## 部署到Zeabur

1. 将代码推送到GitHub仓库
2. 登录Zeabur平台
3. 创建新应用
4. 选择"从GitHub导入"
5. 选择你的仓库并部署

## 开发说明

### 数据结构

- `words`：单词基本信息
- `word_resite_records`：单词复习记录
- `answer_list`：答案选项库

### 扩展建议

- 添加用户认证系统
- 支持单词添加和编辑
- 实现复习结果统计和分析
- 添加更多题目类型

## 许可证

MIT