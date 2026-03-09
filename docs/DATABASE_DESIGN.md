# 智学英语助手 - 数据库设计

## 1. 数据库选型

- **主数据库**: PostgreSQL 15+
- **缓存**: Redis 7+
- **字符集**: UTF-8

## 2. 表结构设计

### 2.1 用户表 (users)

```sql
CREATE TABLE users (
    id              BIGSERIAL PRIMARY KEY,
    username        VARCHAR(50) UNIQUE NOT NULL,
    email           VARCHAR(100) UNIQUE NOT NULL,
    password_hash   VARCHAR(255) NOT NULL,
    nickname        VARCHAR(50),
    avatar_url      VARCHAR(255),
    age             INTEGER CHECK (age >= 3 AND age <= 100),
    english_level   VARCHAR(20) DEFAULT 'beginner', -- beginner, intermediate, advanced
    learning_goal   TEXT,
    daily_goal_min  INTEGER DEFAULT 15, -- 每日学习目标（分钟）
    status          INTEGER DEFAULT 1, -- 0: 禁用, 1: 正常
    last_login_at   TIMESTAMP,
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_status ON users(status);
```

### 2.2 教材表 (materials)

```sql
CREATE TABLE materials (
    id              BIGSERIAL PRIMARY KEY,
    title           VARCHAR(200) NOT NULL,
    description     TEXT,
    category        VARCHAR(50), -- 分类：日常对话、商务英语、考试等
    difficulty      VARCHAR(20) DEFAULT 'beginner', -- beginner, intermediate, advanced
    content_type    VARCHAR(20) DEFAULT 'dialogue', -- dialogue, vocabulary, grammar, reading
    cover_image     VARCHAR(255),
    audio_url       VARCHAR(255),
    content         JSONB NOT NULL, -- 教材内容（对话、词汇等）
    vocabulary      JSONB, -- 相关词汇列表
    grammar_points  JSONB, -- 语法要点
    duration_min    INTEGER, -- 预计学习时长
    order_num       INTEGER DEFAULT 0, -- 排序
    status          INTEGER DEFAULT 1, -- 0: 下架, 1: 上架
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_materials_category ON materials(category);
CREATE INDEX idx_materials_difficulty ON materials(difficulty);
CREATE INDEX idx_materials_status ON materials(status);
CREATE INDEX idx_materials_content_type ON materials(content_type);
```

### 2.3 学生进度表 (student_progress)

```sql
CREATE TABLE student_progress (
    id                  BIGSERIAL PRIMARY KEY,
    user_id             BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    material_id         BIGINT NOT NULL REFERENCES materials(id) ON DELETE CASCADE,
    status              VARCHAR(20) DEFAULT 'not_started', -- not_started, in_progress, completed
    completion_percent  DECIMAL(5,2) DEFAULT 0.00, -- 完成百分比
    current_section     INTEGER DEFAULT 0, -- 当前学习到的章节
    total_sections      INTEGER DEFAULT 0, -- 总章节数
    study_count         INTEGER DEFAULT 0, -- 学习次数
    last_study_at       TIMESTAMP,
    completed_at        TIMESTAMP,
    created_at          TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at          TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    UNIQUE(user_id, material_id)
);

CREATE INDEX idx_progress_user_id ON student_progress(user_id);
CREATE INDEX idx_progress_material_id ON student_progress(material_id);
CREATE INDEX idx_progress_status ON student_progress(status);
```

### 2.4 学习记录表 (study_records)

```sql
CREATE TABLE study_records (
    id              BIGSERIAL PRIMARY KEY,
    user_id         BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    material_id     BIGINT REFERENCES materials(id) ON DELETE SET NULL,
    record_type     VARCHAR(30) NOT NULL, -- dialogue, vocabulary, pronunciation, grammar
    section_id      INTEGER, -- 章节ID
    user_input      TEXT, -- 用户输入（语音转文本或文本）
    ai_response     TEXT, -- AI 回复
    audio_url       VARCHAR(255), -- 用户录音URL
    duration_sec    INTEGER, -- 学习时长（秒）
    study_date      DATE DEFAULT CURRENT_DATE,
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_records_user_id ON study_records(user_id);
CREATE INDEX idx_records_material_id ON study_records(material_id);
CREATE INDEX idx_records_study_date ON study_records(study_date);
CREATE INDEX idx_records_type ON study_records(record_type);
```

### 2.5 对话历史表 (conversation_history)

```sql
CREATE TABLE conversation_history (
    id              BIGSERIAL PRIMARY KEY,
    user_id         BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    session_id      VARCHAR(64) NOT NULL, -- 会话ID
    material_id     BIGINT REFERENCES materials(id) ON DELETE SET NULL,
    role            VARCHAR(20) NOT NULL, -- user, assistant, system
    content         TEXT NOT NULL,
    content_type    VARCHAR(20) DEFAULT 'text', -- text, audio
    audio_url       VARCHAR(255),
    emotion         VARCHAR(20), -- 情绪分析结果
    tokens_used     INTEGER, -- 使用的token数
    latency_ms      INTEGER, -- 响应延迟（毫秒）
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_conversation_user_id ON conversation_history(user_id);
CREATE INDEX idx_conversation_session_id ON conversation_history(session_id);
CREATE INDEX idx_conversation_created_at ON conversation_history(created_at);
```

