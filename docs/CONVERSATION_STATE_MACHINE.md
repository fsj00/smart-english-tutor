# 智学英语助手 - 对话状态机设计

## 1. 状态机概述

对话状态机用于管理学生与 AI 助手的交互流程，确保对话有序进行，并根据学习进度动态调整。

```
┌─────────────────────────────────────────────────────────────────────┐
│                        对话状态机架构                                │
├─────────────────────────────────────────────────────────────────────┤
│                                                                     │
│   ┌──────────┐     ┌──────────┐     ┌──────────┐     ┌──────────┐  │
│   │  IDLE    │────▶│ GREETING │────▶│  ACTIVE  │────▶│ PRACTICE │  │
│   └──────────┘     └──────────┘     └────┬─────┘     └────┬─────┘  │
│        ▲                                  │                │        │
│        │                                  ▼                ▼        │
│        │                            ┌──────────┐     ┌──────────┐  │
│        └────────────────────────────│  REVIEW  │◀────│ FEEDBACK │  │
│                                     └────┬─────┘     └──────────┘  │
│                                          │                          │
│                                          ▼                          │
│                                     ┌──────────┐                   │
│                                     │ COMPLETED│───────────────────┘
│                                     └──────────┘
│                                                                     │
└─────────────────────────────────────────────────────────────────────┘
```

## 2. 状态定义

### 2.1 状态列表

| 状态 | 编码 | 说明 |
|------|------|------|
| IDLE | 0 | 空闲状态，等待开始 |
| GREETING | 1 | 问候/开场状态 |
| ACTIVE | 2 | 活跃对话状态 |
| PRACTICE | 3 | 专项练习状态 |
| FEEDBACK | 4 | 反馈/评估状态 |
| REVIEW | 5 | 复习/总结状态 |
| COMPLETED | 6 | 完成状态 |
| PAUSED | 7 | 暂停状态 |
| ERROR | 8 | 错误状态 |

### 2.2 状态数据结构

```go
type ConversationState struct {
    SessionID       string                 `json:"session_id"`
    UserID          int64                  `json:"user_id"`
    CurrentState    State                  `json:"current_state"`
    PreviousState   State                  `json:"previous_state"`
    MaterialID      *int64                 `json:"material_id,omitempty"`
    Scenario        string                 `json:"scenario"`
    Context         map[string]interface{} `json:"context"`
    TurnCount       int                    `json:"turn_count"`
    ErrorCount      int                    `json:"error_count"`
    StartTime       time.Time              `json:"start_time"`
    LastActiveTime  time.Time              `json:"last_active_time"`
    StateData       map[string]interface{} `json:"state_data"`
}
```

## 3. 状态流转

### 3.1 状态转换图

```
                    ┌─────────────────────────────────────────┐
                    │                                         │
                    ▼                                         │
┌──────┐      ┌─────────┐      ┌─────────┐      ┌──────────┐ │
│ IDLE │─────▶│GREETING │─────▶│ ACTIVE  │─────▶│ PRACTICE │─┘
└──┬───┘      └─────────┘      └────┬────┘      └────┬─────┘
   │                                │                │
   │              ┌─────────────────┘                │
   │              │                                  │
   │              ▼                                  ▼
   │         ┌─────────┐      ┌─────────┐      ┌──────────┐
   └─────────│  ERROR  │◀─────│ FEEDBACK│◀─────│  REVIEW  │
             └─────────┘      └────┬────┘      └────┬─────┘
                                   │                │
                                   ▼                ▼
                              ┌─────────┐      ┌──────────┐
                              │COMPLETED│◀─────│  PAUSED  │
                              └─────────┘      └──────────┘
```

### 3.2 转换规则

| 当前状态 | 触发事件 | 下一状态 | 条件/说明 |
|----------|----------|----------|-----------|
| IDLE | session_start | GREETING | 用户开始新会话 |
| GREETING | user_response | ACTIVE | 用户回应问候 |
| GREETING | timeout | IDLE | 超时无响应 |
| ACTIVE | practice_request | PRACTICE | 用户请求专项练习 |
| ACTIVE | material_select | PRACTICE | 选择学习材料 |
| ACTIVE | turn_limit | REVIEW | 达到对话轮数上限 |
| ACTIVE | user_exit | COMPLETED | 用户主动结束 |
| PRACTICE | exercise_complete | FEEDBACK | 练习完成 |
| PRACTICE | help_request | ACTIVE | 请求帮助 |
| FEEDBACK | continue_practice | PRACTICE | 继续练习 |
| FEEDBACK | review_request | REVIEW | 请求复习 |
| REVIEW | session_complete | COMPLETED | 会话完成 |
| REVIEW | more_practice | PRACTICE | 更多练习 |
| ANY | error_occurred | ERROR | 发生错误 |
| ERROR | error_resolved | PREVIOUS | 错误恢复 |
| ANY | pause_request | PAUSED | 用户暂停 |
| PAUSED | resume_request | PREVIOUS | 恢复会话 |

## 4. 状态详情

