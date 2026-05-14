# 财经UP主分析项目计划

## 项目概述
构建一个分析各社交平台财经UP主预测局势的系统，支持多种数据源（音频、视频、文字、图片），采用Go语言实现模块化、高内聚低耦合的架构。

---

## 一、架构设计原则

### 1.1 核心原则
- **高内聚低耦合**：每个模块职责单一，模块间通过接口通信
- **独立入口处理**：4种数据入口（音频/视频/文字/图片）各自独立成文件
- **统一数据抽象**：不同入口处理后统一为中间数据结构
- **行业分类完整性**：避免过度拆分，如"光伏"包含所有相关子领域作为一个整体模块

### 1.2 模块划分策略
```
入口层（4个独立文件）
    ↓
预处理层（统一数据格式）
    ↓
分析层（NLP/多模态处理）
    ↓
行业/主题识别层
    ↓
存储层（预测记录）
```

---

## 二、目录结构设计

```
财经up分析/
├── cmd/                      # 入口点
│   └── analyzer/             # 主程序
│       └── main.go
├── internal/                 # 内部包
│   ├── extractor/           # 数据提取器（4个入口文件）
│   │   ├── audio.go         # 音频处理
│   │   ├── video.go         # 视频处理
│   │   ├── text.go          # 文本处理
│   │   └── image.go         # 图片处理
│   ├── processor/           # 数据处理器
│   │   ├── audio_processor.go
│   │   ├── video_processor.go
│   │   ├── text_processor.go
│   │   └── image_processor.go
│   ├── analyzer/           # 分析引擎
│   │   ├── sentiment.go    # 情绪分析
│   │   ├── topic.go         # 主题识别
│   │   └── prediction.go    # 预测提取
│   ├── domain/              # 领域/行业分类（不可拆分的整体模块）
│   │   ├── energy.go        # 能源领域（包含光伏、风电、储能等）
│   │   ├── tech.go          # 科技领域
│   │   ├── finance.go       # 金融领域
│   │   ├── realestate.go    # 房地产领域
│   │   └── custom.go        # 自定义领域
│   ├── storage/             # 存储层
│   │   ├── repository.go    # 数据仓库接口
│   │   └── sqlite.go        # SQLite实现
│   ├── model/               # 数据模型
│   │   ├── content.go       # 内容模型
│   │   ├── prediction.go    # 预测模型
│   │   └── up主.go          # UP主模型
│   └── pipeline/            # 处理流水线
│       └── pipeline.go      # 统一处理流水线
├── pkg/                     # 公共工具包
│   ├── logger/              # 日志
│   ├── config/              # 配置
│   └── utils/               # 工具函数
├── configs/                 # 配置文件
│   └── config.yaml
├── go.mod
└── go.sum
```

---

## 三、数据入口处理设计（4个独立文件）

### 3.1 音频处理器 (audio.go)
```go
// 职责：处理音频文件/流
// 输入：MP3/WAV/音频URL
// 处理流程：
//   1. 音频格式标准化
//   2. 语音识别（ASR）转文本
//   3. 输出文本内容
// 输出：文本内容 + 元数据（时长、采样率等）
```

### 3.2 视频处理器 (video.go)
```go
// 职责：处理视频文件/流
// 输入：MP4/AVI/视频URL
// 处理流程：
//   1. 抽帧提取关键画面
//   2. 视频OCR识别文字
//   3. 音频提取转文本（调用audio.go逻辑）
//   4. 输出文本内容 + 关键帧
// 输出：文本内容 + 关键帧图片列表
```

### 3.3 文本处理器 (text.go)
```go
// 职责：处理纯文本内容
// 输入：文章/评论/弹幕/字幕文件
// 处理流程：
//   1. 文本清洗（去除HTML/特殊字符）
//   2. 分句分词
//   3. 输出结构化文本
// 输出：清洗后的文本内容
```

### 3.4 图片处理器 (image.go)
```go
// 职责：处理图片内容
// 输入：图片文件/图表/截图
// 处理流程：
//   1. 图片格式标准化
//   2. OCR文字识别
//   3. 图表分析（如果包含图表）
//   输出：识别的文本 + 图表数据
// 输出：文本内容 + 图片元数据
```

---

## 四、数据处理流程

### 4.1 统一数据抽象
所有入口处理后统一输出为 `Content` 结构：
```go
type Content struct {
    ID          string
    SourceType  SourceType  // audio/video/text/image
    Up主ID      string
    Platform    string      // bilibili/weibo/xiaohongshu等
    RawText     string      // 原始文本
    Timestamp   time.Time
    Metadata    map[string]interface{}
}
```

### 4.2 分析流水线
```
Content → 情绪分析 → 主题识别 → 预测提取 → 领域分类 → 存储
```

---

## 五、行业/主题模块设计（整体不可拆分）

### 5.1 领域定义原则
- **能源领域（energy.go）**：光伏、风电、储能、核电、火电、水电、电网等作为一个整体
  - 不会拆分为"光伏模块"、"风电模块"
  - 统一在Energy领域下管理
  
