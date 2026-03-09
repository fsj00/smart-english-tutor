package service

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/fsj00/smart-english-tutor/internal/model"
	"github.com/fsj00/smart-english-tutor/internal/repository"
)

// ScoreService 评分服务
type ScoreService struct {
	scoreRepo      *repository.ScoreRepository
	studyRecordRepo *repository.StudyRecordRepository
}

// NewScoreService 创建评分服务实例
func NewScoreService(scoreRepo *repository.ScoreRepository, studyRecordRepo *repository.StudyRecordRepository) *ScoreService {
	return &ScoreService{
		scoreRepo:      scoreRepo,
		studyRecordRepo: studyRecordRepo,
	}
}

// ScorePronunciation 发音评分
func (s *ScoreService) ScorePronunciation(ctx context.Context, userID uint64, req *model.PronunciationScoreRequest) (*model.PronunciationScoreResponse, error) {
	// 调用发音评分引擎（模拟）
	score := s.calculatePronunciationScore(req.ReferenceText, req.AudioURL)

	// 保存评分记录
	record := &model.ScoreRecord{
		UserID:            userID,
		ScoreType:         model.ScoreTypePronunciation,
		OverallScore:      score.OverallScore,
		AccuracyScore:     score.AccuracyScore,
		FluencyScore:      score.FluencyScore,
		CompletenessScore: score.CompletenessScore,
		WordScores:        s.wordScoresToJSONB(score.WordScores),
		ReferenceText:     req.ReferenceText,
		UserAudioURL:      req.AudioURL,
		CreatedAt:         time.Now(),
	}

	if err := s.scoreRepo.Create(ctx, record); err != nil {
		return nil, err
	}

	return score, nil
}

// CheckGrammar 语法检查
func (s *ScoreService) CheckGrammar(ctx context.Context, userID uint64, req *model.GrammarCheckRequest) (*model.GrammarCheckResponse, error) {
	// 调用语法检查引擎（模拟）
	result := s.checkGrammar(req.Text)

	// 保存评分记录
	record := &model.ScoreRecord{
		UserID:       userID,
		ScoreType:    model.ScoreTypeGrammar,
		OverallScore: result.Score,
		ErrorCount:   len(result.Errors),
		ErrorDetails: s.grammarErrorsToJSONB(result.Errors),
		ReferenceText: req.Text,
		CreatedAt:    time.Now(),
	}

	if err := s.scoreRepo.Create(ctx, record); err != nil {
		return nil, err
	}

	return result, nil
}