### 4.1 IDLE (空闲状态)

**进入条件:**
- 会话初始化
- 会话超时重置

**行为:**
- 等待用户开始会话
- 显示欢迎信息
- 提供学习选项

**退出条件:**
- 用户发送第一条消息
- 系统触发自动开始

```go
func (s *IdleState) Enter(ctx *StateContext) {
    ctx.SendMessage("Welcome! Ready to practice English?")
    ctx.ShowOptions([]string{
        "Start Conversation",
        "Choose Material",
        "Daily Practice",
    })
}

func (s *IdleState) Handle(ctx *StateContext, input UserInput) State {
    switch input.Intent {
    case IntentStartConversation:
        return GREETING
    case IntentSelectMaterial:
        return PRACTICE
    default:
        return GREETING
    }
}
```

### 4.2 GREETING (问候状态)

**进入条件:**
- 从 IDLE 状态进入
- 会话恢复

**行为:**
- 根据时间发送问候
- 询问学习意向
- 推荐学习内容

**退出条件:**
- 用户表明学习意向
- 超时

```go
func (s *GreetingState) Enter(ctx *StateContext) {
    greeting := generateGreeting(ctx.User)
    ctx.SendMessage(greeting)
    
    if ctx.User.LastStudyTime.IsZero() {
        ctx.SendMessage("What would you like to practice today?")
    } else {
        ctx.SendMessage("Continue where you left off?")
    }
}
```

### 4.3 ACTIVE (活跃对话状态)

**进入条件:**
- 完成问候
- 从练习返回

**行为:**
- 自由对话
- 实时纠错
- 话题引导

**子状态:**
- FreeTalk: 自由交谈
- GuidedTalk: 引导对话
- QnA: 问答模式

```go
func (s *ActiveState) Handle(ctx *StateContext, input UserInput) State {
    // 更新对话历史
    ctx.AddToHistory(input)
    
    // 检查意图
    switch input.Intent {
    case IntentPractice:
        return PRACTICE
    case IntentEndSession:
        return REVIEW
    case IntentNeedHelp:
        ctx.ProvideHelp()
        return ACTIVE
    }
    
    // 生成回复
    response := ctx.AI.GenerateResponse(ctx.History, input)
    ctx.SendMessage(response)
    
    // 检查是否需要转换状态
    if ctx.TurnCount >= MaxTurns {
        return REVIEW
    }
    
    return ACTIVE
}
```

### 4.4 PRACTICE (练习状态)

**进入条件:**
- 用户选择材料
- 请求专项练习

**行为:**
- 材料学习
- 发音练习
- 语法练习
- 词汇练习

**子状态:**
```go
type PracticeSubState int

const (
    PracticeMaterial PracticeSubState = iota
    PracticePronunciation
    PracticeGrammar
    PracticeVocabulary
    PracticeDialogue
)
```

```go
func (s *PracticeState) Enter(ctx *StateContext) {
    if ctx.MaterialID != nil {
        material := ctx.LoadMaterial(*ctx.MaterialID)
        ctx.SendMessage(fmt.Sprintf("Let's practice: %s", material.Title))
        ctx.StartMaterialPractice(material)
    } else {
        ctx.ShowPracticeOptions()
    }
}

func (s *PracticeState) Handle(ctx *StateContext, input UserInput) State {
    switch s.SubState {
    case PracticeMaterial:
        return s.handleMaterialPractice(ctx, input)
    case PracticePronunciation:
        return s.handlePronunciationPractice(ctx, input)
    case PracticeDialogue:
        return s.handleDialoguePractice(ctx, input)
    }
    return FEEDBACK
}
```

### 4.5 FEEDBACK (反馈状态)

**进入条件:**
- 练习完成
- 用户请求反馈

**行为:**
- 评分展示
- 错误分析
- 改进建议

```go
func (s *FeedbackState) Enter(ctx *StateContext) {
    feedback := ctx.GenerateFeedback()
    
    ctx.SendMessage("Here's your feedback:")
    ctx.SendMessage(fmt.Sprintf("Overall Score: %.1f/100", feedback.Score))
    
    if len(feedback.Errors) > 0 {
        ctx.SendMessage("Areas to improve:")
        for _, err := range feedback.Errors {
            ctx.SendMessage(fmt.Sprintf("• %s", err.Description))
        }
    }
    
    ctx.ShowOptions([]string{
        "Continue Practicing",
        "Review Mistakes",
        "Try Something Else",
        "End Session",
    })
}
```

### 4.6 REVIEW (复习状态)

**进入条件:**
- 对话轮数达到上限
- 用户请求复习
- 会话即将结束

**行为:**
- 知识点回顾
- 错误总结
- 学习建议

