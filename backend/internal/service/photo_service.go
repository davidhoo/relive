package service

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/davidhoo/relive/internal/model"
	"github.com/davidhoo/relive/internal/repository"
	"github.com/davidhoo/relive/internal/util"
	"github.com/davidhoo/relive/pkg/config"
	"github.com/davidhoo/relive/pkg/database"
	"github.com/davidhoo/relive/pkg/logger"
	"gorm.io/gorm"
)

// PhotoService 照片服务接口
type PhotoService interface {
	ScanDirectory(dir string) ([]*model.Photo, error)
	CleanupNonExistentPhotos() (*model.CleanupPhotosResponse, error) // 清理数据库中所有不存在的照片

	// 异步扫描
	StartScan(path string) (*model.ScanTask, error)
	StartRebuild(path string) (*model.ScanTask, error)
	StopScanTask(id string) (*model.ScanTask, error)
	GetScanTask() *model.ScanTask
	HandleShutdown() error
	RunAutoScanCheck() error

	// 查询
	GetThumbnailPhoto(ctx context.Context, id uint) (*model.Photo, time.Duration, error)
	GetPhotoByID(id uint) (*model.Photo, error)
	GetPhotos(req *model.GetPhotosRequest) ([]*model.Photo, int64, error)
	GetPhotosSummary(req *model.GetPhotosRequest) ([]*model.PhotoSummary, int64, error)
	// GetPhotosSummaryCursor 游标分页获取照片摘要（连续浏览）。
	// 固定排序 taken_at DESC, id DESC，无 COUNT。cursor 由 handler 解析自 opaque 字符串，
	// 返回值 nextCursor 由 handler 编码为 opaque 字符串回传前端。
	GetPhotosSummaryCursor(req *model.GetPhotosRequest, cursor *repository.PhotoCursor, limit int) ([]*model.PhotoSummary, bool, *repository.PhotoCursor, error)
	GetAdjacentPhotos(id uint, req *model.GetPhotosRequest) (*model.AdjacentPhotosResponse, error)

	// 统计
	CountAll() (int64, error)
	CountAnalyzed() (int64, error)
	CountUnanalyzed() (int64, error)

	// 分类和标签
	GetCategories() ([]string, error)
	GetTags(query string, limit int) ([]model.TagWithCount, int64, error)
	RebuildTagStats() error

	// 地理编码
	GeocodePhotoIfNeeded(photo *model.Photo) error
	RegeocodeAllPhotos() (int, error) // 重新解析所有有GPS照片的位置

	// 删除路径相关
	DeletePhotosByPathPrefix(pathPrefix string) (int64, error)
	GetPhotoIDsByPathPrefix(pathPrefix string) ([]uint, error)
	GetPhotosByPathPrefix(pathPrefix string) ([]*model.Photo, error)

	// 路径统计
	CountPhotosByPathPrefix(pathPrefix string) (int64, error)
	GetPathDerivedStatus(pathPrefix string) (*model.PathDerivedStatus, error)
	GetPathDerivedStatusBatch(prefixes []string) (map[string]*model.PathDerivedStatus, error)

	// 按状态计数
	CountByStatus() (*model.PhotoCountsResponse, error)

	// 照片状态管理
	BatchUpdateStatus(req *model.BatchUpdateStatusRequest) (int64, error)

	// 分类更新
	UpdateCategory(id uint, category string) error

	// 手动旋转（更新 manual_rotation 并重新生成缩略图）
	UpdateManualRotation(id uint, rotation int) error
	BatchRotate(req *model.BatchRotateRequest) (int64, error)

	// 事件聚类服务注入（解决循环初始化）
	SetEventClusteringService(EventClusteringService)
	SetPeopleService(PeopleService)

	// 缓存管理
	InvalidateScanPathsCache()
}

// photoService 照片服务实现
type photoService struct {
	repo                   repository.PhotoRepository
	photoTagRepo           repository.PhotoTagRepository
	db                     *gorm.DB
	scanJobRepo            repository.ScanJobRepository
	config                 *config.Config
	configService          ConfigService
	geocodeService         GeocodeService
	thumbnailGenerator     *util.ThumbnailGenerator
	thumbnailService       ThumbnailService
	geocodeTaskService     GeocodeTaskService
	peopleService          PeopleService
	eventClusteringService EventClusteringService
	writeQueue             *database.WriteQueue
	processPhotoFunc       func(string, os.FileInfo) (*model.Photo, error)
	activeJob              *activeScanJob
	taskMutex              sync.RWMutex
	autoScanMutex          sync.Mutex
	lastAutoScanCheck      time.Time

	// 扫描路径缓存
	enabledPathsCache     []string
	enabledPathsCacheTime time.Time
	enabledPathsCacheMu   sync.RWMutex

	// 筛选条件计数缓存（照片管理页分页总数，按筛选条件短期缓存）
	filteredCountCache   map[string]filteredCountEntry
	filteredCountCacheMu sync.RWMutex

	// 按状态计数缓存（/photos/counts：active/excluded 计数，全表聚合，NAS 上较慢）
	photoStatusCountsCache   *photoCountsCacheEntry
	photoStatusCountsCacheMu sync.Mutex
}

