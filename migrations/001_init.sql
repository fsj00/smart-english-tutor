-- 智学英语助手 - 数据库初始化脚本
-- PostgreSQL 15+

-- 启用UUID扩展
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 用户表
CREATE TABLE IF NOT EXISTS users (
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

CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_status ON users(status);

-- 教材表
CREATE TABLE IF NOT EXISTS materials (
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

CREATE INDEX IF NOT EXISTS idx_materials_category ON materials(category);
CREATE INDEX IF NOT EXISTS idx_materials_difficulty ON materials(difficulty);
CREATE INDEX IF NOT EXISTS idx_materials_status ON materials(status);
CREATE INDEX IF NOT EXISTS idx_materials_content_type ON materials(content_type);

-- 学生进度表
CREATE TABLE IF NOT EXISTS student_progress (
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

CREATE INDEX IF NOT EXISTS idx_progress_user_id ON student_progress(user_id);
CREATE INDEX IF NOT EXISTS idx_progress_material_id ON student_progress(material_id);
CREATE INDEX IF NOT EXISTS idx_progress_status ON student_progress(status);

-- 学习记录表
CREATE TABLE IF NOT EXISTS study_records (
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

CREATE INDEX IF NOT EXISTS idx_records_user_id ON study_records(user_id);
CREATE INDEX IF NOT EXISTS idx_records_material_id ON study_records(material_id);
CREATE INDEX IF NOT EXISTS idx_records_study_date ON study_records(study_date);
CREATE INDEX IF NOT EXISTS idx_records_type ON study_records(record_type);

-- 对话历史表
CREATE TABLE IF NOT EXISTS conversation_history (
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

CREATE INDEX IF NOT EXISTS idx_conversation_user_id ON conversation_history(user_id);
CREATE INDEX IF NOT EXISTS idx_conversation_session_id ON conversation_history(session_id);
CREATE INDEX IF NOT EXISTS idx_conversation_created_at ON conversation_history(created_at);

-- 评分记录表
CREATE TABLE IF NOT EXISTS score_records (
    id                  BIGSERIAL PRIMARY KEY,
    user_id             BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    study_record_id     BIGINT REFERENCES study_records(id) ON DELETE SET NULL,
    score_type          VARCHAR(30) NOT NULL, -- pronunciation, grammar, fluency, completeness
    overall_score       DECIMAL(4,2) NOT NULL, -- 总分 (0-100)
    details             JSONB, -- 详细评分结果
    -- 发音细节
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

CREATE INDEX IF NOT EXISTS idx_scores_user_id ON score_records(user_id);
CREATE INDEX IF NOT EXISTS idx_scores_study_record_id ON score_records(study_record_id);
CREATE INDEX IF NOT EXISTS idx_scores_type ON score_records(score_type);
CREATE INDEX IF NOT EXISTS idx_scores_created_at ON score_records(created_at);

-- 学习统计表
CREATE TABLE IF NOT EXISTS learning_stats (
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

CREATE INDEX IF NOT EXISTS idx_stats_user_id ON learning_stats(user_id);
CREATE INDEX IF NOT EXISTS idx_stats_date ON learning_stats(stat_date);

-- 系统配置表
CREATE TABLE IF NOT EXISTS system_configs (
    id          BIGSERIAL PRIMARY KEY,
    config_key  VARCHAR(100) UNIQUE NOT NULL,
    config_value TEXT NOT NULL,
    description TEXT,
    updated_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 创建更新时间触发器函数
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- 为需要自动更新updated_at的表创建触发器
DROP TRIGGER IF EXISTS update_users_updated_at ON users;
CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

DROP TRIGGER IF EXISTS update_materials_updated_at ON materials;
CREATE TRIGGER update_materials_updated_at
    BEFORE UPDATE ON materials
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

DROP TRIGGER IF EXISTS update_student_progress_updated_at ON student_progress;
CREATE TRIGGER update_student_progress_updated_at
    BEFORE UPDATE ON student_progress
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

DROP TRIGGER IF EXISTS update_learning_stats_updated_at ON learning_stats;
CREATE TRIGGER update_learning_stats_updated_at
    BEFORE UPDATE ON learning_stats
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- 初始化管理员账户（密码需要替换为实际bcrypt哈希值）
-- INSERT INTO users (username, email, password_hash, nickname, status) 
-- VALUES ('admin', 'admin@example.com', '$2a$10$...', '管理员', 1);

-- 初始化示例教材
INSERT INTO materials (title, description, category, difficulty, content_type, content, vocabulary, grammar_points, duration_min, order_num) 
VALUES 
(
    'Daily Greetings',
    'Learn basic English greetings for daily conversations',
    'daily_conversation',
    'beginner',
    'dialogue',
    '{
        "dialogues": [
            {"role": "A", "text": "Good morning! How are you today?"},
            {"role": "B", "text": "I''m fine, thank you. And you?"},
            {"role": "A", "text": "I''m doing great, thanks!"}
        ],
        "sections": 3
    }'::jsonb,
    '[
        {"word": "morning", "meaning": "早晨", "phonetic": "/ˈmɔːrnɪŋ/", "example": "Good morning!"},
        {"word": "fine", "meaning": "好的", "phonetic": "/faɪn/", "example": "I''m fine, thank you."},
        {"word": "great", "meaning": "极好的", "phonetic": "/ɡreɪt/", "example": "I''m doing great!"}
    ]'::jsonb,
    '[
        {"title": "Greetings", "description": "Common greetings used in daily life", "example": "Good morning/afternoon/evening"}
    ]'::jsonb,
    10,
    1
),
(
    'Ordering Food',
    'Practice ordering food at a restaurant',
    'daily_conversation',
    'beginner',
    'dialogue',
    '{
        "dialogues": [
            {"role": "Waiter", "text": "Welcome! What can I get for you today?"},
            {"role": "Customer", "text": "I''d like a burger and a coke, please."},
            {"role": "Waiter", "text": "Anything else?"},
            {"role": "Customer", "text": "No, that''s all. Thank you."}
        ],
        "sections": 4
    }'::jsonb,
    '[
        {"word": "burger", "meaning": "汉堡", "phonetic": "/ˈbɜːrɡər/", "example": "I''d like a burger."},
        {"word": "coke", "meaning": "可乐", "phonetic": "/koʊk/", "example": "A coke, please."},
        {"word": "welcome", "meaning": "欢迎", "phonetic": "/ˈwelkəm/", "example": "Welcome to our restaurant!"}
    ]'::jsonb,
    '[
        {"title": "Polite Requests", "description": "Using ''would like'' to make polite requests", "example": "I''d like a coffee, please."}
    ]'::jsonb,
    15,
    2
)
ON CONFLICT DO NOTHING;

-- 初始化系统配置
INSERT INTO system_configs (config_key, config_value, description)
VALUES 
    ('app.version', '1.0.0', '应用版本'),
    ('app.maintenance', 'false', '维护模式'),
    ('ai.default_model', 'qwen-turbo', '默认AI模型'),
    ('ai.max_tokens', '2048', '最大token数'),
    ('ai.temperature', '0.7', 'AI温度参数')
ON CONFLICT (config_key) DO NOTHING;