```go
func (s *ReviewState) Enter(ctx *StateContext) {
    summary := ctx.GenerateSessionSummary()
    
    ctx.SendMessage("Session Summary:")
    ctx.SendMessage(fmt.Sprintf("📚 Duration: %d minutes", summary.Duration))
    ctx.SendMessage(fmt.Sprintf("💬 Conversations: %d turns", summary.TurnCount))
    ctx.SendMessage(fmt.Sprintf("🎯 New Words: %d", summary.NewWords))
    ctx.SendMessage(fmt.Sprintf("⭐ Average Score: %.1f", summary.AvgScore))
    
    if len(summary.KeyLearnings) > 0 {
        ctx.SendMessage("Key Learnings:")
        for _, learning := range summary.KeyLearnings {
            ctx.SendMessage(fmt.Sprintf("• %s", learning))
        }
    }
}
```

### 4.7 COMPLETED (完成状态)

**进入条件:**
- 会话正常结束
- 学习目标达成

**行为:**
- 保存学习记录
- 更新进度
- 发送鼓励信息

```go
func (s *CompletedState) Enter(ctx *StateContext) {
    // 保存会话数据
    ctx.SaveSession()
    
    // 更新学习统计
    ctx.UpdateLearningStats()
    
    // 发送结束语
    ctx.SendMessage("Great job today! 🎉")
    ctx.SendMessage(fmt.Sprintf("You've studied for %d minutes!", ctx.GetStudyDuration()))
    
    if ctx.User.StreakDays > 0 {
        ctx.SendMessage(fmt.Sprintf("🔥 %d day streak! Keep it up!", ctx.User.StreakDays))
    }
    
    // 清理会话
    ctx.Cleanup()
}
```

### 4.8 PAUSED (暂停状态)

**进入条件:**
- 用户主动暂停
- 系统检测到不活跃

**行为:**
- 保存当前状态
- 等待恢复

```go
func (s *PausedState) Enter(ctx *StateContext) {
    ctx.SaveCheckpoint()
    ctx.SendMessage("Session paused. Say 'resume' when you're ready to continue.")
    ctx.SetTimeout(30 * time.Minute, func() {
        ctx.TransitionTo(COMPLETED)
    })
}
```

### 4.9 ERROR (错误状态)

**进入条件:**
- AI 服务异常
- 语音识别失败
- 系统错误

**行为:**
- 错误恢复
- 用户通知
- 降级处理

```go
func (s *ErrorState) Enter(ctx *StateContext) {
    ctx.SendMessage("Sorry, I encountered an issue. Let me try again.")
    
    if ctx.ErrorCount > 3 {
        ctx.SendMessage("I'm having trouble. Please try again later.")
        ctx.TransitionTo(COMPLETED)
    } else {
        ctx.TransitionTo(ctx.PreviousState)
    }
}
```

## 5. 状态持久化

### 5.1 Redis 存储结构

```
conversation:{session_id} -> Hash
  - user_id
  - current_state
  - material_id
  - turn_count
  - context (JSON)
  - updated_at

conversation_history:{session_id} -> List
  - message JSON
```

### 5.2 状态恢复

```go
func (sm *StateMachine) RecoverSession(sessionID string) (*ConversationState, error) {
    data, err := sm.redis.HGetAll(ctx, fmt.Sprintf("conversation:%s", sessionID))
    if err != nil {
        return nil, err
    }
    
    state := &ConversationState{
        SessionID: sessionID,
        UserID: parseInt64(data["user_id"]),
        CurrentState: State(parseInt(data["current_state"])),
        // ...
    }
    
    return state, nil
}
```

## 6. 事件驱动架构

### 6.1 事件类型

```go
type ConversationEvent struct {
    Type      EventType
    SessionID string
    Timestamp time.Time
    Data      map[string]interface{}
}

type EventType string

const (
    EventUserInput      EventType = "user_input"
    EventAIResponse     EventType = "ai_response"
    EventStateChange    EventType = "state_change"
    EventError          EventType = "error"
    EventPracticeStart  EventType = "practice_start"
    EventPracticeEnd    EventType = "practice_end"
    EventScoreUpdate    EventType = "score_update"
)
```

### 6.2 事件处理

```go
func (sm *StateMachine) ProcessEvent(event ConversationEvent) error {
    state, err := sm.GetState(event.SessionID)
    if err != nil {
        return err
    }
    
    handler := sm.GetStateHandler(state.CurrentState)
    newState := handler.HandleEvent(state, event)
    
    if newState != state.CurrentState {
        sm.Transition(state, newState)
    }
    
    return nil
}
```

## 7. 状态机配置

```yaml
state_machine:
  max_turns: 50
  session_timeout: 30m
  idle_timeout: 5m
  
  transitions:
    - from: IDLE
      to: GREETING
      trigger: session_start
    
    - from: GREETING
      to: ACTIVE
      trigger: user_response
      timeout: 2m
      fallback: IDLE
    
    - from: ACTIVE
      to: PRACTICE
      trigger: practice_request
    
    - from: ACTIVE
      to: REVIEW
      condition: turn_count >= 50
    
    - from: ANY
      to: ERROR
      trigger: error_occurred
    
    - from: ERROR
      to: PREVIOUS
      trigger: error_resolved
      max_retries: 3
      fallback: COMPLETED
```
