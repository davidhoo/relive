package model

import "time"

// Response 统一响应格式
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}

// ErrorInfo 错误信息
type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// PagedResponse 分页响应
type PagedResponse struct {
	Items      interface{} `json:"items"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
}

// CursorPagedResponse 游标分页响应（无 COUNT，无 total/page）
type CursorPagedResponse struct {
	Items      interface{} `json:"items"`
	HasMore    bool        `json:"has_more"`
	NextCursor string      `json:"next_cursor,omitempty"`
}

// ScanPhotosRequest 扫描照片请求
type ScanPhotosRequest struct {
	Path string `json:"path" binding:"omitempty"` // 扫描路径 (optional, uses config default if empty)
}

// CleanupPhotosResponse 清理照片响应
type CleanupPhotosResponse struct {
	TotalCount   int `json:"total_count"`   // 检查总数
	DeletedCount int `json:"deleted_count"` // 删除数量
	SkippedCount int `json:"skipped_count"` // 跳过数量（无法访问的文件）
}

// GetPhotosRequest 获取照片列表请求
type GetPhotosRequest struct {
	Page         int    `form:"page" binding:"omitempty,min=1"`
	PageSize     int    `form:"page_size" binding:"omitempty,min=1,max=200"`
	Analyzed     *bool  `form:"analyzed"`      // 是否已分析（可选）
	HasThumbnail *bool  `form:"has_thumbnail"` // 是否有缩略图（可选）
	HasGPS       *bool  `form:"has_gps"`       // 是否有GPS位置（可选）
	Location     string `form:"location"`      // 位置筛选（可选）
	Search       string `form:"search"`        // 搜索关键词（可选，搜索路径、设备ID、标签）
	Category     string `form:"category"`      // 分类精确筛选（可选）
	Tag          string `form:"tag"`           // 标签筛选（可选）
	SortBy       string `form:"sort_by"`       // 排序字段（taken_at/overall_score）
	SortDesc     bool   `form:"sort_desc"`     // 是否降序
	Status       string `form:"status"`        // 状态筛选：active(默认)/excluded/all
	NoTotal      bool   `form:"no_total"`      // 不统计总数（Dashboard 最近照片等场景，跳过 COUNT 查询）

	// 连续浏览（游标分页）参数。Pagination=cursor 时启用，固定排序 taken_at DESC, id DESC，
	// 不执行 COUNT。Cursor 为上一页返回的 next_cursor，空表示首页。
	Pagination string `form:"pagination"` // "cursor" 启用游标分页；其它值/空走普通分页
	Cursor     string `form:"cursor"`     // 游标字符串（opaque base64）
}

// AdjacentPhotosResponse 相邻照片响应
type AdjacentPhotosResponse struct {
	PrevID *uint `json:"prev_id"` // 上一张照片 ID（null 表示已到头）
	NextID *uint `json:"next_id"` // 下一张照片 ID（null 表示已到尾）
}

// GetDisplayPhotoRequest 获取展示照片请求
type GetDisplayPhotoRequest struct {
	DeviceID string `form:"device_id"` // 设备 ID（可选）
}

// GetDisplayPhotoResponse 获取展示照片响应
type GetDisplayPhotoResponse struct {
	PhotoID      uint      `json:"photo_id"`
	FilePath     string    `json:"file_path"`
	Width        int       `json:"width"`
	Height       int       `json:"height"`
	TakenAt      time.Time `json:"taken_at"`
	Location     string    `json:"location"`
	MemoryScore  int       `json:"memory_score"`
	BeautyScore  int       `json:"beauty_score"`
	OverallScore int       `json:"overall_score"`
}

// DisplayStrategyConfig 展示策略配置
type DisplayStrategyConfig struct {
	Algorithm            string  `json:"algorithm"`
	MinBeautyScore       int     `json:"minBeautyScore"`
	MinMemoryScore       int     `json:"minMemoryScore"`
	DailyCount           int     `json:"dailyCount"`
	CandidatePoolFactor  int     `json:"candidatePoolFactor,omitempty"`
	MinTimeGapHours      int     `json:"minTimeGapHours,omitempty"`
	MaxPhotosPerEvent    int     `json:"maxPhotosPerEvent,omitempty"`
	MaxPhotosPerLocation int     `json:"maxPhotosPerLocation,omitempty"`
	LocationBucketKM     float64 `json:"locationBucketKm,omitempty"`

	// 策展引擎参数（Algorithm = "event_curated" 时使用）
	CurationTimeTunnelDays      int     `json:"curationTimeTunnelDays,omitempty"`      // 往年今日 ±N 天，默认 7
	CurationTopEventsLimit      int     `json:"curationTopEventsLimit,omitempty"`      // 巅峰回忆提名数，默认 20
	CurationGeoEventsLimit      int     `json:"curationGeoEventsLimit,omitempty"`      // 地理漂移提名数，默认 10
	CurationHiddenGemsMinBeauty int     `json:"curationHiddenGemsMinBeauty,omitempty"` // 角落遗珠最低美感分，默认 60
	CurationSeasonBoost         float64 `json:"curationSeasonBoost,omitempty"`         // 季节对齐加权，默认 1.2
	CurationFreshnessPenalty    float64 `json:"curationFreshnessPenalty,omitempty"`    // 近期展示惩罚，默认 0.1
	CurationPeopleBonus         float64 `json:"curationPeopleBonus,omitempty"`         // 人物偏好加分，默认 20
	CurationDisplayDecayFactor  float64 `json:"curationDisplayDecayFactor,omitempty"`  // 展示衰减因子，默认 0.1
	CurationFreshnessDays       int     `json:"curationFreshnessDays,omitempty"`       // 新鲜度窗口天数，默认 30
	CurationPeopleEventsLimit   int     `json:"curationPeopleEventsLimit,omitempty"`   // 人物专题提名数，默认 10
	CurationSeasonEventsLimit   int     `json:"curationSeasonEventsLimit,omitempty"`   // 季节专题提名数，默认 10
}

// PreviewDisplayPhotosRequest 展示策略预览请求
type PreviewDisplayPhotosRequest struct {
	Algorithm      string `json:"algorithm"`
	MinBeautyScore int    `json:"minBeautyScore"`
	MinMemoryScore int    `json:"minMemoryScore"`
	DailyCount     int    `json:"dailyCount"`
	PreviewDate    string `json:"previewDate"`
	ExcludeIDs     []uint `json:"excludeIds,omitempty"` // 前端会话级临时排除（预览过的照片 ID）
}

// PreviewDisplayPhotosResponse 展示策略预览响应
type PreviewDisplayPhotosResponse struct {
	Algorithm   string   `json:"algorithm"`
	Count       int      `json:"count"`
	PreviewDate string   `json:"previewDate,omitempty"`
	Photos      []*Photo `json:"photos"`
}

// DeviceStatsResponse 设备统计响应
type DeviceStatsResponse struct {
	Total  int64            `json:"total"`
	Online int64            `json:"online"`
	ByType map[string]int64 `json:"by_type"` // 按设备类型统计
}

// ==================== 设备管理 DTOs ====================

// CreateDeviceRequest 创建设备请求（管理员）
type CreateDeviceRequest struct {
	Name          string `json:"name" binding:"required"` // 设备名称（用户填写）
	DeviceType    string `json:"device_type"`             // 设备类型：embedded/mobile/web/offline/service
	Description   string `json:"description"`             // 描述/备注
	RenderProfile string `json:"render_profile"`          // 嵌入式渲染规格
}

// CreateDeviceResponse 创建设备响应（包含 API Key，仅创建时返回）
type CreateDeviceResponse struct {
	ID            uint      `json:"id"`
	CreatedAt     time.Time `json:"created_at"`
	DeviceID      string    `json:"device_id"`
	Name          string    `json:"name"`
	APIKey        string    `json:"api_key"` // ⚠️ 仅创建时返回，之后无法查看
	DeviceType    string    `json:"device_type"`
	Description   string    `json:"description"`
	RenderProfile string    `json:"render_profile"`
}

type UpdateDeviceRenderProfileRequest struct {
	RenderProfile string `json:"render_profile" binding:"required"`
}

// DeviceDetailResponse 设备详情响应（包含 API Key）
type DeviceDetailResponse struct {
	ID            uint      `json:"id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	DeviceID      string    `json:"device_id"`
	Name          string    `json:"name"`
	APIKey        string    `json:"api_key"` // 设备的 API Key
	IPAddress     string    `json:"ip_address"`
	DeviceType    string    `json:"device_type"`
	RenderProfile string    `json:"render_profile"`
	IsEnabled     bool      `json:"is_enabled"` // 是否可用
	Online        bool      `json:"online"`     // 是否在线（根据最近活跃时间计算）
	LastSeen      time.Time `json:"last_seen,omitempty"`
}