// filteredCountCacheTTL 筛选条件计数缓存存活时间。
const filteredCountCacheTTL = 10 * time.Second

// photoStatusCountsCacheTTL /photos/counts 按状态计数缓存存活时间。
// 短 TTL 配合写入路径主动失效，兼顾 NAS 读负载与最终一致性。
const photoStatusCountsCacheTTL = 10 * time.Second

// filteredCountEntry 筛选条件计数缓存条目。
type filteredCountEntry struct {
	count int64
	at    time.Time
}

// photoCountsCacheEntry /photos/counts 按状态计数缓存条目。
type photoCountsCacheEntry struct {
	counts *model.PhotoCountsResponse
	at     time.Time
}

func (s *photoService) GetThumbnailPhoto(ctx context.Context, id uint) (*model.Photo, time.Duration, error) {
	return s.repo.GetThumbnailPhoto(ctx, id)
}

func (s *photoService) SetPeopleService(peopleService PeopleService) {
	s.peopleService = peopleService
}

// NewPhotoService 创建照片服务
func NewPhotoService(repo repository.PhotoRepository, photoTagRepo repository.PhotoTagRepository, db *gorm.DB, scanJobRepo repository.ScanJobRepository, cfg *config.Config, configService ConfigService, geocodeService GeocodeService, thumbnailService ThumbnailService, geocodeTaskService GeocodeTaskService) PhotoService {
	// 初始化缩略图生成器（1024px，兼顾展示和 AI 理解）
	thumbnailGenerator := util.NewThumbnailGenerator(1024, 1024, 90, cfg.Photos.ThumbnailPath)

	service := &photoService{
		repo:               repo,
		photoTagRepo:       photoTagRepo,
		db:                 db,
		scanJobRepo:        scanJobRepo,
		config:             cfg,
		configService:      configService,
		geocodeService:     geocodeService,
		thumbnailGenerator: thumbnailGenerator,
		thumbnailService:   thumbnailService,
		geocodeTaskService: geocodeTaskService,
		writeQueue:         database.GetWriteQueue(),
		filteredCountCache: make(map[string]filteredCountEntry),
	}
	service.processPhotoFunc = service.processPhoto

	if service.scanJobRepo != nil {
		if err := service.scanJobRepo.InterruptNonTerminal("task interrupted because service restarted"); err != nil {
			logger.Warnf("Interrupt stale scan jobs failed: %v", err)
		}
	}

	return service
}

// executeWrite runs fn through WriteQueue if available, otherwise directly.
func (s *photoService) executeWrite(fn func() error) error {
	if s.writeQueue != nil {
		return s.writeQueue.Execute(fn)
	}
	return fn()
}

// GetPhotoByID 根据 ID 获取照片
func (s *photoService) GetPhotoByID(id uint) (*model.Photo, error) {
	photo, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	s.enrichPhotoTags([]*model.Photo{photo})
	return photo, nil
}

// GetPhotos 获取照片列表
func (s *photoService) GetPhotos(req *model.GetPhotosRequest) ([]*model.Photo, int64, error) {
	// 设置默认值
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}
	if req.PageSize > 200 {
		req.PageSize = 200
	}

	// 获取启用的扫描路径
	enabledPaths, err := s.getEnabledScanPaths()
	if err != nil {
		logger.Warnf("Failed to get enabled scan paths: %v", err)
		// 如果获取失败，仍然返回结果，但不过滤路径
		enabledPaths = nil
	}

	// 调用 Repository
	photos, total, err := s.repo.List(req.Page, req.PageSize, req.Analyzed, req.HasThumbnail, req.HasGPS, req.Location, req.Search, req.Category, req.Tag, req.SortBy, req.SortDesc, enabledPaths, req.Status)
	if err != nil {
		return nil, 0, err
	}
	s.enrichPhotoTags(photos)
	return photos, total, nil
}

