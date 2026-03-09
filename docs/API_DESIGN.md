# 智学英语助手 - API 接口设计

## 1. API 规范

- **基础URL**: `/api/v1`
- **数据格式**: JSON
- **认证方式**: JWT Bearer Token
- **字符编码**: UTF-8

## 2. 响应格式

### 2.1 成功响应
```json
{
    "code": 200,
    "message": "success",
    "data": {}
}
```

### 2.2 错误响应
```json
{
    "code": 400,
    "message": "error description",
    "data": null
}
```

### 2.3 分页响应
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "list": [],
        "pagination": {
            "page": 1,
            "page_size": 20,
            "total": 100,
            "total_pages": 5
        }
    }
}
```

## 3. 接口列表

### 3.1 认证模块 (/auth)

#### POST /auth/register
用户注册

**请求参数:**
```json
{
    "username": "string",
    "email": "string",
    "password": "string",
    "nickname": "string",
    "age": 18
}
```

**响应:**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "user_id": 1,
        "username": "john_doe",
        "token": "eyJhbGciOiJIUzI1NiIs...",
        "refresh_token": "eyJhbGciOiJIUzI1NiIs..."
    }
}
```

#### POST /auth/login
用户登录

**请求参数:**
```json
{
    "email": "string",
    "password": "string"
}
```

#### POST /auth/refresh
刷新 Token

**请求参数:**
```json
{
    "refresh_token": "string"
}
```

#### POST /auth/logout
用户登出

### 3.2 用户模块 (/users)

#### GET /users/profile
获取用户信息

**响应:**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "id": 1,
        "username": "john_doe",
        "email": "john@example.com",
        "nickname": "John",
        "avatar_url": "https://...",
        "age": 18,
        "english_level": "beginner",
        "learning_goal": "Improve daily conversation",
        "daily_goal_min": 15,
        "streak_days": 7,
        "total_study_min": 120
    }
}
```

#### PUT /users/profile
更新用户信息

**请求参数:**
```json
{
    "nickname": "string",
    "age": 18,
    "english_level": "beginner",
    "learning_goal": "string",
    "daily_goal_min": 15
}
```

#### POST /users/avatar
上传头像

**请求:**
- Content-Type: multipart/form-data
- file: 图片文件

### 3.3 教材模块 (/materials)

#### GET /materials
获取教材列表

**查询参数:**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| category | string | 否 | 分类筛选 |
| difficulty | string | 否 | 难度筛选 |
| content_type | string | 否 | 内容类型 |
| page | int | 否 | 页码，默认1 |
| page_size | int | 否 | 每页数量，默认20 |

**响应:**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "list": [
            {
                "id": 1,
                "title": "Daily Greetings",
                "description": "Learn basic greetings",
                "category": "daily_conversation",
                "difficulty": "beginner",
                "content_type": "dialogue",
                "cover_image": "https://...",
                "duration_min": 10,
                "progress": {
                    "status": "in_progress",
                    "completion_percent": 50.0
                }
            }
        ],
        "pagination": {
            "page": 1,
            "page_size": 20,
            "total": 100
        }
    }
}
```

#### GET /materials/:id
获取教材详情

**响应:**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "id": 1,
        "title": "Daily Greetings",
        "description": "Learn basic greetings",
        "category": "daily_conversation",
        "difficulty": "beginner",
        "content_type": "dialogue",
        "cover_image": "https://...",
        "audio_url": "https://...",
        "content": {
            "dialogues": [
                {"role": "A", "text": "Good morning!"},
                {"role": "B", "text": "Good morning! How are you?"}
            ]
        },
        "vocabulary": [
            {"word": "morning", "meaning": "早晨", "phonetic": "/ˈmɔːrnɪŋ/"}
        ],
        "grammar_points": [
            {"title": "Greetings", "description": "..."}
        ],
        "progress": {
            "status": "in_progress",
            "current_section": 2,
            "total_sections": 4
        }
    }
}
```

#### POST /materials/:id/start
开始学习教材

#### POST /materials/:id/complete
完成教材学习

### 3.4 学习进度模块 (/progress)

#### GET /progress
获取学习进度概览

**响应:**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "total_materials": 50,
        "completed_count": 10,
        "in_progress_count": 5,
        "total_study_min": 1200,
        "streak_days": 7,
        "today_study_min": 30,
        "weekly_progress": [
            {"date": "2024-01-01", "study_min": 20},
            {"date": "2024-01-02", "study_min": 30}
        ]
    }
}
```

#### GET /progress/materials
获取教材学习进度列表

#### GET /progress/stats
获取学习统计数据

**查询参数:**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| start_date | string | 否 | 开始日期 (YYYY-MM-DD) |
| end_date | string | 否 | 结束日期 (YYYY-MM-DD) |

### 3.5 AI 对话模块 (/chat)

