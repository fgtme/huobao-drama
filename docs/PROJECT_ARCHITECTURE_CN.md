# 项目架构与二次开发指南

## 1. 项目定位

`Huobao Drama` 是一个面向 AI 短剧生产的全流程平台，核心目标是把“剧本内容”逐步转换为“角色、场景、分镜、图片、视频和最终成片”。

它不是单一的聊天应用，而是一个偏生产流水线的内容生成系统，覆盖：

- 项目创建与管理
- 剧情/章节内容维护
- 角色提取与角色图生成
- 场景/背景提取与图片生成
- 分镜生成与分镜编辑
- 视频生成
- 时间线合成与剧集导出
- AI 服务配置管理

从代码结构上看，项目采用比较清晰的分层架构：

- API 层：负责 HTTP 路由与请求处理
- Application 层：负责业务编排与主流程
- Domain 层：负责核心数据模型定义
- Infrastructure 层：负责数据库、存储、FFmpeg 等基础设施
- Web 层：负责前端工作流页面与可视化编辑

参考入口：

- `main.go`
- `api/routes/routes.go`
- `application/services`
- `domain/models`
- `web/src`

---

## 2. 目录结构速览

推荐先从下面几个目录理解项目：

### 2.1 后端主干

- `main.go`：服务启动入口
- `api/routes`：统一路由注册
- `api/handlers`：HTTP Handler
- `application/services`：业务服务层
- `domain/models`：领域模型
- `infrastructure/database`：数据库初始化与自动迁移
- `infrastructure/storage`：本地存储
- `pkg/ai`：文本 AI 客户端抽象
- `pkg/image`：图片生成客户端抽象
- `pkg/video`：视频生成客户端抽象

### 2.2 前端主干

- `web/src/router/index.ts`：前端路由
- `web/src/views/drama`：项目/剧集相关页面
- `web/src/views/generation`：图片/视频生成页
- `web/src/views/settings`：AI 配置管理页
- `web/src/api`：前端调用后端 API 的封装

---

## 3. 启动流程

后端启动流程集中在 `main.go`：

1. 读取配置
2. 初始化日志
3. 连接数据库
4. 执行 GORM 自动迁移
5. 初始化本地存储
6. 初始化 Gin 路由
7. 启动 HTTP Server
8. 监听退出信号并优雅关闭

这意味着项目默认具备以下特征：

- 数据库结构由代码自动迁移维护
- 默认依赖本地文件存储
- 服务启动时就可以直接对外提供 API

相关文件：

- `main.go`
- `infrastructure/database/database.go`
- `infrastructure/storage/local_storage.go`
- `pkg/config/config.go`

---

## 4. 配置体系

示例配置在 `configs/config.example.yaml`。

主要配置分为：

- `app`：应用名、版本、调试模式、语言
- `server`：端口、Host、CORS、超时
- `database`：数据库类型与连接信息
- `storage`：本地存储路径、静态访问前缀
- `ai`：默认 AI 类型（当前更多是历史兼容字段）

需要注意：

### 4.1 AI 的实际运行配置主要不依赖 YAML

虽然配置文件中有 `ai.default_text_provider` 之类字段，但项目真正用于业务调用的 AI 配置，主要来自数据库中的 `ai_service_configs` 表，而不是固定写死在 YAML 里。

也就是说：

- YAML 更偏运行时基础配置
- AI Provider / BaseURL / APIKey / Model / Endpoint 主要由数据库维护

相关文件：

- `configs/config.example.yaml`
- `domain/models/ai_config.go`
- `application/services/ai_service.go`

---

## 5. 核心数据模型

项目最核心的数据关系定义在 `domain/models/drama.go`。

### 5.1 Drama（项目）

`Drama` 是整个短剧项目根对象，包含：

- 标题、描述、题材、风格、状态
- 剧集列表
- 角色列表
- 场景列表
- 道具列表

### 5.2 Episode（剧集）

`Episode` 表示单集内容，核心字段有：

- `episode_number`
- `title`
- `script_content`
- `description`
- `duration`
- `video_url`

每个 `Episode` 可以关联：

- 多个 `Storyboard`
- 多个 `Character`
- 多个 `Scene`

### 5.3 Character（角色）

角色包含名称、外观、性格、声音风格、形象图等信息，并通过多对多关系和剧集关联。

### 5.4 Scene（场景）

场景更像“背景/环境资源”的抽象，通常用于承接某一类地点与时间信息，并可附带背景图。

### 5.5 Storyboard（分镜）

`Storyboard` 是最关键的中间生产单元，它连接：

- 剧集内容
- 场景
- 角色
- 图片提示词
- 视频提示词
- 已生成的图与视频

它本质上就是“镜头级生产对象”。

### 5.6 生成任务模型

项目还有三类重要生成记录：