// GetPhotosSummary 获取照片摘要列表（仅返回网格视图所需字段）
func (s *photoService) GetPhotosSummary(req *model.GetPhotosRequest) ([]*model.PhotoSummary, int64, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}
	if req.PageSize > 200 {
		req.PageSize = 200
	}

	enabledPaths, err := s.getEnabledScanPaths()
	if err != nil {
		logger.Warnf("Failed to get enabled scan paths: %v", err)
		enabledPaths = nil
	}

	// 列表查询始终不带总数（withTotal=false），避免 COUNT(*) OVER() 全量物化。
	// 总数按需通过独立 COUNT 查询 + 筛选条件缓存获取。
	start := time.Now()
	summaries, _, err := s.repo.ListSummaries(req.Page, req.PageSize, req.Analyzed, req.HasThumbnail, req.HasGPS, req.Location, req.Search, req.Category, req.Tag, req.SortBy, req.SortDesc, enabledPaths, req.Status, false)
	if err != nil {
		return nil, 0, err
	}
	s.enrichPhotoSummariesTags(summaries)

	// Dashboard 等无需总数的场景直接返回，跳过 COUNT 查询。
	if req.NoTotal {
		logger.Infof("[photos] list no_total=true page=%d page_size=%d items=%d elapsed=%dms filters=%s",
			req.Page, req.PageSize, len(summaries), time.Since(start).Milliseconds(), buildFilteredCountKey(req, enabledPaths))
		return summaries, 0, nil
	}

	total, hit, err := s.getCachedFilteredCount(req, enabledPaths)
	if err != nil {
		// 总数查询失败不阻塞列表展示
		logger.Warnf("[photos] list filtered count failed: %v", err)
		return summaries, 0, nil
	}
	logger.Infof("[photos] list no_total=false page=%d page_size=%d items=%d total=%d cache=%s elapsed=%dms filters=%s",
		req.Page, req.PageSize, len(summaries), total, cacheLabel(hit), time.Since(start).Milliseconds(), buildFilteredCountKey(req, enabledPaths))
	return summaries, total, nil
}

// cacheLabel 将布尔命中转为可读标签用于日志。
func cacheLabel(hit bool) string {
	if hit {
		return "hit"
	}
	return "miss"
}

// GetPhotosSummaryCursor 游标分页获取照片摘要（连续浏览模式）。
//
// 固定排序 taken_at DESC, id DESC（keyset 稳定排序），不执行 COUNT。
// cursor 由 handler 从 opaque 字符串解析得到；nextCursor 返回给 handler 编码。
// 复用与普通列表相同的筛选条件（enabledPaths 等），并回填标签。
func (s *photoService) GetPhotosSummaryCursor(req *model.GetPhotosRequest, cursor *repository.PhotoCursor, limit int) ([]*model.PhotoSummary, bool, *repository.PhotoCursor, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 200 {
		limit = 200
	}

	enabledPaths, err := s.getEnabledScanPaths()
	if err != nil {
		logger.Warnf("Failed to get enabled scan paths: %v", err)
		enabledPaths = nil
	}

	start := time.Now()
	summaries, hasMore, nextCursor, err := s.repo.ListSummariesCursor(
		req.Analyzed, req.HasThumbnail, req.HasGPS, req.Location, req.Search,
		req.Category, req.Tag, enabledPaths, req.Status, cursor, limit,
	)
	if err != nil {
		return nil, false, nil, err
	}
	s.enrichPhotoSummariesTags(summaries)

	logger.Infof("[photos] cursor list limit=%d items=%d has_more=%v elapsed=%dms filters=%s",
		limit, len(summaries), hasMore, time.Since(start).Milliseconds(), buildFilteredCountKey(req, enabledPaths))

	return summaries, hasMore, nextCursor, nil
}

// GetAdjacentPhotos 获取相邻照片 ID
func (s *photoService) GetAdjacentPhotos(id uint, req *model.GetPhotosRequest) (*model.AdjacentPhotosResponse, error) {
	enabledPaths, err := s.getEnabledScanPaths()
	if err != nil {
		logger.Warnf("Failed to get enabled scan paths: %v", err)
		enabledPaths = nil
	}
	return s.repo.GetAdjacent(id, req.Analyzed, req.HasThumbnail, req.HasGPS, req.Location, req.Search, req.Category, req.Tag, req.SortBy, req.SortDesc, enabledPaths, req.Status)
}

// CountAll 统计照片总数
func (s *photoService) CountAll() (int64, error) {
	return s.repo.Count()
}

// CountAnalyzed 统计已分析照片数
func (s *photoService) CountAnalyzed() (int64, error) {
	return s.repo.CountAnalyzed()
}

