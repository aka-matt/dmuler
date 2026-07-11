# dmuler - MuleSoft 开发助手设计文档

## 1. 项目概述

- **项目名称**：dmuler
- **类型**：桌面应用（Wails + React）
- **核心功能**：Mule 项目静态检查 + 代码审查
- **目标用户**：MuleSoft 开发者

## 2. 技术栈

| 层级 | 技术 |
|------|------|
| 框架 | Wails v2 |
| 前端 | React 18 + TypeScript |
| 样式 | TailwindCSS + backdrop-filter 亚克力效果 |
| 后端 | Go 1.21+ |
| XML 解析 | Go 标准库 + xpath 第三方库 |

## 3. 核心功能

### 3.1 Flow 静态检查器

1. **扫描 Mule XML 文件** - 递归扫描目录，解析所有 .xml 文件
2. **命名规范检查** - 检查 flow/sub-flow/connector 命名是否统一
3. **配置检查** - HTTP Listener/Request/DB/JMS/Error Handler 配置合理性
4. **死代码检测** - 未引用的 flow/sub-flow、重复逻辑
5. **错误处理检查** - 缺失 error handler 的 flow
6. **敏感信息检测** - Logger 是否泄露密码、密钥等敏感信息
7. **Properties 引用检查** - `${...}` 引用是否在配置中存在
8. **DataWeave 复杂度检查** - 行数 + 嵌套层级检查

### 3.2 Mule 项目 Review 助手

输出分级清单，按类型分组：
- 🔴 严重问题 (Error)
- 🟡 警告 (Warning)
- 🟢 建议 (Suggestion)

按类别分组：
- 架构 (Architecture)
- 可维护性 (Maintainability)
- 性能 (Performance)
- 安全性 (Security)

### 3.3 分析方式

- **打开文件夹** - 用户点击按钮 → 系统弹出文件夹选择器 → 分析该目录下的所有 XML 文件

### 3.4 结果呈现

- **分级列表视图** - 按问题类型（严重/警告/建议）分组显示
- 每条结果包含：问题描述、文件路径、行号、所属类别

## 4. UI 设计

### 4.1 主题系统

支持三种主题，通过顶部菜单切换：
- **Light**：白色背景 (#FFFFFF) + 蓝色强调 (#0078D4)
- **Dark**：深灰背景 (#1E1E1E) + 亮蓝 (#60CDFF)
- **System**：自动跟随操作系统设置

### 4.2 亚克力效果

- 卡片背景：`rgba(255,255,255,0.7)` + `backdrop-blur(20px)`
- 边框高光：`border: 1px solid rgba(255,255,255,0.3)`
- 圆角：`rounded-2xl`
- 阴影：`shadow-soft`

### 4.3 布局结构

```
┌─────────────────────────────────────┐
│  [Logo] dmuler    [主题切换] [菜单] │  <- 顶部栏（亚克力）
├─────────────────────────────────────┤
│                                     │
│   [📂 打开文件夹]    [🔄 重新扫描]   │  <- 操作区
│                                     │
├─────────────────────────────────────┤
│  🔴 严重问题 (3)                     │
│  ┌─────────────────────────────┐    │
│  │ HTTP Listener 缺少超时配置  │    │
│  │ src/main.xml:23             │    │
│  └─────────────────────────────┘    │
│                                     │
│  🟡 警告 (5)                        │
│  ┌─────────────────────────────┐    │
│  │ Flow "getUserData" 过长     │    │
│  │ src/main.xml:45             │    │
│  └─────────────────────────────┘    │
│                                     │
│  🟢 建议 (2)                        │
│  ...                                │
└─────────────────────────────────────┘
```

### 4.4 组件列表

| 组件 | 说明 |
|------|------|
| Header | 顶部栏，含 Logo、主题切换、菜单 |
| ThemeToggle | 主题切换开关（Light/Dark/System） |
| ActionBar | 操作区，含打开文件夹、重新扫描按钮 |
| ResultsPanel | 结果面板，按严重程度分组显示 |
| FindingCard | 单条检查结果卡片 |

## 5. 项目结构

```
dmuler/
├── cmd/
│   └── main.go              # Wails 入口
├── internal/
│   ├── analyzer/
│   │   ├── checker.go       # 检查器接口定义
│   │   ├── naming.go        # 命名规范检查
│   │   ├── config.go        # 配置检查（HTTP/DB/JMS等）
│   │   ├── deadcode.go      # 死代码检测
│   │   ├── errorhandler.go  # 错误处理检查
│   │   ├── sensitive.go     # 敏感信息检测
│   │   ├── properties.go    # Properties 引用检查
│   │   └── dataweave.go     # DataWeave 复杂度检查
│   ├── reviewer/
│   │   └── reviewer.go      # Review 助手
│   ├── parser/
│   │   └── xml.go           # Mule XML 解析
│   └── models/
│       ├── finding.go       # 检查结果模型
│       └── project.go       # 项目模型
├── ui/
│   ├── src/
│   │   ├── App.tsx
│   │   ├── main.tsx
│   │   ├── components/
│   │   │   ├── Header.tsx
│   │   │   ├── ThemeToggle.tsx
│   │   │   ├── ActionBar.tsx
│   │   │   ├── ResultsPanel.tsx
│   │   │   └── FindingCard.tsx
│   │   ├── hooks/
│   │   │   └── useTheme.ts
│   │   └── styles/
│   │       └── globals.css
│   ├── index.html
│   ├── package.json
│   └── wailsjs/             # Wails 生成的 Go-JS 绑定
├── docs/
│   └── specs/               # 设计文档
├── wails.json
├── go.mod
└── README.md
```

## 6. 数据流

```
用户选择文件夹
       ↓
[Go] 扫描 XML 文件
       ↓
[Go] 并行执行各项检查
       ↓
[Go] 汇总 Finding 列表
       ↓
[Wails] 返回给前端
       ↓
[React] 按严重程度分组渲染
```

## 7. 检查规则详细说明

### 7.1 命名规范检查
- Flow 名称应符合 `snake_case` 或 `camelCase` 统一风格
- Sub-flow 名称应以 `sub_` 前缀
- Connector 名称应有明确语义

### 7.2 配置检查
| 组件 | 检查项 |
|------|--------|
| HTTP Listener | 超时配置、允许方法、CORS |
| HTTP Request | 超时、retry 配置 |
| DB | 连接池配置、事务处理 |
| JMS | 确认模式、重试策略 |
| Error Handler | 是否有 On Error Continue/Propagate |

### 7.3 死代码检测
- 未通过 `flow-reference` 调用的 flow/sub-flow
- 重复的 logger 配置（相同消息）
- 空的 error handler

### 7.4 DataWeave 复杂度
- 行数阈值：50 行标记为"可能过重"
- 嵌套层级：超过 3 层 if/map/filter 嵌套

## 8. 后续计划

- [ ] 实现 XML 解析器
- [ ] 实现各项检查器
- [ ] 实现 React UI
- [ ] 实现亚克力主题效果
- [ ] 测试与打包