- `ImageGeneration`
- `VideoGeneration`
- `VideoMerge`

它们分别记录：

- 请求参数
- 当前状态
- 生成结果 URL
- 本地路径
- 错误信息

### 5.7 异步任务模型

`AsyncTask` 用于承载所有长耗时流程的状态：

- `pending`
- `processing`
- `completed`
- `failed`

前端很多地方都是先拿到 `task_id`，再轮询任务状态。

相关文件：

- `domain/models/drama.go`
- `domain/models/image_generation.go`
- `domain/models/video_generation.go`
- `domain/models/video_merge.go`
- `domain/models/task.go`

---

## 6. API 层结构

所有核心路由集中注册在 `api/routes/routes.go`。

主要能力分组如下：

### 6.1 项目管理

- `/api/v1/dramas`

负责：

- 创建项目
- 查询项目详情
- 更新项目
- 删除项目
- 保存大纲
- 保存角色
- 保存剧集
- 保存流程进度

### 6.2 AI 配置管理

- `/api/v1/ai-configs`

负责：

- 创建 AI 配置
- 测试连接
- 更新配置
- 删除配置
- 获取配置列表

### 6.3 角色/内容生成

- `/api/v1/generation/characters`
- `/api/v1/episodes/:episode_id/characters/extract`

### 6.4 分镜相关

- `/api/v1/episodes/:episode_id/storyboards`
- `/api/v1/storyboards`
- `/api/v1/storyboards/:id/frame-prompt`

### 6.5 图片生成

- `/api/v1/images`
- `/api/v1/images/scene/:scene_id`
- `/api/v1/images/episode/:episode_id/batch`

### 6.6 视频生成

- `/api/v1/videos`
- `/api/v1/videos/image/:image_gen_id`
- `/api/v1/videos/episode/:episode_id/batch`

### 6.7 最终合成

- `/api/v1/video-merges`
- `/api/v1/episodes/:episode_id/finalize`

### 6.8 异步任务状态

- `/api/v1/tasks/:task_id`

相关文件：

- `api/routes/routes.go`
- `api/handlers`

---

## 7. Application 层主流程

项目真正的业务编排都在 `application/services`。

可以把它理解为“整个生产流水线的总指挥层”。

### 7.1 剧情与项目管理：`DramaService`

负责：

- 创建项目
- 获取项目详情
- 列表查询
- 保存 Outline
- 保存角色
- 保存剧集
- 保存工作流进度

项目详情读取时会把：

- 剧集
- 角色
- 场景
- 分镜
- 分镜关联道具

一起预加载出来，方便前端直接渲染整个项目树。

相关文件：

- `application/services/drama_service.go`

### 7.2 角色提取：`ScriptGenerationService`

该服务负责从剧情/大纲文本中提取角色。

核心流程：

1. 校验项目是否存在
2. 创建异步任务 `character_generation`
3. 后台调用文本 AI
4. 把返回的 JSON 解析成角色数组
5. 去重后写入数据库
6. 如有剧集 ID，则建立剧集和角色的关联
7. 更新任务状态与结果

这一层依赖：

- `PromptI18n` 生成提示词
- `AIService` 选模型并调用
- `SafeParseAIJSON` 解析大模型返回

相关文件：

- `application/services/script_generation_service.go`
- `application/services/prompt_i18n.go`
- `pkg/utils/json_parser.go`

### 7.3 分镜生成：`StoryboardService`

这是项目最核心的服务之一。

核心流程：

1. 读取剧集脚本内容
2. 获取项目内角色列表
3. 获取项目内场景列表
4. 拼装结构化提示词
5. 创建异步任务 `storyboard_generation`
6. 后台调用文本模型生成分镜 JSON
7. 兼容解析两种格式：
   - 数组格式
   - `{ storyboards: [...] }` 对象格式
8. 生成图片提示词和视频提示词
9. 保存到 `storyboards` 表
10. 更新剧集时长与任务结果

这个服务是“文字脚本 -> 镜头级生产对象”的关键桥梁。

相关文件：

- `application/services/storyboard_service.go`

### 7.4 帧提示词生成：`FramePromptService`

该服务进一步围绕单个分镜生成：

- 首帧提示词
- 关键帧提示词
- 尾帧提示词
- 分镜板组合提示词
- 动作序列提示词

它的本质是把“分镜信息”继续细分成更适合出图/视频的提示词。

相关文件：

- `application/services/frame_prompt_service.go`

### 7.5 图片生成：`ImageGenerationService`

负责：

- 创建图片生成记录
- 选择图片生成客户端
- 处理参考图
- 调用远程图片模型
- 轮询任务状态（如需要）
- 下载结果或记录远程结果
- 更新状态与错误信息

支持的图片类型覆盖：

- 角色图
- 场景图
- 分镜图
- 背景图
- 上传转素材

相关文件：