// CountUnanalyzed 统计未分析照片数
func (s *photoService) CountUnanalyzed() (int64, error) {
	return s.repo.CountUnanalyzed()
}

// GetCategories 获取所有分类
func (s *photoService) GetCategories() ([]string, error) {
	return s.repo.GetCategories()
}

// GetTags 获取热门标签
func (s *photoService) GetTags(query string, limit int) ([]model.TagWithCount, int64, error) {
	tags, err := s.repo.GetTags(query, limit)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.repo.CountTags()
	if err != nil {
		return tags, 0, err
	}
	return tags, total, nil
}

// enrichPhotoTags 从 photo_tags 表批量加载标签填充到 TagList 字段
func (s *photoService) enrichPhotoTags(photos []*model.Photo) {
	if len(photos) == 0 || s.photoTagRepo == nil {
		return
	}
	ids := make([]uint, 0, len(photos))
	for _, p := range photos {
		ids = append(ids, p.ID)
	}
	tagMap, err := s.photoTagRepo.GetTagsByPhotoIDs(ids)
	if err != nil {
		logger.Warnf("Failed to load photo tags: %v", err)
		return
	}
	for _, p := range photos {
		if tags, ok := tagMap[p.ID]; ok {
			p.TagList = tags
		}
	}
}

// enrichPhotoSummariesTags 从 photo_tags 表批量加载标签填充到 PhotoSummary 的 TagList 字段
func (s *photoService) enrichPhotoSummariesTags(summaries []*model.PhotoSummary) {
	if len(summaries) == 0 || s.photoTagRepo == nil {
		return
	}
	ids := make([]uint, 0, len(summaries))
	for _, p := range summaries {
		ids = append(ids, p.ID)
	}
	tagMap, err := s.photoTagRepo.GetTagsByPhotoIDs(ids)
	if err != nil {
		logger.Warnf("Failed to load photo tags: %v", err)
		return
	}
	for _, p := range summaries {
		if tags, ok := tagMap[p.ID]; ok {
			p.TagList = tags
		}
	}
}

// DeletePhotosByPathPrefix 根据路径前缀删除照片
func (s *photoService) DeletePhotosByPathPrefix(pathPrefix string) (int64, error) {
	photos, err := s.repo.ListByPathPrefix(pathPrefix)
	if err != nil {
		return 0, fmt.Errorf("list photos by path prefix: %w", err)
	}

	count := int64(0)
	for _, photo := range photos {
		if err := s.executeWrite(func() error {
			return s.deletePhotoAndTags(photo.ID)
		}); err != nil {
			logger.Warnf("Failed to delete photo %d: %v", photo.ID, err)
			continue
		}
		count++
	}

	logger.Infof("Deleted %d photos with path prefix: %s", count, pathPrefix)
	return count, nil
}

// deletePhotoAndTags 删除照片及其标签与统计，尽量在同一事务内完成以保证一致性。
// 同时清理关联 Face，并同步受影响人物的 face_count / photo_count / representative_face_id / identity profile，
// 避免产生悬空 Face（faces 引用已删 photo）。
// 当 db 不可用时退化为顺序删除（标签优先，避免统计漂移）。
func (s *photoService) deletePhotoAndTags(photoID uint) error {
	if s.db != nil {
		return s.db.Transaction(func(tx *gorm.DB) error {
			// 收集受影响人物 ID（删除 Face 前查询）。
			var affectedPersonIDs []uint
			if err := tx.Model(&model.Face{}).
				Where("photo_id = ? AND person_id IS NOT NULL AND person_id != 0", photoID).
				Distinct("person_id").
				Pluck("person_id", &affectedPersonIDs).Error; err != nil {
				return err
			}

			// 删除关联 Face（防止悬空 Face）。
			if err := tx.Where("photo_id = ?", photoID).Delete(&model.Face{}).Error; err != nil {
				return err
			}

			if s.photoTagRepo != nil {
				if err := s.photoTagRepo.DeleteTagsByPhotoIDTx(tx, photoID); err != nil {
					return err
				}
			}
			if err := s.repo.DeleteTx(tx, photoID); err != nil {
				return err
			}

			// 同步受影响人物状态。
			for _, pid := range affectedPersonIDs {
				if err := repository.RefreshPersonStatsRaw(tx, pid); err != nil {
					return err
				}
				if err := repository.FixRepresentativeFaceRaw(tx, pid); err != nil {
					return err
				}
			}
			if len(affectedPersonIDs) > 0 {
				if err := repository.MarkIdentityProfilesDirtyRaw(tx, affectedPersonIDs, "photo_deleted"); err != nil {
					return err
				}
			}
			return nil
		})
	}

	// db == nil 退化路径：顺序删除（无事务保护，仅用于极端降级场景）。
	if s.photoTagRepo != nil {
		if err := s.photoTagRepo.DeleteTagsByPhotoID(photoID); err != nil {
			return err
		}
	}
	// 降级路径不清理 Face（无 db 句柄），RepairBatch 的 orphan face 清理作为安全网兜底。
	return s.repo.Delete(photoID)
}