- **科技领域（tech.go）**：半导体、AI、新能源汽车、消费电子等
  
- **金融领域（finance.go）**：股票、债券、基金、汇率等

- **房地产领域（realestate.go）**：住宅、商业地产、物业等

### 5.2 领域识别器
```go
type DomainClassifier interface {
    Classify(text string) ([]Domain, float64)  // 返回领域及置信度
    IsPrediction(text string) bool              // 判断是否为预测性内容
}

type EnergyDomain struct {
    keywords    []string  // 能源相关关键词
    entities    []string  // 能源相关实体（公司、产品）
}

func (e *EnergyDomain) Classify(text string) ([]Domain, float64) {
    // 实现领域分类逻辑
}
```

---

## 六、预测提取与存储

### 6.1 预测模型
```go
type Prediction struct {
    ID            string
    Up主ID        string
    ContentID     string
    Domain        Domain      // 所属领域
    PredictionText string     // 预测原文
    Target        string      // 预测目标（如：某股票、某行业）
    Direction     string      // 多/空、涨/跌、看好/看衰
    TimeHorizon   string      // 短期/中期/长期
    CreatedAt     time.Time
    Verified      bool        // 是否已验证
    ActualResult  string      // 实际结果（后续补充）
}
```

### 6.2 存储层设计
```go
type Repository interface {
    SaveContent(content *Content) error
    SavePrediction(prediction *Prediction) error
    GetUp主ByID(id string) (*Up主, error)
    GetPredictionsByUp主(up主ID string) ([]*Prediction, error)
    GetPredictionsByDomain(domain Domain) ([]*Prediction, error)
}
```

---

## 七、实现步骤

### 第一阶段：项目初始化
1. 创建Go模块 `go mod init`
2. 设计目录结构
3. 创建数据模型（model包）
4. 创建配置文件

### 第二阶段：入口处理层
5. 实现 `extractor/audio.go`
6. 实现 `extractor/video.go`
7. 实现 `extractor/text.go`
8. 实现 `extractor/image.go`

### 第三阶段：处理流水线
9. 实现 `processor/` 各处理器
10. 实现 `pipeline/pipeline.go`

### 第四阶段：分析引擎
11. 实现 `analyzer/sentiment.go`
12. 实现 `analyzer/topic.go`
13. 实现 `analyzer/prediction.go`

### 第五阶段：领域分类
14. 实现 `domain/energy.go`
15. 实现 `domain/tech.go`
16. 实现其他领域模块

### 第六阶段：存储与集成
17. 实现 `storage/repository.go`
18. 实现 `storage/sqlite.go`
19. 实现主程序 `cmd/analyzer/main.go`

### 第七阶段：测试与优化
20. 编写单元测试
21. 集成测试
22. 性能优化

---

## 八、技术选型

### 8.1 核心依赖
- **日志**：zerolog/zap
- **配置**：viper
- **数据库**：sqlite3（轻量级）
- **语音识别**：whisper（本地）或第三方API
- **NLP处理**：go-nlp / 自实现轻量级分析
- **OCR**：PaddleOCR / Tesseract

### 8.2 可选扩展
- gRPC用于微服务拆分
- Kafka用于数据流处理
- Redis用于缓存

---

## 九、关键设计决策

### 9.1 为什么要4个独立文件？
- **职责清晰**：每个入口的处理逻辑完全不同，独立文件便于维护
- **扩展性**：新增数据源只需添加新文件，不影响现有代码
- **测试性**：每个处理器可独立测试
- **解耦**：不同入口的依赖（如OCR库、ASR库）相互独立

### 9.2 为什么领域模块不可拆分？
- **语义完整性**：光伏、风电都是能源转型的一部分，拆分会丢失关联性
- **避免爆炸式增长**：如果每个细分领域都拆成模块，模块数会指数级增长
- **统一分析**：同一领域的预测可以交叉验证、相互参考

### 9.3 如何保证不合并模块？
- 在 `domain/` 包下，每个文件代表一个大领域
- 文件内部可以定义子类型（如 `EnergyType`），但不出现在包级别
- 通过接口 `DomainClassifier` 统一管理

---

## 十、验证标准

- [ ] 4个入口处理器独立运行，互不依赖
- [ ] 任何入口的修改不影响其他入口
- [ ] 新增一个领域模块只需创建新文件，不修改现有文件
- [ ] 预测记录包含完整的上下文信息
- [ ] 单元测试覆盖率达到80%以上

---

## 十一、风险与应对

| 风险 | 应对措施 |
|------|----------|
| 多入口处理逻辑相似代码多 | 提取公共工具函数到 `pkg/utils/` |
| 领域分类不够准确 | 支持关键词 + 规则 + ML混合方式 |
| 预测提取召回率低 | 逐步完善预测句式模板库 |
| 存储性能瓶颈 | 批量写入 + 索引优化 |