// RecordDisplayRequest 上报展示记录请求
type RecordDisplayRequest struct {
	DeviceID  string `json:"device_id" binding:"required"`
	PhotoID   uint   `json:"photo_id" binding:"required"`
	Algorithm string `json:"algorithm"`
}

// PhotoStatsResponse 照片统计响应
type PhotoStatsResponse struct {
	Total      int64 `json:"total"`
	Analyzed   int64 `json:"analyzed"`
	Unanalyzed int64 `json:"unanalyzed"`
}

// AIAnalyzeRequest AI 分析请求
type AIAnalyzeRequest struct {
	PhotoID uint `json:"photo_id" binding:"required"` // 照片 ID
}

// AIAnalyzeBatchRequest AI 批量分析请求
type AIAnalyzeBatchRequest struct {
	Limit int `json:"limit"` // 分析数量限制（默认100）
}

// AIAnalyzeBatchResponse AI 批量分析响应
type AIAnalyzeBatchResponse struct {
	TotalCount   int     `json:"total_count"`   // 总数
	SuccessCount int     `json:"success_count"` // 成功数
	FailedCount  int     `json:"failed_count"`  // 失败数
	TotalCost    float64 `json:"total_cost"`    // 总成本（人民币）
	Duration     float64 `json:"duration"`      // 耗时（秒）
}

// AIAnalyzeProgressResponse AI 分析进度响应
type AIAnalyzeProgressResponse struct {
	Total      int64   `json:"total"`      // 照片总数
	Analyzed   int64   `json:"analyzed"`   // 已分析数
	Unanalyzed int64   `json:"unanalyzed"` // 未分析数
	Progress   float64 `json:"progress"`   // 进度百分比
	Provider   string  `json:"provider"`   // 当前使用的 provider
}

// SystemHealthResponse 系统健康检查响应
type SystemHealthResponse struct {
	Status    string    `json:"status"` // healthy / unhealthy
	Version   string    `json:"version"`
	Uptime    int64     `json:"uptime"`    // 运行时间（秒）
	Timestamp time.Time `json:"timestamp"` // 检查时间
}

// SystemResetRequest 系统还原请求
type SystemResetRequest struct {
	ConfirmText string `json:"confirm_text" binding:"required"` // 确认文本，必须为 "RESET"
}

// SystemResetResponse 系统还原响应
type SystemResetResponse struct {
	Success          bool   `json:"success"`
	Message          string `json:"message"`
	RestartScheduled bool   `json:"restart_scheduled"` // 是否已安排进程退出并重启
}

// SystemStatsResponse 系统统计响应
type SystemStatsResponse struct {
	TotalPhotos       int64      `json:"total_photos"`
	AnalyzedPhotos    int64      `json:"analyzed_photos"`
	UnanalyzedPhotos  int64      `json:"unanalyzed_photos"`
	TotalDevices      int64      `json:"total_devices"`
	OnlineDevices     int64      `json:"online_devices"`
	TotalDisplays     int64      `json:"total_displays"`
	StorageSize       int64      `json:"storage_size"`                  // 存储空间（字节）
	DatabaseSize      int64      `json:"database_size"`                 // 数据库大小（字节）
	DatabaseUpdatedAt *time.Time `json:"database_updated_at,omitempty"` // 数据库最后修改时间
	GoVersion         string     `json:"go_version"`                    // Go 版本
	Uptime            int64      `json:"uptime"`                        // 运行时长（秒）
	Timestamp         time.Time  `json:"timestamp"`                     // 统计时间
}

// SystemEnvironmentResponse 系统环境信息响应
type SystemEnvironmentResponse struct {
	IsDocker    bool   `json:"is_docker"`    // 是否在 Docker 中运行
	DefaultPath string `json:"default_path"` // 默认路径（Docker 中为 /app，否则为当前工作目录）
	WorkDir     string `json:"work_dir"`     // 当前工作目录
}

// ScanPathConfig 扫描路径配置
type ScanPathConfig struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Path            string `json:"path"`
	IsDefault       bool   `json:"is_default"`
	Enabled         bool   `json:"enabled"`
	AutoScanEnabled bool   `json:"auto_scan_enabled"`
	CreatedAt       string `json:"created_at"`
	LastScannedAt   string `json:"last_scanned_at,omitempty"`
}