// RebuildTagStats 全量重建标签统计表，用于修复历史数据或异常漂移。可重复执行。
func (s *photoService) RebuildTagStats() error {
	if s.db == nil {
		return fmt.Errorf("database not available")
	}
	return database.RebuildPhotoTagStats(s.db)
}

// GetPhotoIDsByPathPrefix 根据路径前缀获取照片ID列表
func (s *photoService) GetPhotoIDsByPathPrefix(pathPrefix string) ([]uint, error) {
	photos, err := s.repo.ListByPathPrefix(pathPrefix)
	if err != nil {
		return nil, fmt.Errorf("list photos by path prefix: %w", err)
	}

	ids := make([]uint, 0, len(photos))
	for _, photo := range photos {
		ids = append(ids, photo.ID)
	}

	return ids, nil
}

// GetPhotosByPathPrefix 根据路径前缀获取照片列表
func (s *photoService) GetPhotosByPathPrefix(pathPrefix string) ([]*model.Photo, error) {
	photos, err := s.repo.ListByPathPrefix(pathPrefix)
	if err != nil {
		return nil, fmt.Errorf("list photos by path prefix: %w", err)
	}

	return photos, nil
}

// CountPhotosByPathPrefix 根据路径前缀统计照片数量
func (s *photoService) CountPhotosByPathPrefix(pathPrefix string) (int64, error) {
	start := time.Now()
	count, err := s.repo.CountByPathPrefix(pathPrefix)
	if err != nil {
		return 0, fmt.Errorf("count photos by path prefix: %w", err)
	}
	logger.Infof("[photos/count-by-paths] path=%s count=%d elapsed=%dms", pathPrefix, count, time.Since(start).Milliseconds())
	return count, nil
}

func (s *photoService) GetPathDerivedStatus(pathPrefix string) (*model.PathDerivedStatus, error) {
	status, err := s.repo.GetDerivedStatusByPathPrefix(pathPrefix)
	if err != nil {
		return nil, fmt.Errorf("get derived status by path prefix: %w", err)
	}
	return status, nil
}

func (s *photoService) GetPathDerivedStatusBatch(prefixes []string) (map[string]*model.PathDerivedStatus, error) {
	start := time.Now()
	stats, err := s.repo.GetDerivedStatusByPathPrefixes(prefixes)
	if err != nil {
		return nil, err
	}
	logger.Infof("[photos/derived-status-by-paths] paths=%d elapsed=%dms", len(prefixes), time.Since(start).Milliseconds())
	return stats, nil
}

func (s *photoService) CountByStatus() (*model.PhotoCountsResponse, error) {
	// /photos/counts 为全表聚合查询，NAS 上明显偏慢。短期缓存 + 写入路径失效，
	// 让照片管理页首屏阶段并发打开时复用同一份计数。
	start := time.Now()
	s.photoStatusCountsCacheMu.Lock()
	defer s.photoStatusCountsCacheMu.Unlock()
	if s.photoStatusCountsCache != nil && time.Since(s.photoStatusCountsCache.at) < photoStatusCountsCacheTTL {
		cached := *s.photoStatusCountsCache.counts
		logger.Infof("[photos/counts] cache=hit active=%d excluded=%d elapsed=%dms",
			cached.ActiveCount, cached.ExcludedCount, time.Since(start).Milliseconds())
		return &cached, nil
	}

	paths, err := s.getEnabledScanPaths()
	if err != nil {
		logger.Warnf("Failed to get enabled scan paths: %v", err)
		paths = nil
	}
	counts, err := s.repo.CountByStatus(paths)
	if err != nil {
		return nil, err
	}

	s.photoStatusCountsCache = &photoCountsCacheEntry{counts: counts, at: time.Now()}

	logger.Infof("[photos/counts] cache=miss active=%d excluded=%d elapsed=%dms",
		counts.ActiveCount, counts.ExcludedCount, time.Since(start).Milliseconds())
	return counts, nil
}

