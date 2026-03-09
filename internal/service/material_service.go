package service

import (
	"context"
	"errors"

	"github.com/fsj00/smart-english-tutor/internal/model"
	"github.com/fsj00/smart-english-tutor/internal/repository"
)

// MaterialService 教材服务
type MaterialService struct {
	materialRepo *repository.MaterialRepository
	progressRepo *repository.ProgressRepository
}

// NewMaterialService 创建教材服务实例
func NewMaterialService(materialRepo *repository.MaterialRepository, progressRepo *repository.ProgressRepository) *MaterialService {
	return &MaterialService{
		materialRepo: materialRepo,
		progressRepo: progressRepo,
	}
}

// ListMaterials 获取教材列表
func (s *MaterialService) ListMaterials(ctx context.Context, req *model.MaterialListRequest, userID uint64) (*model.MaterialListData, error) {
	filter := model.MaterialFilter{
		Category:    req.Category,
		Difficulty:  req.Difficulty,
		ContentType: req.ContentType,
		Page:        req.Page,
		PageSize:    req.PageSize,
	}

	materials, total, err := s.materialRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	// 获取用户的学习进度
	progressMap := make(map[uint64]*model.MaterialProgress)
	if userID > 0 {
		progressList, _, err := s.progressRepo.ListByUser(ctx, int64(userID), 1, 1000)
		if err == nil {
			for _, p := range progressList {
				progressMap[p.MaterialID] = &model.MaterialProgress{
					Status:            p.Status,
					CompletionPercent: p.CompletionPercent,
					CurrentSection:    p.CurrentSection,
					TotalSections:     p.TotalSections,
				}
			}
		}
	}

	// 转换为响应格式
	list := make([]*model.MaterialListResponse, len(materials))
	for i, m := range materials {
		resp := m.ToListResponse()
		if progress, ok := progressMap[m.ID]; ok {
			resp.Progress = progress
		}
		list[i] = resp
	}

	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		totalPages++
	}

	return &model.MaterialListData{
		List: list,
		Pagination: &model.Pagination{
			Page:       req.Page,
			PageSize:   req.PageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

// GetMaterialDetail 获取教材详情
func (s *MaterialService) GetMaterialDetail(ctx context.Context, materialID uint64, userID uint64) (*model.MaterialDetailResponse, error) {
	material, err := s.materialRepo.GetByID(ctx, int64(materialID))
	if err != nil {
		return nil, err
	}
	if material == nil {
		return nil, errors.New("material not found")
	}

	resp := material.ToDetailResponse()

	// 获取用户学习进度
	if userID > 0 {
		progress, err := s.progressRepo.GetByUserAndMaterial(ctx, int64(userID), int64(materialID))
		if err == nil && progress != nil {
			resp.Progress = &model.MaterialProgress{
				Status:            progress.Status,
				CompletionPercent: progress.CompletionPercent,
				CurrentSection:    progress.CurrentSection,
				TotalSections:     progress.TotalSections,
			}
		}
	}

	return resp, nil
}

// GetCategories 获取所有分类
func (s *MaterialService) GetCategories(ctx context.Context) ([]string, error) {
	return s.materialRepo.GetCategories(ctx)
}

// GetDifficulties 获取所有难度级别
func (s *MaterialService) GetDifficulties(ctx context.Context) ([]string, error) {
	return s.materialRepo.GetDifficulties(ctx)
}

// CreateMaterial 创建教材（管理员功能）
func (s *MaterialService) CreateMaterial(ctx context.Context, material *model.Material) error {
	return s.materialRepo.Create(ctx, material)
}

// UpdateMaterial 更新教材（管理员功能）
func (s *MaterialService) UpdateMaterial(ctx context.Context, material *model.Material) error {
	return s.materialRepo.Update(ctx, material)
}

// DeleteMaterial 删除教材（管理员功能）
func (s *MaterialService) DeleteMaterial(ctx context.Context, materialID uint64) error {
	return s.materialRepo.Delete(ctx, int64(materialID))
}

// MaterialFilter 教材筛选条件
type MaterialFilter struct {
	Category    string
	Difficulty  string
	ContentType string
	Page        int
	PageSize    int
}