### 2.6 评分记录表 (score_records)

```sql
CREATE TABLE score_records (
    id                  BIGSERIAL PRIMARY KEY,
    user_id             BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    study_record_id     BIGINT REFERENCES study_records(id) ON DELETE SET NULL,
    score_type          VARCHAR(30) NOT NULL, -- pronunciation, grammar, fluency, completeness
    overall_score       DECIMAL(4,2) NOT NULL, -- 总分 (0-100)
    details             JSONB, -- 详细评分结果
    -- pronunciation 详情
    accuracy_score      DECIMAL(4,2), -- 准确度
    fluency_score       DECIMAL(4,2), -- 流利度
    completeness_score  DECIMAL(4,2), -- 完整度
    -- 发音细节
    word_scores         JSONB, -- 单词级别评分
    -- 语法细节
    error_count         INTEGER,
    error_details       JSONB, -- 错误详情
    reference_text      TEXT, -- 参考文本
    user_audio_url      VARCHAR(255), -- 用户录音
    created_at          TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_scores_user_id ON score_records(user_id);
CREATE INDEX idx_scores_study_record_id ON score_records(study_record_id);
CREATE INDEX idx_scores_type ON score_records(score_type);
CREATE INDEX idx_scores_created_at ON score_records(created_at);
```

### 2.7 学习统计表 (learning_stats)

```sql
CREATE TABLE learning_stats (
    id                  BIGSERIAL PRIMARY KEY,
    user_id             BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    stat_date           DATE NOT NULL,
    study_duration_min  INTEGER DEFAULT 0, -- 学习时长（分钟）
    dialogue_count      INTEGER DEFAULT 0, -- 对话次数
    vocabulary_count    INTEGER DEFAULT 0, -- 学习词汇数
    pronunciation_avg   DECIMAL(4,2), -- 平均发音得分
    grammar_avg         DECIMAL(4,2), -- 平均语法得分
    streak_days         INTEGER DEFAULT 0, -- 连续学习天数
    created_at          TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at          TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    UNIQUE(user_id, stat_date)
);

CREATE INDEX idx_stats_user_id ON learning_stats(user_id);
CREATE INDEX idx_stats_date ON learning_stats(stat_date);
```

### 2.8 系统配置表 (system_configs)

```sql
CREATE TABLE system_configs (
    id          BIGSERIAL PRIMARY KEY,
    config_key  VARCHAR(100) UNIQUE NOT NULL,
    config_value TEXT NOT NULL,
    description TEXT,
    updated_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## 3. 数据库关系图

```
┌─────────────┐       ┌─────────────────┐       ┌─────────────┐
│    users    │◄──────┤ student_progress│──────►│  materials  │
└──────┬──────┘       └─────────────────┘       └─────────────┘
       │
       │    ┌─────────────────┐
       └───►│  study_records  │
       │    └─────────────────┘
       │
       │    ┌─────────────────────┐
       └───►│ conversation_history│
       │    └─────────────────────┘
       │
       │    ┌───────────────┐
       └───►│  score_records│
       │    └───────────────┘
       │
       │    ┌───────────────┐
       └───►│ learning_stats│
            └───────────────┘
```

## 4. 索引策略

### 4.1 高频查询索引
- `users.email` - 登录查询
- `student_progress.user_id` - 进度查询
- `study_records.user_id + study_date` - 学习记录查询
- `conversation_history.session_id` - 会话查询

### 4.2 全文搜索索引
```sql
-- 教材内容全文搜索
CREATE INDEX idx_materials_content_search ON materials USING gin(to_tsvector('english', content::text));
```

## 5. 数据迁移脚本

```sql
-- 初始化管理员账户
INSERT INTO users (username, email, password_hash, nickname, status) 
VALUES ('admin', 'admin@example.com', '$2a$10$...', '管理员', 1);

-- 初始化示例教材
INSERT INTO materials (title, description, category, difficulty, content_type, content) 
VALUES (
    'Daily Greetings',
    'Learn basic English greetings for daily conversations',
    'daily_conversation',
    'beginner',
    'dialogue',
    '{
        "dialogues": [
            {"role": "A", "text": "Good morning! How are you today?"},
            {"role": "B", "text": "I''m fine, thank you. And you?"}
        ]
    }'::jsonb
);
```

## 6. 备份策略

- **全量备份**: 每日凌晨 2:00
- **增量备份**: 每 4 小时
- **保留周期**: 7 天

## 7. 分区策略

对于大表（conversation_history, study_records）按时间分区：

```sql
-- 按月分区示例
CREATE TABLE conversation_history_2024_01 PARTITION OF conversation_history
    FOR VALUES FROM ('2024-01-01') TO ('2024-02-01');
```