// invalidatePhotoStatusCountsCache 清除 /photos/counts 按状态计数缓存。
func (s *photoService) invalidatePhotoStatusCountsCache() {
	s.photoStatusCountsCacheMu.Lock()
	s.photoStatusCountsCache = nil
	s.photoStatusCountsCacheMu.Unlock()
}

// BatchUpdateStatus 批量更新照片状态
func (s *photoService) BatchUpdateStatus(req *model.BatchUpdateStatusRequest) (int64, error) {
	var count int64
	if err := s.executeWrite(func() error {
		var err error
		count, err = s.repo.BatchUpdateStatus(req.PhotoIDs, req.Status)
		return err
	}); err != nil {
		return 0, err
	}
	// 状态变化立即改变活跃照片计数，失效相关缓存
	if count > 0 {
		s.invalidateFilteredCountCache()
		s.invalidatePhotoStatusCountsCache()
		invalidatePhotoStatsCache()
	}
	return count, nil
}

// UpdateCategory 更新照片分类
func (s *photoService) UpdateCategory(id uint, category string) error {
	fields := peopleExclusionFields(category)
	fields["main_category"] = category
	if err := s.executeWrite(func() error {
		return s.repo.UpdateFields(id, fields)
	}); err != nil {
		return err
	}
	if s.peopleService != nil {
		return s.peopleService.HandleAnalysisCompleted(id)
	}
	return nil
}

// UpdateManualRotation 手动旋转并重新生成缩略图
func (s *photoService) UpdateManualRotation(id uint, rotation int) error {
	if err := s.executeWrite(func() error {
		return s.repo.UpdateManualRotation(id, rotation)
	}); err != nil {
		return err
	}
	logger.Infof("Photo %d manual_rotation updated to %d, regenerating thumbnail", id, rotation)
	// 同步重新生成缩略图（force=true 强制覆盖），确保 API 返回前缩略图已就绪
	if err := s.thumbnailService.GeneratePhoto(id, true); err != nil {
		logger.Warnf("Regenerate thumbnail after rotation update (photo %d): %v", id, err)
	}
	return nil
}

// BatchRotate 批量旋转照片（左转-90° / 右转+90°）
// DB 更新同步完成，缩略图重建异步执行避免超时
func (s *photoService) BatchRotate(req *model.BatchRotateRequest) (int64, error) {
	var affected int64
	var thumbnailIDs []uint
	for _, id := range req.PhotoIDs {
		photo, err := s.repo.GetByID(id)
		if err != nil {
			logger.Warnf("BatchRotate: skip photo %d: %v", id, err)
			continue
		}
		current := photo.ManualRotation
		var newRotation int
		if req.Direction == "right" {
			newRotation = (current + 90) % 360
		} else {
			newRotation = (current + 270) % 360
		}
		if err := s.executeWrite(func() error {
			return s.repo.UpdateManualRotation(id, newRotation)
		}); err != nil {
			logger.Warnf("BatchRotate: failed to rotate photo %d: %v", id, err)
			continue
		}
		thumbnailIDs = append(thumbnailIDs, id)
		affected++
	}
	// 异步重建缩略图
	if len(thumbnailIDs) > 0 {
		go func(ids []uint) {
			for _, id := range ids {
				if err := s.thumbnailService.GeneratePhoto(id, true); err != nil {
					logger.Warnf("BatchRotate: thumbnail regen failed (photo %d): %v", id, err)
				}
			}
			logger.Infof("BatchRotate: thumbnail regen done for %d photos", len(ids))
		}(thumbnailIDs)
	}
	return affected, nil
}

// SetEventClusteringService 注入事件聚类服务（避免循环初始化）
func (s *photoService) SetEventClusteringService(svc EventClusteringService) {
	s.eventClusteringService = svc
}

// getEnabledScanPaths 获取启用的扫描路径列表（带 30 秒缓存）
func (s *photoService) getEnabledScanPaths() ([]string, error) {
	s.enabledPathsCacheMu.RLock()
	if time.Since(s.enabledPathsCacheTime) < 30*time.Second && s.enabledPathsCache != nil {
		result := s.enabledPathsCache
		s.enabledPathsCacheMu.RUnlock()
		return result, nil
	}
	s.enabledPathsCacheMu.RUnlock()

	paths, err := s.loadEnabledPathsFromDB()
	if err != nil {
		return nil, err
	}

	s.enabledPathsCacheMu.Lock()
	s.enabledPathsCache = paths
	s.enabledPathsCacheTime = time.Now()
	s.enabledPathsCacheMu.Unlock()

	return paths, nil
}