// GetScoreHistory 获取评分历史
func (s *ScoreService) GetScoreHistory(ctx context.Context, userID uint64, req *model.ScoreHistoryRequest) (*model.ScoreHistoryData, error) {
	records, total, err := s.scoreRepo.ListByUser(ctx, int64(userID), req.ScoreType, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	list := make([]*model.ScoreHistoryItem, len(records))
	for i, r := range records {
		list[i] = r.ToHistoryItem()
	}

	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		totalPages++
	}

	return &model.ScoreHistoryData{
		List: list,
		Pagination: &model.Pagination{
			Page:       req.Page,
			PageSize:   req.PageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

// GetScoreStats 获取评分统计
func (s *ScoreService) GetScoreStats(ctx context.Context, userID uint64, scoreType string) (*model.ScoreStats, error) {
	return s.scoreRepo.GetStats(ctx, int64(userID), scoreType)
}

// GetScoreTrend 获取评分趋势
func (s *ScoreService) GetScoreTrend(ctx context.Context, userID uint64, scoreType string, days int) (*model.ScoreTrendData, error) {
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -days)

	trends, err := s.scoreRepo.GetTrend(ctx, int64(userID), scoreType, startDate, endDate)
	if err != nil {
		return nil, err
	}

	return &model.ScoreTrendData{
		Trends: trends,
	}, nil
}

// ScoreFluency 流利度评分
func (s *ScoreService) ScoreFluency(ctx context.Context, userID uint64, req *model.FluencyScoreRequest) (*model.FluencyScoreResponse, error) {
	// 调用流利度评分引擎（模拟）
	score := s.calculateFluencyScore(req.Text, req.AudioURL)

	// 保存评分记录
	record := &model.ScoreRecord{
		UserID:       userID,
		ScoreType:    model.ScoreTypeFluency,
		OverallScore: score.OverallScore,
		Details:      s.fluencyDetailsToJSONB(score),
		ReferenceText: req.Text,
		UserAudioURL: req.AudioURL,
		CreatedAt:    time.Now(),
	}

	if err := s.scoreRepo.Create(ctx, record); err != nil {
		return nil, err
	}

	return score, nil
}

// calculatePronunciationScore 计算发音评分（模拟）
func (s *ScoreService) calculatePronunciationScore(referenceText, audioURL string) *model.PronunciationScoreResponse {
	// 模拟评分逻辑
	words := strings.Fields(referenceText)
	wordScores := make([]model.WordScore, len(words))

	overallScore := 0.0
	for i, word := range words {
		score := 70.0 + float64(i%20) // 模拟分数 70-90
		wordScores[i] = model.WordScore{
			Word:  word,
			Score: score,
		}
		overallScore += score
	}

	if len(words) > 0 {
		overallScore /= float64(len(words))
	}

	return &model.PronunciationScoreResponse{
		OverallScore:      math.Min(overallScore+5, 100),
		AccuracyScore:     math.Min(overallScore+3, 100),
		FluencyScore:      math.Min(overallScore+2, 100),
		CompletenessScore: math.Min(overallScore+4, 100),
		WordScores:        wordScores,
		Suggestions: []string{
			"Pay attention to word stress",
			"Practice the 'th' sound more",
		},
	}
}

// checkGrammar 语法检查（模拟）
func (s *ScoreService) checkGrammar(text string) *model.GrammarCheckResponse {
	// 模拟语法检查
	errors := []model.GrammarError{}
	correctedText := text

	// 简单的规则检查
	if strings.Contains(text, "I is") {
		errors = append(errors, model.GrammarError{
			Type:       "subject-verb agreement",
			Message:    "'I' should be paired with 'am', not 'is'",
			Position:   [2]int{strings.Index(text, "I is"), strings.Index(text, "I is") + 4},
			Suggestion: "I am",
		})
		correctedText = strings.ReplaceAll(correctedText, "I is", "I am")
	}

	if strings.Contains(text, "he don't") {
		errors = append(errors, model.GrammarError{
			Type:       "subject-verb agreement",
			Message:    "Third person singular requires 'doesn't'",
			Position:   [2]int{strings.Index(text, "he don't"), strings.Index(text, "he don't") + 8},
			Suggestion: "he doesn't",
		})
		correctedText = strings.ReplaceAll(correctedText, "he don't", "he doesn't")
	}

	// 计算分数
	score := 100.0
	if len(errors) > 0 {
		score = math.Max(60, 100-float64(len(errors))*10)
	}

	return &model.GrammarCheckResponse{
		Score:         score,
		Errors:        errors,
		CorrectedText: correctedText,
	}
}

// calculateFluencyScore 计算流利度评分（模拟）
func (s *ScoreService) calculateFluencyScore(text, audioURL string) *model.FluencyScoreResponse {
	// 模拟流利度评分
	wordCount := len(strings.Fields(text))

	return &model.FluencyScoreResponse{
		OverallScore: 82.5,
		SpeedScore:   85.0,
		PauseScore:   80.0,
		RhythmScore:  82.0,
		Suggestions: []string{
			"Try to speak at a consistent pace",
			"Reduce pauses between sentences",
			"Work on sentence rhythm and intonation",
		},
	}
}

// wordScoresToJSONB 将单词评分转换为JSONB
func (s *ScoreService) wordScoresToJSONB(scores []model.WordScore) model.JSONB {
	data, _ := json.Marshal(scores)
	var result model.JSONB
	json.Unmarshal(data, &result)
	return result
}

// grammarErrorsToJSONB 将语法错误转换为JSONB
func (s *ScoreService) grammarErrorsToJSONB(errors []model.GrammarError) model.JSONB {
	data, _ := json.Marshal(errors)
	var result model.JSONB
	json.Unmarshal(data, &result)
	return result
}

// fluencyDetailsToJSONB 将流利度详情转换为JSONB
func (s *ScoreService) fluencyDetailsToJSONB(score *model.FluencyScoreResponse) model.JSONB {
	data, _ := json.Marshal(map[string]interface{}{
		"speed_score":  score.SpeedScore,
		"pause_score":  score.PauseScore,
		"rhythm_score": score.RhythmScore,
	})
	var result model.JSONB
	json.Unmarshal(data, &result)
	return result
}

// ScoreRepository 评分数据访问层（需要在repository中添加）
// 这里定义一些需要在repository中实现的方法

// Ensure repository has these methods:
// - Create(ctx context.Context, record *model.ScoreRecord) error
// - ListByUser(ctx context.Context, userID int64, scoreType string, page, pageSize int) ([]model.ScoreRecord, int64, error)
// - GetStats(ctx context.Context, userID int64, scoreType string) (*model.ScoreStats, error)
// - GetTrend(ctx context.Context, userID int64, scoreType string, startDate, endDate time.Time) ([]model.ScoreTrend, error)