// ScanPathsConfig 扫描路径配置集合
type ScanPathsConfig struct {
	Paths []ScanPathConfig `json:"paths"`
}

// ValidatePathRequest validates a scan path
type ValidatePathRequest struct {
	Path string `json:"path" binding:"required"`
}

// ValidatePathResponse returns validation result
type ValidatePathResponse struct {
	Valid bool   `json:"valid"`
	Error string `json:"error,omitempty"`
}

// ListDirectoriesRequest 列出目录内容请求
type ListDirectoriesRequest struct {
	Path string `json:"path" binding:"required"`
}

// DirectoryEntry 目录条目
type DirectoryEntry struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	IsDir bool   `json:"is_dir"`
}

// ListDirectoriesResponse 列出目录内容响应
type ListDirectoriesResponse struct {
	Entries     []DirectoryEntry `json:"entries"`
	ParentPath  string           `json:"parent_path,omitempty"`
	CurrentPath string           `json:"current_path"`
}

// CountPhotosByPathsRequest 按路径统计照片数量请求
type CountPhotosByPathsRequest struct {
	Paths []string `json:"paths" binding:"required"`
}

// CountPhotosByPathsResponse 按路径统计照片数量响应
type CountPhotosByPathsResponse struct {
	Counts map[string]int64 `json:"counts"` // key: path, value: count
}

type PathDerivedStatus struct {
	PhotoTotal       int64 `json:"photo_total"`
	AnalyzedTotal    int64 `json:"analyzed_total"`
	ThumbnailTotal   int64 `json:"thumbnail_total"`
	ThumbnailReady   int64 `json:"thumbnail_ready"`
	ThumbnailFailed  int64 `json:"thumbnail_failed"`
	ThumbnailPending int64 `json:"thumbnail_pending"`
	GeocodeTotal     int64 `json:"geocode_total"`
	GeocodeReady     int64 `json:"geocode_ready"`
	GeocodeFailed    int64 `json:"geocode_failed"`
	GeocodePending   int64 `json:"geocode_pending"`
}

type CountDerivedStatusByPathsRequest struct {
	Paths []string `json:"paths" binding:"required"`
}

type CountDerivedStatusByPathsResponse struct {
	Stats map[string]PathDerivedStatus `json:"stats"`
}

// In-memory 任务状态常量（ThumbnailTask / GeocodeTask 共用）
const (
	TaskStatusRunning  = "running"
	TaskStatusIdle     = "idle"
	TaskStatusPaused   = "paused"
	TaskStatusStopping = "stopping"
	TaskStatusStopped  = "stopped"
)