- `application/services/image_generation_service.go`
- `pkg/image`

### 7.6 视频生成：`VideoGenerationService`

负责：

- 创建视频生成记录
- 根据 provider 选择视频客户端
- 支持单图、首尾帧、多参考图等模式
- 轮询任务状态
- 本地化视频资源
- 更新视频尺寸、时长、首帧图等元数据

该服务启动时还会自动执行 `RecoverPendingTasks()`，用于服务重启后的任务恢复。

相关文件：

- `application/services/video_generation_service.go`
- `pkg/video`

### 7.7 最终合成：`VideoMergeService`

负责根据时间线数据，把素材库/分镜视频整合成最终剧集视频。

核心逻辑：

1. 查询剧集和分镜
2. 接收前端时间线 clips
3. 优先从素材库 `Asset` 选择视频
4. 如果素材库没有，再回退到 `VideoGeneration` 或 `Storyboard.video_url`
5. 构建 `SceneClip`
6. 调用视频合成客户端/FFmpeg 合成
7. 返回最终结果

相关文件：

- `application/services/video_merge_service.go`

### 7.8 任务状态管理：`TaskService`

负责：

- 创建任务
- 更新状态
- 更新错误
- 更新结果
- 查询任务
- 根据资源查询任务列表

它是所有长任务流程的公共基础设施。

相关文件：

- `application/services/task_service.go`

---

## 8. 前端工作流如何映射后端流程

前端主工作流页面在：

- `web/src/views/drama/EpisodeWorkflow.vue`

页面按阶段拆成三个主要步骤：

1. 内容阶段
2. 图片生成阶段
3. 分镜/拆分/后续制作阶段

这和后端整体流程是对应的：

### 阶段一：内容准备

- 保存章节内容
- 提取角色
- 提取场景/背景

### 阶段二：图片生产

- 角色图生成
- 场景/背景图生成
- 分镜图生成

### 阶段三：镜头与视频生产

- 分镜编辑
- 帧提示词
- 视频生成
- 时间线编辑
- 最终合成

因此如果你要从“用户视角”理解系统，最建议先看这个页面，再顺着接口追到 service 层。

相关文件：

- `web/src/views/drama/EpisodeWorkflow.vue`
- `web/src/router/index.ts`

---

## 9. AI 能力架构

项目把 AI 分成三条能力线：

- 文本模型：`pkg/ai`
- 图片模型：`pkg/image`
- 视频模型：`pkg/video`

### 9.1 文本模型抽象

统一接口定义在：

- `pkg/ai/client.go`

接口包含：

- `GenerateText`
- `GenerateImage`
- `TestConnection`

当前文本模型实现包括：

- `OpenAIClient`
- `GeminiClient`
- `ClaudeClient`

其中：

- `OpenAIClient` 同时承担所有 OpenAI-compatible 协议的厂商接入
- `GeminiClient` 走 Google 原生接口
- `ClaudeClient` 走 Anthropic Messages API

相关文件：

- `pkg/ai/openai_client.go`
- `pkg/ai/gemini_client.go`
- `pkg/ai/claude_client.go`

### 9.2 图片模型抽象

统一接口定义在：

- `pkg/image/image_client.go`

当前实现包括：

- OpenAI 图片接口
- Gemini 图片接口
- 火山引擎图片接口

### 9.3 视频模型抽象

统一接口定义在：

- `pkg/video/video_client.go`

当前实现包括：

- OpenAI Sora
- Chatfire
- 火山引擎 / 豆包 / Ark
- MiniMax
- Runway
- Pika

### 9.4 AI 配置选择机制

AI 选择由 `AIService` 完成。

大致逻辑：

1. 从数据库中读取指定 `service_type` 的激活配置
2. 按优先级降序选默认配置
3. 若指定了模型，则按模型匹配配置
4. 根据 `provider` 选择具体 client
5. 生成请求并返回统一接口

这套设计的好处是：

- 不需要在业务代码里写死厂商
- 同一类型服务可以配置多个模型
- 可以通过调整优先级切换默认模型

相关文件：

- `application/services/ai_service.go`
- `domain/models/ai_config.go`

---

## 10. Claude 文本客户端的当前可用性说明

当前项目已经加入了 `ClaudeClient`，后端接入路径是完整的。

### 10.1 已完成的部分

- 已实现独立客户端：`pkg/ai/claude_client.go`
- 已接入 `AIService.CreateConfig`
- 已接入 `AIService.UpdateConfig`
- 已接入 `AIService.TestConnection`
- 已接入 `AIService.GetAIClient`
- 已接入 `AIService.GetAIClientForModel`

因此从“后端代码链路是否能工作”的角度，Claude 作为文本模型是可行的。

### 10.2 实际定位

这里接入的是 `Anthropic Claude Messages API`，而不是“Claude Code 产品本身”的协议接口。