#### POST /chat/session
创建对话会话

**请求参数:**
```json
{
    "material_id": 1,
    "scenario": "daily_conversation"
}
```

**响应:**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "session_id": "sess_abc123",
        "welcome_message": "Hello! Let's practice English together."
    }
}
```

#### POST /chat/message
发送文本消息

**请求参数:**
```json
{
    "session_id": "sess_abc123",
    "message": "Hello, how are you?"
}
```

**响应:**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "message_id": "msg_123",
        "role": "assistant",
        "content": "I'm doing great! Thanks for asking.",
        "suggestions": ["Tell me more", "Let's practice"],
        "grammar_tips": null
    }
}
```

#### POST /chat/message/audio
发送语音消息

**请求:**
- Content-Type: multipart/form-data
- session_id: string
- audio: 音频文件 (mp3/wav)

**响应:**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "message_id": "msg_124",
        "transcription": "Hello, how are you?",
        "role": "assistant",
        "content": "I'm doing great!",
        "audio_url": "https://.../response.mp3",
        "pronunciation_score": {
            "overall": 85.5,
            "accuracy": 90.0,
            "fluency": 80.0
        }
    }
}
```

#### GET /chat/history/:session_id
获取对话历史

**查询参数:**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| limit | int | 否 | 返回数量，默认50 |
| before_id | string | 否 | 分页游标 |

#### DELETE /chat/session/:session_id
结束对话会话

### 3.6 评分模块 (/scores)

#### POST /scores/pronunciation
发音评分

**请求参数:**
```json
{
    "reference_text": "Hello, how are you?",
    "audio_url": "https://.../recording.wav"
}
```

**响应:**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "overall_score": 85.5,
        "accuracy_score": 90.0,
        "fluency_score": 80.0,
        "completeness_score": 86.5,
        "word_scores": [
            {"word": "Hello", "score": 95.0, "phonemes": [...]},
            {"word": "how", "score": 80.0, "phonemes": [...]}
        ],
        "suggestions": ["Pay attention to 'how' pronunciation"]
    }
}
```

#### POST /scores/grammar
语法检查

**请求参数:**
```json
{
    "text": "I am go to school yesterday."
}
```

**响应:**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "score": 60.0,
        "errors": [
            {
                "type": "verb_tense",
                "message": "Should use 'went' instead of 'am go'",
                "position": [5, 11],
                "suggestion": "I went to school yesterday."
            }
        ],
        "corrected_text": "I went to school yesterday."
    }
}
```

#### GET /scores/history
获取评分历史

**查询参数:**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| score_type | string | 否 | pronunciation/grammar/fluency |
| page | int | 否 | 页码 |
| page_size | int | 否 | 每页数量 |

### 3.7 语音模块 (/voice)

#### POST /voice/tts
文本转语音

**请求参数:**
```json
{
    "text": "Hello, how are you?",
    "voice": "xiaoyun", -- 音色
    "speed": 1.0, -- 语速
    "pitch": 1.0 -- 音调
}
```

**响应:**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "audio_url": "https://.../tts.mp3",
        "duration_sec": 2.5
    }
}
```

#### POST /voice/asr
语音识别

**请求:**
- Content-Type: multipart/form-data
- audio: 音频文件
- format: string (pcm/wav/mp3)

**响应:**
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "text": "Hello, how are you?",
        "confidence": 0.95,
        "duration_sec": 3.2
    }
}
```

## 4. 错误码定义

| 错误码 | 说明 |
|--------|------|
| 200 | 成功 |
| 400 | 请求参数错误 |
| 401 | 未授权 |
| 403 | 禁止访问 |
| 404 | 资源不存在 |
| 409 | 资源冲突 |
| 422 | 验证失败 |
| 429 | 请求过于频繁 |
| 500 | 服务器内部错误 |
| 503 | 服务不可用 |

## 5. 限流策略

| 接口类型 | 限流规则 |
|----------|----------|
| 认证接口 | 10次/分钟/IP |
| 普通接口 | 100次/分钟/用户 |
| AI对话 | 30次/分钟/用户 |
| 语音接口 | 20次/分钟/用户 |

## 6. WebSocket 接口 (实时对话)

### 6.1 连接
```
wss://api.example.com/ws/chat?token={jwt_token}&session_id={session_id}
```

### 6.2 消息格式

**客户端发送:**
```json
{
    "type": "text",
    "content": "Hello!"
}
```

或

```json
{
    "type": "audio",
    "data": "base64_encoded_audio"
}
```

**服务端响应:**
```json
{
    "type": "text",
    "content": "Hi there!",
    "message_id": "msg_123"
}
```

或

```json
{
    "type": "audio",
    "url": "https://.../response.mp3",
    "transcription": "Hi there!",
    "message_id": "msg_124"
}
```