// ScanTask 扫描任务状态
type ScanTask struct {
	ID              string     `json:"id"`
	Status          string     `json:"status"` // pending, running, completed, failed
	Type            string     `json:"type"`   // scan, rebuild
	Path            string     `json:"path"`
	Phase           string     `json:"phase,omitempty"`
	TotalFiles      int        `json:"total_files"`
	DiscoveredFiles int        `json:"discovered_files,omitempty"`
	ProcessedFiles  int        `json:"processed_files"`
	NewPhotos       int        `json:"new_photos"`
	UpdatedPhotos   int        `json:"updated_photos"`
	DeletedPhotos   int        `json:"deleted_photos,omitempty"`
	SkippedFiles    int        `json:"skipped_files,omitempty"`
	CurrentFile     string     `json:"current_file,omitempty"`
	ErrorMessage    string     `json:"error_message,omitempty"`
	StartedAt       time.Time  `json:"started_at"`
	StopRequestedAt *time.Time `json:"stop_requested_at,omitempty"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
}

// IsRunning 检查任务是否运行中
func (t *ScanTask) IsRunning() bool {
	return t.Status == ScanJobStatusRunning || t.Status == ScanJobStatusStopping
}

// StartScanRequest 开始扫描请求
type StartScanRequest struct {
	Path string `json:"path,omitempty"`
}

// StartScanResponse 开始扫描响应
type StartScanResponse struct {
	TaskID string `json:"task_id"`
}

// GetScanProgressResponse 获取扫描进度响应
type GetScanProgressResponse struct {
	Task      *ScanTask `json:"task"`
	IsRunning bool      `json:"is_running"`
}

type ThumbnailTask struct {
	Status         string     `json:"status"`
	CurrentPhotoID uint       `json:"current_photo_id,omitempty"`
	CurrentFile    string     `json:"current_file,omitempty"`
	ProcessedJobs  int64      `json:"processed_jobs"`
	StartedAt      *time.Time `json:"started_at,omitempty"`
	StoppedAt      *time.Time `json:"stopped_at,omitempty"`
}

type ThumbnailStatsResponse struct {
	Total      int64 `json:"total"`
	Pending    int64 `json:"pending"`
	Queued     int64 `json:"queued"`
	Processing int64 `json:"processing"`
	Completed  int64 `json:"completed"`
	Failed     int64 `json:"failed"`
	Cancelled  int64 `json:"cancelled"`
}

type ThumbnailEnqueueRequest struct {
	PhotoID uint `json:"photo_id" binding:"required"`
	Force   bool `json:"force"`
}

type ThumbnailBatchEnqueueRequest struct {
	Path string `json:"path" binding:"required"`
}

type GeocodeTask struct {
	Status         string     `json:"status"`
	CurrentPhotoID uint       `json:"current_photo_id,omitempty"`
	ProcessedJobs  int64      `json:"processed_jobs"`
	StartedAt      *time.Time `json:"started_at,omitempty"`
	StoppedAt      *time.Time `json:"stopped_at,omitempty"`
}

type GeocodeStatsResponse struct {
	Total      int64 `json:"total"`
	Pending    int64 `json:"pending"`
	Queued     int64 `json:"queued"`
	Processing int64 `json:"processing"`
	Completed  int64 `json:"completed"`
	Failed     int64 `json:"failed"`
	Cancelled  int64 `json:"cancelled"`
}

type GeocodeEnqueueRequest struct {
	PhotoID uint `json:"photo_id" binding:"required"`
	Force   bool `json:"force"`
}

type GeocodeBatchEnqueueRequest struct {
	Path string `json:"path" binding:"required"`
}

type PeopleTask struct {
	Status         string     `json:"status"`
	CurrentPhotoID uint       `json:"current_photo_id,omitempty"`
	CurrentPhase   string     `json:"current_phase,omitempty"`
	CurrentMessage string     `json:"current_message,omitempty"`
	ProcessedJobs  int64      `json:"processed_jobs"`
	StartedAt      *time.Time `json:"started_at,omitempty"`
	StoppedAt      *time.Time `json:"stopped_at,omitempty"`
}

type PeopleStatsResponse struct {
	Total                      int64 `json:"total"`
	Pending                    int64 `json:"pending"`
	Queued                     int64 `json:"queued"`
	Processing                 int64 `json:"processing"`
	Completed                  int64 `json:"completed"`
	Failed                     int64 `json:"failed"`
	Cancelled                  int64 `json:"cancelled"`
	PendingFacesTotal          int64 `json:"pending_faces_total"`
	PendingFacesNeverClustered int64 `json:"pending_faces_never_clustered"`
	PendingFacesRetried        int64 `json:"pending_faces_retried"`
	TotalFaces                 int64 `json:"total_faces"`
	// DetectedPhotos 已检测照片数（按照片当前 face_process_status 计算：ready/no_face/failed），
	// 独立于 people_jobs 任务明细，清理终态任务后仍保持一致。
	DetectedPhotos int64 `json:"detected_photos"`
	// PendingPhotos 待检测照片数（face_process_status 为 none/pending/processing 的活跃照片）。
	PendingPhotos int64 `json:"pending_photos"`
}

type PersonMergeSuggestionTask struct {
	Status         string     `json:"status"`
	CurrentMessage string     `json:"current_message,omitempty"`
	ProcessedPairs int64      `json:"processed_pairs"`
	StartedAt      *time.Time `json:"started_at,omitempty"`
	StoppedAt      *time.Time `json:"stopped_at,omitempty"`
	// Partial 表示存在未解决目标（与 pending/dirty/idle 无关）。
	Partial bool `json:"partial,omitempty"`
	// RetryDueCount 到期待重试目标数（单位：目标）；与 RetryDeferredCount 互斥。
	RetryDueCount int `json:"retry_due_count,omitempty"`
	// RetryDeferredCount 退避中尚未到期的重试目标数。
	RetryDeferredCount int `json:"retry_deferred_count,omitempty"`
	// RetryTotalCount 当前仍在预算内的技术重试目标总数（不含 exhausted/waiting_evidence）。
	RetryTotalCount int `json:"retry_total_count,omitempty"`
	// RetryExhaustedCount 重试已耗尽的未解决目标数。
	RetryExhaustedCount int `json:"retry_exhausted_count,omitempty"`
	// WaitingEvidenceCount 等待更多有效证据的目标数。
	WaitingEvidenceCount int `json:"waiting_evidence_count,omitempty"`
	// UnresolvedTargetCount 全部未解决目标去重总数。
	UnresolvedTargetCount int `json:"unresolved_target_count,omitempty"`
}

// PersonMergeSuggestionFailureItem 是失败列表 API 的一行（不含详情展开前的大字段以外的阻塞 ID）。
type PersonMergeSuggestionFailureItem struct {
	TargetPersonID   uint       `json:"target_person_id"`
	State            string     `json:"state"`
	ReasonCode       string     `json:"reason_code"`
	Attempts         int        `json:"attempts"`
	NextRetryAt      *time.Time `json:"next_retry_at,omitempty"`
	LastFailedAt     time.Time  `json:"last_failed_at"`
	BlockingPersonIDs []uint    `json:"blocking_person_ids,omitempty"`
}

// PersonMergeFailureRetryRequest 人工重试所选未解决目标。
type PersonMergeFailureRetryRequest struct {
	TargetIDs []uint `json:"target_ids" binding:"required,min=1,max=100,dive,gt=0"`
}

// PersonMergeFailureRetrySkip 人工重试跳过项。
type PersonMergeFailureRetrySkip struct {
	TargetPersonID uint   `json:"target_person_id"`
	Reason         string `json:"reason"`
}

// PersonMergeFailureRetryResponse 人工重试结果。
type PersonMergeFailureRetryResponse struct {
	AcceptedTargetIDs []uint                         `json:"accepted_target_ids"`
	Skipped           []PersonMergeFailureRetrySkip  `json:"skipped,omitempty"`
}

type PersonMergeSuggestionStatsResponse struct {
	Total         int64 `json:"total"`
	Pending       int64 `json:"pending"`
	Applied       int64 `json:"applied"`
	Dismissed     int64 `json:"dismissed"`
	Obsolete      int64 `json:"obsolete"`
	PendingItems  int64 `json:"pending_items"`
	ExcludedItems int64 `json:"excluded_items"`
	MergedItems   int64 `json:"merged_items"`
}

type ListPersonMergeSuggestionsRequest struct {
	Page     int    `form:"page" binding:"omitempty,min=1"`
	PageSize int    `form:"page_size" binding:"omitempty,min=1,max=100"`
	Status   string `form:"status"`
	TargetID uint   `form:"target_id"`
	SortBy   string `form:"sort_by"`
	SortDesc bool   `form:"sort_desc"`
}

type PersonMergeSuggestionItemResponse struct {
	ID                uint            `json:"id"`
	SuggestionID      uint            `json:"suggestion_id"`
	CandidatePersonID uint            `json:"candidate_person_id"`
	SimilarityScore   float64         `json:"similarity_score"`
	Rank              int             `json:"rank"`
	Status            string          `json:"status"`
	MatchSource       string          `json:"match_source"`
	Warning           string          `json:"warning,omitempty"`
	CandidatePerson   *PersonResponse `json:"candidate_person,omitempty"`
}

type PersonMergeSuggestionResponse struct {
	ID                     uint                                `json:"id"`
	TargetPersonID         uint                                `json:"target_person_id"`
	TargetCategorySnapshot string                              `json:"target_category_snapshot"`
	Status                 string                              `json:"status"`
	CandidateCount         int                                 `json:"candidate_count"`
	TopSimilarity          float64                             `json:"top_similarity"`
	ReviewedAt             *time.Time                          `json:"reviewed_at,omitempty"`
	CreatedAt              time.Time                           `json:"created_at"`
	UpdatedAt              time.Time                           `json:"updated_at"`
	TargetPerson           *PersonResponse                     `json:"target_person,omitempty"`
	Items                  []PersonMergeSuggestionItemResponse `json:"items,omitempty"`
}

type ReviewPersonMergeSuggestionRequest struct {
	Action             string `json:"action" binding:"required,oneof=exclude apply dismiss"`
	CandidatePersonIDs []uint `json:"candidate_person_ids,omitempty"`
}

type PeopleBatchEnqueueRequest struct {
	Path string `json:"path" binding:"required"`
}

type FaceResponse struct {
	ID               uint       `json:"id"`
	PhotoID          uint       `json:"photo_id"`
	PersonID         *uint      `json:"person_id,omitempty"`
	BBoxX            float64    `json:"bbox_x"`
	BBoxY            float64    `json:"bbox_y"`
	BBoxWidth        float64    `json:"bbox_width"`
	BBoxHeight       float64    `json:"bbox_height"`
	Confidence       float64    `json:"confidence"`
	QualityScore     float64    `json:"quality_score"`
	ThumbnailPath    string     `json:"thumbnail_path,omitempty"`
	ClusterStatus    string     `json:"cluster_status,omitempty"`
	ClusterScore     float64    `json:"cluster_score"`
	ManualLocked     bool       `json:"manual_locked"`
	ManualLockReason string     `json:"manual_lock_reason,omitempty"`
	ManualLockedAt   *time.Time `json:"manual_locked_at,omitempty"`
	ExclusionReason  string     `json:"exclusion_reason,omitempty"`
	ExcludedAt       *time.Time `json:"excluded_at,omitempty"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type PersonResponse struct {
	ID                   uint           `json:"id"`
	Name                 string         `json:"name,omitempty"`
	Category             string         `json:"category"`
	RepresentativeFaceID *uint          `json:"representative_face_id,omitempty"`
	HasAvatar            bool           `json:"has_avatar"`
	AvatarLocked         bool           `json:"avatar_locked"`
	FaceCount            int            `json:"face_count"`
	PhotoCount           int            `json:"photo_count"`
	Hidden               bool           `json:"hidden"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
	Faces                []FaceResponse `json:"faces,omitempty"`
}

type PhotoPersonResponse struct {
	PhotoID           uint             `json:"photo_id"`
	FaceProcessStatus string           `json:"face_process_status"`
	FaceCount         int              `json:"face_count"`
	TopPersonCategory string           `json:"top_person_category"`
	People            []PersonResponse `json:"people"`
	ExcludedFaces     []FaceResponse   `json:"excluded_faces,omitempty"`
	// PendingReviewFaces 待质检样本（cluster_status=review_required）。
	// 不参与聚类，照片详情页须明确提示“待质检”，与普通待识别区分。
	PendingReviewFaces []FaceResponse `json:"pending_review_faces,omitempty"`
}

// UpdateFaceExclusionRequest 标记/恢复人脸排除状态
type UpdateFaceExclusionRequest struct {
	FaceIDs  []uint `json:"face_ids" binding:"required,min=1"`
	Excluded bool   `json:"excluded"`
	Reason   string `json:"reason,omitempty"`
}

// FaceExclusionResult 排除操作返回的受影响照片摘要
type FaceExclusionResult struct {
	Updated int                   `json:"updated"`
	Photos  []PhotoPersonResponse `json:"photos"`
}

// ---- 人脸质检审核 DTO ----

// FaceQualityStatsResponse 质检全局统计。
type FaceQualityStatsResponse struct {
	PendingReview             int64            `json:"pending_review"`
	HistoricalMissingEvidence int64            `json:"historical_missing_evidence"`
	RescoreRetryable          int64            `json:"rescore_retryable"`
	AutoExcluded              int64            `json:"auto_excluded"`
	ManualConfirmed           int64            `json:"manual_confirmed"`
	Total                     int64            `json:"total"`
	ByReason                  map[string]int64 `json:"by_reason"`
	ByRuleVersion             map[string]int64 `json:"by_rule_version"`
}

// FaceQualityReviewQuery 审核页查询参数。
type FaceQualityReviewQuery struct {
	// state 为队列分流权威值：pending_review / historical_missing_evidence /
	// rescore_retryable / auto_excluded / manual_confirmed。
	State       string `form:"state"`
	Reason      string `form:"reason"` // non_face/low_quality
	Source      string `form:"source"` // auto/manual
	RuleVersion string `form:"rule_version"`
	StartTime   string `form:"start_time"` // RFC3339
	EndTime     string `form:"end_time"`   // RFC3339
	Page        int    `form:"page"`
	PageSize    int    `form:"page_size"`
}

// FaceQualityReviewItem 单张人脸的审核卡片上下文。
type FaceQualityReviewItem struct {
	EventID           uint       `json:"event_id"`
	PhotoID           uint       `json:"photo_id"`
	FaceID            *uint      `json:"face_id,omitempty"`
	Decision          string     `json:"decision"`
	Reason            string     `json:"reason,omitempty"`
	Source            string     `json:"source"`
	RuleVersion       string     `json:"rule_version"`
	ModelVersion      string     `json:"model_version"`
	ReasonCodes       []string   `json:"reason_codes,omitempty"`
	ReviewAction      string     `json:"review_action,omitempty"`
	ReviewedAt        *time.Time `json:"reviewed_at,omitempty"`
	RestoredAt        *time.Time `json:"restored_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	BBoxX             float64    `json:"bbox_x"`
	BBoxY             float64    `json:"bbox_y"`
	BBoxWidth         float64    `json:"bbox_width"`
	BBoxHeight        float64    `json:"bbox_height"`
	ThumbnailPath     string     `json:"thumbnail_path,omitempty"`
	PhotoFilePath     string     `json:"photo_file_path,omitempty"`
	PhotoThumbnail    string     `json:"photo_thumbnail,omitempty"`
	FaceValidityScore float64    `json:"face_validity_score"`
	QualityScore      float64    `json:"quality_score"`
	EvidenceJSON      string     `json:"evidence_json,omitempty"`
	// 证据来源/状态（向后兼容新增，旧客户端忽略）。
	EvidenceOrigin string `json:"evidence_origin,omitempty"`
	EvidenceState  string `json:"evidence_state,omitempty"`
	RescoreRunID   *uint  `json:"rescore_run_id,omitempty"`
	// EvidencePipeline 证据管线：legacy_v1 / independent_v2。
	// legacy_v1 记录仅展示「旧版同源指标，仅供历史追溯」，不得作为人工判断有效性/质量分的依据。
	// independent_v2 记录展示 EvidenceV2 的四组结构化证据。
	EvidencePipeline string `json:"evidence_pipeline,omitempty"`
	// EvidenceV2 v2 独立复核的结构化证据（仅 evidence_pipeline=independent_v2 时非 nil）。
	// 包含主检测分、独立验证器结果/版本、原图人脸框/上下文裁剪尺寸、归一化质量特征、建议决策。
	// 不得把它再次压成单一「有效性」百分比。
	EvidenceV2 *FaceQualityEvidenceV2 `json:"evidence_v2,omitempty"`
	// SuggestedDecision shadow 校准的系统建议决策（non_face/low_quality）。
	// 审核页展示「系统建议 X 但降级为 review_required」，供人工校准阈值。
	SuggestedDecision string `json:"suggested_decision,omitempty"`
	// QualityEvidenceAvailable 仅当 EvidenceJSON 非空且能反序列化为 FaceQualityEvidence 时为 true。
	// 用于区分“模型真实评分（含 0 分）”与“历史回填无证据样本”，不依据数值字段推断。
	QualityEvidenceAvailable bool `json:"quality_evidence_available"`
}

// FaceQualityReviewPage 审核页分页响应。
type FaceQualityReviewPage struct {
	Items      []FaceQualityReviewItem `json:"items"`
	Total      int64                   `json:"total"`
	Page       int                     `json:"page"`
	PageSize   int                     `json:"page_size"`
	TotalPages int                     `json:"total_pages"`
}

// FaceQualityDecisionRequest 人工质检决策（批量）。
type FaceQualityDecisionRequest struct {
	EventIDs []uint `json:"event_ids" binding:"required,min=1"`
	Action   string `json:"action" binding:"required"`
	Reason   string `json:"reason,omitempty"` // confirm_exclude 时可指定，否则由 action 决定
}

// FaceQualityDecisionResult 质检决策结果。
type FaceQualityDecisionResult struct {
	Processed int `json:"processed"`
}

// FaceQualityRestoreRequest 按规则版本恢复自动排除。
type FaceQualityRestoreRequest struct {
	RuleVersion string `json:"rule_version" binding:"required"`
	Limit       int    `json:"limit,omitempty"`
}

// FaceQualityRestoreResult 恢复结果。
type FaceQualityRestoreResult struct {
	Restored    int    `json:"restored"`
	RuleVersion string `json:"rule_version"`
}

// ---- 历史重评分运行 DTO ----

// FaceQualityRescoreRunCreateRequest 创建重评分运行请求。
// mode=calibration 由服务端归一化为 apply_mode=shadow；mode=full 仅在 apply_mode=enforce
// 且已存在 completed calibration 时接受。photo_limit>0 限制快照照片数（校准用）。
// mode=full 时 calibration_run_id 必填，指向服务端验证通过的合格校准 run。
// rule_version=face_quality_v3 启用目标框匹配规则版本（independent_v2 管线），
// rule_version=face_quality_v4 在 v3 基础上叠加 YuNet 检测尺度归一化（大脸等比缩小送检、
// 候选框映射回原坐标）。v3/v4 full/enforce 要求引用同版本校准 run；未填默认 face_quality_v2。
// face_ids 非空时为定点校准（仅 calibration+shadow+independent_v2，最多 50 个去重去零、必须存在），
// 是发布前定点验证入口，不做前端批量重跑功能。
type FaceQualityRescoreRunCreateRequest struct {
	Mode             string `json:"mode" binding:"required,oneof=calibration full"`
	PhotoLimit       int    `json:"photo_limit,omitempty"`
	CalibrationRunID *uint  `json:"calibration_run_id,omitempty"`
	// PipelineVersion 证据管线：legacy_v1 / independent_v2。未填默认 independent_v2（本任务主链路）。
	PipelineVersion string `json:"pipeline_version,omitempty"`
	// RuleVersion 规则版本：face_quality_v3（目标框匹配）/ face_quality_v4（尺度归一化）/ face_quality_v2（默认，未填）。
	RuleVersion string `json:"rule_version,omitempty"`
	// FaceIDs 定点校准目标 Face ID 列表（仅 calibration+shadow+independent_v2，最多 50 个）。
	FaceIDs []uint `json:"face_ids,omitempty"`
}

// FaceQualityRescoreRunResponse 单个运行的只读视图。
type FaceQualityRescoreRunResponse struct {
	ID                    uint       `json:"id"`
	Mode                  string     `json:"mode"`
	ApplyMode             string     `json:"apply_mode"`
	Status                string     `json:"status"`
	TargetPhotoCount      int        `json:"target_photo_count"`
	TargetFaceCount       int        `json:"target_face_count"`
	ProcessedPhotoCount   int        `json:"processed_photo_count"`
	ProcessedFaceCount    int        `json:"processed_face_count"`
	AcceptedCount         int        `json:"accepted_count"`
	ReviewRequiredCount   int        `json:"review_required_count"`
	AutoExcludedCount     int        `json:"auto_excluded_count"`
	RetryableCount        int        `json:"retryable_count"`
	SupersededManualCount int        `json:"superseded_manual_count"`
	LastError             string     `json:"last_error,omitempty"`
	StartedAt             *time.Time `json:"started_at,omitempty"`
	CompletedAt           *time.Time `json:"completed_at,omitempty"`
	RuleVersion           string     `json:"rule_version"`
	ModelVersion          string     `json:"model_version"`
	PhotoLimit            int        `json:"photo_limit"`
	RetryOfRunID          *uint      `json:"retry_of_run_id,omitempty"`
	CalibrationRunID      *uint      `json:"calibration_run_id,omitempty"`
	// PipelineVersion 证据管线：legacy_v1 / independent_v2。
	PipelineVersion string `json:"pipeline_version"`
	// TargetScope 目标快照范围语义。
	TargetScope        string    `json:"target_scope"`
	EligibleForEnforce bool      `json:"eligible_for_enforce"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// FaceQualityRescoreRestoreRequest run 级恢复自动排除请求。
type FaceQualityRescoreRestoreRequest struct {
	Limit int `json:"limit,omitempty"`
}

type UpdatePersonCategoryRequest struct {
	Category string `json:"category" binding:"required,oneof=family friend acquaintance stranger"`
}

type UpdatePersonNameRequest struct {
	Name string `json:"name"`
}

type UpdatePersonAvatarRequest struct {
	FaceID uint `json:"face_id" binding:"required"`
}

type MergePeopleRequest struct {
	SourcePersonIDs []uint `json:"source_person_ids" binding:"required,min=1"`
	TargetPersonID  uint   `json:"target_person_id" binding:"required"`
}

// SplitPersonRequest 人物拆分请求。
// SourcePersonID 表示用户发起操作时页面展示的人物归属，用于幂等与归属冲突判定——
// 它必须是当前 face 共同所属的人物，否则视为陈旧页面提交，后端返回 409。
type SplitPersonRequest struct {
	SourcePersonID uint   `json:"source_person_id" binding:"required"`
	FaceIDs        []uint `json:"face_ids" binding:"required,min=1"`
}

type MoveFacesRequest struct {
	FaceIDs        []uint `json:"face_ids" binding:"required,min=1"`
	TargetPersonID uint   `json:"target_person_id" binding:"required"`
}

// FacePersonAssignmentRequest 用于照片详情页对单张人脸执行“改名”。
// 该操作针对的是某张 face 的归属，而非直接修改某个人物整体信息。
//   - TargetPersonID 有值：把该 face 移动到目标人物，忽略 Name/Category，
//     最终分类使用目标人物分类。
//   - TargetPersonID 为空但 Name 命中已有人物：把该 face 移动到命中人物，
//     分类使用命中人物分类。
//   - TargetPersonID 为空且 Name 未命中：拆分当前 face 创建新人物，
//     新人物 name 设置为 Name，category 设置为 Category。
type FacePersonAssignmentRequest struct {
	Name           string `json:"name"`
	Category       string `json:"category" binding:"omitempty,oneof=family friend acquaintance stranger"`
	TargetPersonID uint   `json:"target_person_id"`
}

// FacePersonAssignmentResult 返回人脸归属变更后的结果，供前端刷新照片人物信息。
type FacePersonAssignmentResult struct {
	PhotoID           uint             `json:"photo_id"`
	FaceProcessStatus string           `json:"face_process_status"`
	FaceCount         int              `json:"face_count"`
	TopPersonCategory string           `json:"top_person_category"`
	People            []PersonResponse `json:"people"`
}

// UpdatePeopleVisibilityRequest 批量设置人物隐藏状态。
// Hidden=true 表示从人物管理主列表隐藏，false 表示恢复显示。
// 该操作仅修改 hidden 字段，不触发分类更新、聚类、合并建议重算或照片变更。
type UpdatePeopleVisibilityRequest struct {
	PersonIDs []uint `json:"person_ids" binding:"required,min=1"`
	Hidden    *bool  `json:"hidden" binding:"required"`
}

// ReclusterResult holds the outcome of an automatic re-clustering pass
type ReclusterResult struct {
	Evaluated  int `json:"recluster_evaluated"`
	Reassigned int `json:"recluster_reassigned"`
	Iterations int `json:"recluster_iterations"`
}

// ==================== Auth related DTOs ====================

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"Password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token        string    `json:"token"`
	ExpiresAt    time.Time `json:"expires_at"`
	User         UserInfo  `json:"user"`
	IsFirstLogin bool      `json:"is_first_login"`
}

// UserInfo 用户信息
type UserInfo struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
}

// ChangePasswordRequest 修改密码请求
type ChangePasswordRequest struct {
	OldPassword string `json:"old_Password" binding:"required"`
	NewPassword string `json:"new_Password" binding:"required,min=6"`
	NewUsername string `json:"new_username" binding:"omitempty,min=3,max=32"` // 可选：同时修改用户名
}

// UserInfoResponse 用户信息响应
type UserInfoResponse struct {
	ID           uint   `json:"id"`
	Username     string `json:"username"`
	IsFirstLogin bool   `json:"is_first_login"`
}

// UpdateDeviceEnabledRequest 更新设备可用状态请求
// 注意：布尔值不使用 required binding，因为 false 也是合法值
type UpdateDeviceEnabledRequest struct {
	Enabled bool `json:"enabled"`
}

// TagWithCount 标签及其照片数量
type TagWithCount struct {
	Tag   string `json:"tag" gorm:"column:tag"`
	Count int    `json:"count" gorm:"column:count"`
}

// TagsResponse 标签列表响应（含总数）
type TagsResponse struct {
	Items []TagWithCount `json:"items"`
	Total int64          `json:"total"`
}

// PhotoCountsResponse 照片按状态计数响应
type PhotoCountsResponse struct {
	ActiveCount          int64 `json:"active_count"`
	ExcludedCount        int64 `json:"excluded_count"`
	VisibleActiveCount   int64 `json:"visible_active_count"`
	VisibleExcludedCount int64 `json:"visible_excluded_count"`
}

// BatchUpdateStatusRequest 批量更新照片状态请求
type BatchUpdateStatusRequest struct {
	PhotoIDs []uint `json:"photo_ids" binding:"required,min=1"`
	Status   string `json:"status" binding:"required,oneof=active excluded"`
}

// BatchRotateRequest 批量旋转请求
type BatchRotateRequest struct {
	PhotoIDs  []uint `json:"photo_ids" binding:"required,min=1"`
	Direction string `json:"direction" binding:"required,oneof=left right"`
}

// ==================== Identity Profile operational stats (Task 14) ====================
//
// 以下 DTO 仅用于只读运行状态接口 GET /people/identity-profiles/stats 与
// GET /people/identity-profiles/decisions。所有字段均为聚合计数或脱敏元数据，
// 不含 embedding、图片路径、缩略图路径、人物名称、API key 或原始 SQL 错误。

// IdentityProfileOperationalStatsResponse 是身份画像运行状态的顶层响应。
// legacy 模式仅返回 mode 与零值运行状态，不查询 profile/center/member/ANN/backfill/decision。
type IdentityProfileOperationalStatsResponse struct {
	Mode        string                    `json:"mode"`
	Profiles    IdentityProfileCountStats `json:"profiles"`
	Centers     IdentityCenterStats       `json:"centers"`
	Members     IdentityMemberStats       `json:"members"`
	Backfill    IdentityBackfillStats     `json:"backfill"`
	ANN         IdentityANNStats          `json:"ann"`
	Coordinator IdentityCoordinatorStats  `json:"coordinator"`
	Decisions   IdentityDecisionStats     `json:"decisions"`
}

// IdentityProfileStatusCounts 汇总某个参与资格分组内各状态的画像数量。
type IdentityProfileStatusCounts struct {
	Total    int64 `json:"total"`
	Ready    int64 `json:"ready"`
	Dirty    int64 `json:"dirty"`
	Building int64 `json:"building"`
	Failed   int64 `json:"failed"`
}

// IdentityProfileCountStats 的原有计数字段仅统计仍存在、未隐藏人物的有效画像。
// Hidden/Orphaned 单独保留历史状态，不计入有效待办或 Total。
type IdentityProfileCountStats struct {
	Total    int64 `json:"total"`
	Ready    int64 `json:"ready"`
	Dirty    int64 `json:"dirty"`
	Building int64 `json:"building"`
	Failed   int64 `json:"failed"`

	Hidden   IdentityProfileStatusCounts `json:"hidden"`
	Orphaned IdentityProfileStatusCounts `json:"orphaned"`
}

// IdentityCenterStats 汇总活动 center 数量与每人物分布。
type IdentityCenterStats struct {
	Total             int64   `json:"total"`
	Active            int64   `json:"active"`
	Confirmed         int64   `json:"confirmed"`
	AveragePerProfile float64 `json:"average_per_profile"`
	MaxPerProfile     int     `json:"max_per_profile"`
}

// IdentityMemberStats 汇总活动 generation 的 member 状态分布。
type IdentityMemberStats struct {
	Total     int64 `json:"total"`
	Accepted  int64 `json:"accepted"`
	Candidate int64 `json:"candidate"`
	Excluded  int64 `json:"excluded"`
}

// IdentityBackfillStats 汇总 backfill 进度。
type IdentityBackfillStats struct {
	TotalPeople int64 `json:"total_people"`
	Cursor      uint  `json:"cursor"`
	Completed   bool  `json:"completed"`
}

// IdentityANNStats 汇总身份中心 ANN 缓存的运行快照。读时不触发重建。
type IdentityANNStats struct {
	Ready            bool   `json:"ready"`
	RebuildRequested bool   `json:"rebuild_requested"`
	Generation       uint64 `json:"generation"`

	SnapshotNodes     int `json:"snapshot_nodes"`
	DeltaNodes        int `json:"delta_nodes"`
	DeltaMax          int `json:"delta_max"`
	InvalidNodes      int `json:"invalid_nodes"`
	ActiveGenerations int `json:"active_generations"`

	Unavailable bool `json:"unavailable"`

	// 最近一次完整重建状态。从未构建时为 "never"；成功 "success"；失败 "failed"。
	LastBuildStatus string `json:"last_build_status"`
	// LastBuildError 仅在失败时填充脱敏类别（不含原始错误、SQL、路径或 embedding）。
	LastBuildError      string     `json:"last_build_error,omitempty"`
	LastBuildStartedAt  *time.Time `json:"last_build_started_at,omitempty"`
	LastBuildEndedAt    *time.Time `json:"last_build_ended_at,omitempty"`
	LastBuildDurationMs int64      `json:"last_build_duration_ms"`
	// LastBuildCenters 是最近一次成功构建的 snapshot 中心数（0 表示尚无成功构建）。
	LastBuildCenters int `json:"last_build_centers"`
}

// IdentityDecisionStats 汇总最近 24 小时窗口的决策分布。
type IdentityDecisionStats struct {
	WindowHours           int   `json:"window_hours"`
	Total                 int64 `json:"total"`
	Agree                 int64 `json:"agree"`
	Disagree              int64 `json:"disagree"`
	LegacyMissProfileHit  int64 `json:"legacy_miss_profile_hit"`
	LegacyMissProfileMiss int64 `json:"legacy_miss_profile_miss"`
	ProfileMiss           int64 `json:"profile_miss"`
	ProfileUnavailable    int64 `json:"profile_unavailable"`
	ProfileBlocked        int64 `json:"profile_blocked"`
	RescueApplied         int64 `json:"rescue_applied"`
}

// IdentityCoordinatorStats 汇总身份画像后台构建协调器的运行状态。
// 用于判断瓶颈在 backfill / build / write / ANN rebuild 哪一阶段。
// 不含 person ID、embedding、路径或原始 SQL 错误。
type IdentityCoordinatorStats struct {
	Running bool `json:"running"`

	LastSliceStartedAt *time.Time `json:"last_slice_started_at,omitempty"`
	LastSliceEndedAt   *time.Time `json:"last_slice_ended_at,omitempty"`

	LastDirtySelected int `json:"last_dirty_selected"`
	LastBuiltSuccess  int `json:"last_built_success"`
	LastBuiltFailed   int `json:"last_built_failed"`
	LastSkipped       int `json:"last_skipped"`

	Workers int `json:"workers"`

	LastBuildDurationMs int64 `json:"last_build_duration_ms"`
	MaxBuildDurationMs  int64 `json:"max_build_duration_ms"`
	LastWriteDurationMs int64 `json:"last_write_duration_ms"`

	LastAnnActivated     int    `json:"last_ann_activated"`
	LastAnnRebuild       bool   `json:"last_ann_rebuild"`
	LastAnnRebuildReason string `json:"last_ann_rebuild_reason,omitempty"`
}

// IdentityDecisionResponse 是单条决策遥测的只读响应。
// 明确不返回 ComponentFaceIDs、ComponentHash、DecisionKey、embedding、路径、人物名称。
// CenterIDs 从数据库逗号字符串安全解析（过滤非法/0/重复、升序、最多 32 个）。
type IdentityDecisionResponse struct {
	ID        uint      `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	Mode      string    `json:"mode"`

	ComponentSize             int  `json:"component_size"`
	ComponentFaceIDsTruncated bool `json:"component_face_ids_truncated"`

	LegacyTargetPersonID  *uint    `json:"legacy_target_person_id,omitempty"`
	LegacyScore           *float64 `json:"legacy_score,omitempty"`
	ProfileBestPersonID   *uint    `json:"profile_best_person_id,omitempty"`
	ProfileBestScore      *float64 `json:"profile_best_score,omitempty"`
	ProfileSecondPersonID *uint    `json:"profile_second_person_id,omitempty"`
	ProfileSecondScore    *float64 `json:"profile_second_score,omitempty"`

	Margin              float64 `json:"margin"`
	CenterIDs           []uint  `json:"center_ids"`
	Decision            string  `json:"decision"`
	Reason              string  `json:"reason,omitempty"`
	ElapsedMilliseconds int     `json:"elapsed_milliseconds"`
	AlgorithmVersion    string  `json:"algorithm_version,omitempty"`
	IndexGeneration     int     `json:"index_generation"`
}

// IdentityDecisionListResponse 是 decisions 查询的列表响应。
// 空表返回 items: []，不返回 null。
type IdentityDecisionListResponse struct {
	Items []IdentityDecisionResponse `json:"items"`
	Limit int                        `json:"limit"`
}