// InvalidateScanPathsCache 清除扫描路径缓存（路径更新时调用）
func (s *photoService) InvalidateScanPathsCache() {
	s.enabledPathsCacheMu.Lock()
	s.enabledPathsCache = nil
	s.enabledPathsCacheTime = time.Time{}
	s.enabledPathsCacheMu.Unlock()

	// 扫描路径变化会改变可见照片集合，筛选条件计数一并失效
	s.invalidateFilteredCountCache()
	// 路径启用/禁用会影响按状态计数（路径表照片数与回收站计数），一并失效
	s.invalidatePhotoStatusCountsCache()
}

// getCachedFilteredCount 按筛选条件获取照片总数（带短期缓存）。
// 照片管理页翻页时同一筛选条件复用缓存的总数，避免每次都执行 COUNT 全表扫描。
// 返回值 hit 表示是否命中缓存，用于上层观测日志。
func (s *photoService) getCachedFilteredCount(req *model.GetPhotosRequest, enabledPaths []string) (count int64, hit bool, err error) {
	key := buildFilteredCountKey(req, enabledPaths)

	s.filteredCountCacheMu.RLock()
	if entry, ok := s.filteredCountCache[key]; ok && time.Since(entry.at) < filteredCountCacheTTL {
		s.filteredCountCacheMu.RUnlock()
		return entry.count, true, nil
	}
	s.filteredCountCacheMu.RUnlock()

	count, err = s.repo.CountWithFilters(req.Analyzed, req.HasThumbnail, req.HasGPS, req.Location, req.Search, req.Category, req.Tag, enabledPaths, req.Status)
	if err != nil {
		return 0, false, err
	}

	s.filteredCountCacheMu.Lock()
	s.filteredCountCache[key] = filteredCountEntry{count: count, at: time.Now()}
	s.filteredCountCacheMu.Unlock()
	return count, false, nil
}

// invalidateFilteredCountCache 清除筛选条件计数缓存。
func (s *photoService) invalidateFilteredCountCache() {
	s.filteredCountCacheMu.Lock()
	s.filteredCountCache = make(map[string]filteredCountEntry)
	s.filteredCountCacheMu.Unlock()
}

// buildFilteredCountKey 根据筛选条件构建缓存键。enabledPaths 一并纳入，避免路径变化后复用旧计数。
func buildFilteredCountKey(req *model.GetPhotosRequest, enabledPaths []string) string {
	var b strings.Builder
	b.WriteString("a=")
	if req.Analyzed != nil {
		b.WriteString(strconv.FormatBool(*req.Analyzed))
	}
	b.WriteString("|t=")
	if req.HasThumbnail != nil {
		b.WriteString(strconv.FormatBool(*req.HasThumbnail))
	}
	b.WriteString("|g=")
	if req.HasGPS != nil {
		b.WriteString(strconv.FormatBool(*req.HasGPS))
	}
	b.WriteString("|loc=")
	b.WriteString(req.Location)
	b.WriteString("|s=")
	b.WriteString(req.Search)
	b.WriteString("|cat=")
	b.WriteString(req.Category)
	b.WriteString("|tag=")
	b.WriteString(req.Tag)
	b.WriteString("|st=")
	b.WriteString(req.Status)
	b.WriteString("|p=")
	for i, p := range enabledPaths {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(p)
	}
	return b.String()
}

// loadEnabledPathsFromDB 从数据库加载启用的扫描路径
func (s *photoService) loadEnabledPathsFromDB() ([]string, error) {
	configValue, err := s.configService.GetWithDefault("photos.scan_paths", "")
	if err != nil {
		return nil, fmt.Errorf("get scan paths config: %w", err)
	}

	if configValue == "" {
		return nil, nil
	}

	var scanPathsConfig struct {
		Paths []struct {
			Path    string `json:"path"`
			Enabled bool   `json:"enabled"`
		} `json:"paths"`
	}

	if err := json.Unmarshal([]byte(configValue), &scanPathsConfig); err != nil {
		return nil, fmt.Errorf("parse scan paths config: %w", err)
	}

	var enabledPaths []string
	for _, p := range scanPathsConfig.Paths {
		if p.Enabled {
			enabledPaths = append(enabledPaths, p.Path)
		}
	}

	if len(enabledPaths) == 0 {
		return nil, nil
	}

	return enabledPaths, nil
}