对于本项目来说，这没有问题，因为项目需要的是“文本生成能力”，而不是完整的代码代理运行时能力。

### 10.3 当前适合的用途

Claude 适合用于：

- 角色提取
- 分镜 JSON 生成
- 帧提示词生成
- 背景提取等长文本结构化任务

### 10.4 当前注意点

- 当前前端配置页还没有把 `anthropic/claude` 作为单独 provider 明确暴露
- 但如果后端配置已经入库，后端服务链路本身是可用的
- 因此在“后端可用即可”的前提下，当前实现是可接受的

---

## 11. 一次完整的生产链路示例

可以把系统理解成下面这条链：

```text
创建项目 Drama
  ↓
创建/保存剧集 Episode
  ↓
填写章节脚本 script_content
  ↓
AI 提取角色 Character
  ↓
AI 提取场景/背景 Scene
  ↓
AI 生成分镜 Storyboard
  ↓
生成图片提示词 / 视频提示词
  ↓
生成角色图 / 场景图 / 分镜图
  ↓
生成镜头视频 VideoGeneration
  ↓
前端时间线编排
  ↓
最终视频合成 VideoMerge
  ↓
剧集成片导出
```

这条链路是理解整个项目最重要的主线。

---

## 12. 二次开发如何快速上手

如果你需要修改或新增功能，建议按下面顺序切入。

### 12.1 第一步：先判断改动属于哪一层

#### A. 只是接口字段变化

优先看：

- `api/handlers`
- `application/services`
- `domain/models`

#### B. 只是 AI 输出质量问题

优先看：

- `application/services/prompt_i18n.go`
- 对应 `service` 中的提示词拼装逻辑

一般不是先改 handler。

#### C. 只是换模型/换服务商

优先看：

- `application/services/ai_service.go`
- `pkg/ai`
- `pkg/image`
- `pkg/video`

#### D. 只是页面交互变化

优先看：

- `web/src/views/...`
- `web/src/api/...`
- `web/src/types/...`

### 12.2 第二步：沿着一条调用链看透

推荐使用“页面 -> API -> Handler -> Service -> Model”的方式跟踪。

比如你要改“分镜生成”：

1. 前端页面按钮在 `web/src/views/...`
2. 调用封装在 `web/src/api/...`
3. 后端入口在 `api/handlers/storyboard.go`
4. 主逻辑在 `application/services/storyboard_service.go`
5. 持久化结构在 `domain/models/drama.go`

### 12.3 第三步：优先改 Service，不要把逻辑塞进 Handler

当前项目整体风格是：

- Handler 做参数接收和返回
- Service 做业务逻辑

保持这个分层会让后续维护轻松很多。

### 12.4 第四步：长任务统一走 TaskService 模式

如果你新增一个耗时功能，比如：

- AI 摘要生成
- 批量素材分析
- 自动配音

建议直接复用这套模式：

1. `CreateTask`
2. 开 goroutine 处理
3. `UpdateTaskStatus`
4. `UpdateTaskResult` / `UpdateTaskError`

这样前端接入也最自然。

### 12.5 第五步：新增 AI Provider 的标准做法

#### 文本模型

如果新厂商兼容 OpenAI 协议：

- 大概率无需新写 client
- 直接复用 `OpenAIClient`
- 配好 `base_url`、`endpoint`、`model` 即可

如果新厂商不兼容 OpenAI 协议：

- 新建独立 client
- 实现 `AIClient` 接口
- 在 `AIService` 中加入 provider 分支

#### 图片/视频模型

同理，在对应的 `pkg/image` 或 `pkg/video` 中新增客户端，并在对应 service 的 provider 选择逻辑中注册。

---

## 13. 推荐阅读顺序

如果是第一次接手项目，建议按以下顺序阅读：

1. `README-CN.md`
2. `main.go`
3. `api/routes/routes.go`
4. `domain/models/drama.go`
5. `domain/models/task.go`
6. `application/services/ai_service.go`
7. `application/services/drama_service.go`
8. `application/services/script_generation_service.go`
9. `application/services/storyboard_service.go`
10. `application/services/image_generation_service.go`
11. `application/services/video_generation_service.go`
12. `application/services/video_merge_service.go`
13. `web/src/views/drama/EpisodeWorkflow.vue`

这样可以最快建立完整心智模型。

---

## 14. 总结

这个项目最重要的理解方式不是“它有哪些表”，而是“它是一条怎样的生产流水线”。

最核心的主线可以概括成一句话：

**剧本内容 -> 角色/场景 -> 分镜 -> 图片 -> 视频 -> 时间线 -> 成片**

只要你抓住这条链，后续无论是：

- 调整 AI 产出
- 增加一个字段
- 接入新的模型
- 新增一个生产环节
- 修改前端工作流

都能很快找到对应的切入点。