// GeocodePhotoIfNeeded 如果照片有GPS但没有location，则进行地理编码
// 这个方法会实时获取位置并异步回写到数据库
func (s *photoService) GeocodePhotoIfNeeded(photo *model.Photo) error {
	// 检查是否需要地理编码
	if photo.GPSLatitude == nil || photo.GPSLongitude == nil {
		return nil // 没有GPS坐标
	}
	// 排除无效坐标 0,0
	if *photo.GPSLatitude == 0 && *photo.GPSLongitude == 0 {
		return nil
	}

	if photo.Location != "" {
		return nil // 已经有位置信息
	}

	if s.geocodeService == nil {
		logger.Debug("Geocode service not available")
		return nil // 地理编码服务不可用
	}

	// 实时进行地理编码
	location, err := s.geocodeService.ReverseGeocode(*photo.GPSLatitude, *photo.GPSLongitude)
	if err != nil {
		logger.Warnf("Real-time geocode failed for photo %d: %v", photo.ID, err)
		return nil // 不返回错误，允许继续显示照片
	}

	// 设置位置信息（立即返回给前端）- 使用标准显示格式
	photo.Location = location.FormatDisplay()
	photo.Country = location.Country
	photo.Province = location.Province
	photo.City = location.City
	photo.District = location.District
	photo.Street = location.Street
	photo.POI = location.POI
	logger.Debugf("Real-time geocoded photo %d: (%f, %f) -> %s",
		photo.ID, *photo.GPSLatitude, *photo.GPSLongitude, photo.Location)

	// 异步回写到数据库
	loc := &model.LocationFields{
		Location: photo.Location,
		Country:  location.Country,
		Province: location.Province,
		City:     location.City,
		District: location.District,
		Street:   location.Street,
		POI:      location.POI,
	}
	go func() {
		if err := s.executeWrite(func() error {
			return s.repo.UpdateLocationFull(photo.ID, loc)
		}); err != nil {
			logger.Errorf("Failed to update location for photo %d: %v", photo.ID, err)
		} else {
			logger.Debugf("Location saved to database for photo %d: %s", photo.ID, loc.Location)
		}
	}()

	return nil
}

// RegeocodeAllPhotos 重新解析所有有GPS照片的位置
// 返回成功更新的照片数量
func (s *photoService) RegeocodeAllPhotos() (int, error) {
	if s.geocodeService == nil {
		return 0, fmt.Errorf("geocode service not available")
	}

	// 获取所有有GPS坐标的照片
	photos, err := s.repo.ListWithGPS()
	if err != nil {
		return 0, fmt.Errorf("list photos with GPS: %w", err)
	}

	logger.Infof("Starting re-geocoding for %d photos", len(photos))

	updated := 0
	failed := 0
	for _, photo := range photos {
		if photo.GPSLatitude == nil || photo.GPSLongitude == nil {
			continue
		}
		// 排除无效坐标 0,0
		if *photo.GPSLatitude == 0 && *photo.GPSLongitude == 0 {
			continue
		}

		// 重新解析位置
		location, err := s.geocodeService.ReverseGeocode(*photo.GPSLatitude, *photo.GPSLongitude)
		if err != nil {
			logger.Warnf("Re-geocode failed for photo %d: %v", photo.ID, err)
			failed++
			continue
		}

		newLocation := location.FormatDisplay()

		// 更新数据库（强制覆盖所有位置字段，包括结构化字段回填）
		loc := &model.LocationFields{
			Location: newLocation,
			Country:  location.Country,
			Province: location.Province,
			City:     location.City,
			District: location.District,
			Street:   location.Street,
			POI:      location.POI,
		}
		if err := s.executeWrite(func() error {
			return s.repo.UpdateLocationFull(photo.ID, loc)
		}); err != nil {
			logger.Errorf("Failed to update location for photo %d: %v", photo.ID, err)
			failed++
			continue
		}

		logger.Debugf("Re-geocoded photo %d: %s -> %s", photo.ID, photo.Location, newLocation)
		updated++
	}

	logger.Infof("Re-geocoding completed: updated=%d, failed=%d, total=%d", updated, failed, len(photos))
	return updated, nil
}

// shouldExcludeDir 检查是否应该排除目录
func (s *photoService) shouldExcludeDir(dirName string) bool {
	for _, exclude := range s.config.Photos.ExcludeDirs {
		if dirName == exclude {
			return true
		}
	}
	return false
}

// isSupportedFormat 检查是否是支持的格式
func (s *photoService) isSupportedFormat(filePath string) bool {
	ext := strings.ToLower(filepath.Ext(filePath))
	for _, format := range s.config.Photos.SupportedFormats {
		if ext == format {
			return true
		}
	}
	return false
}
