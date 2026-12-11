<template>
  <div class="dashboard">
    <!-- 顶部核心指标（已合并存储明细与展示终端统计） -->
    <el-row :gutter="20" class="stats-row animate-fade-in">
      <el-col :xs="24" :sm="12" :md="6">
        <el-card shadow="hover" class="clickable-card" @click="gotoPhotos">
          <el-statistic title="总照片数" :value="systemStats?.total_photos || 0">
            <template #prefix>
              <el-icon class="photo-icon"><Picture /></el-icon>
            </template>
            <template #suffix>
              <span class="stat-suffix">张</span>
            </template>
          </el-statistic>
          <div class="stat-subtext">点击进入照片管理</div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <el-card shadow="hover" class="clickable-card" @click="router.push('/tasks?tab=ai')">
          <el-statistic title="已分析" :value="systemStats?.analyzed_photos || 0">
            <template #prefix>
              <el-icon class="success-icon"><MagicStick /></el-icon>
            </template>
            <template #suffix>
              <span class="stat-suffix success-text">{{ analysisRate }}%</span>
            </template>
          </el-statistic>
          <div class="stat-subtext">待处理 {{ systemStats?.unanalyzed_photos ?? remainingCount }} 张</div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <el-card shadow="hover" class="clickable-card" @click="router.push('/devices')">
          <el-statistic title="在线展示终端" :value="displayDeviceOnline">
            <template #prefix>
              <el-icon class="warning-icon"><Monitor /></el-icon>
            </template>
            <template #suffix>
              <span class="stat-suffix">/ {{ displayDeviceTotal }}</span>
            </template>
          </el-statistic>
          <div class="stat-subtext">
            全部接入 {{ systemStats?.online_devices || 0 }} / {{ systemStats?.total_devices || 0 }}
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <el-card shadow="hover">
          <el-statistic title="照片库总大小" :value="storageSize">
            <template #prefix>
              <el-icon class="info-icon"><DataLine /></el-icon>
            </template>
          </el-statistic>
          <div class="stat-subtext">数据库 {{ databaseSize }}</div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 全链路后台任务摘要 -->
    <el-row :gutter="16" class="pipeline-row animate-fade-in">
      <el-col :xs="24" :sm="12" :lg="6" v-for="item in pipelineItems" :key="item.key">
        <div class="pipeline-card" @click="router.push(item.to)">
          <div class="pipeline-card-top">
            <span class="pipeline-title">{{ item.title }}</span>
            <el-tag :type="item.tagType" size="small" effect="light" round>{{ item.statusText }}</el-tag>
          </div>
          <div class="pipeline-meta">{{ item.meta }}</div>
        </div>
      </el-col>
    </el-row>

    <!-- AI 分析进度 -->
    <el-row :gutter="20" class="progress-row">
      <el-col :span="24">
        <el-card shadow="never" class="progress-card animate-fade-in animate-delay-1">
          <template #header>
            <SectionHeader :icon="MagicStick" title="AI 分析进度">
              <template #actions>
                <div class="panel-actions">
                  <span class="count-pill">{{ aiProgress?.is_running ? '进行中' : '待机' }}</span>
                  <el-button size="small" plain @click="router.push('/tasks?tab=ai')" class="view-all-btn">
                    任务中心
                    <el-icon><ArrowRight /></el-icon>
                  </el-button>
                  <el-button
                    type="primary"
                    size="small"
                    @click="handleStartAnalysis"
                    :disabled="analyzing"
                    class="action-pill action-pill-primary"
                  >
                    <el-icon v-if="!analyzing"><VideoPlay /></el-icon>
                    {{ analyzing ? '分析中...' : '开始分析' }}
                  </el-button>
                </div>
              </template>
            </SectionHeader>
          </template>

          <div v-if="aiProgress" class="progress-content">
            <div class="progress-overview-panel">
              <div class="progress-hero">
                <div class="progress-hero-top">
                  <span class="progress-status-dot" :class="{ running: aiProgress.is_running }"></span>
                  <span class="progress-status-text">{{ progressStateText }}</span>
                </div>
                <div class="progress-hero-value">{{ progressPercentage }}<span>%</span></div>
                <div class="progress-hero-desc">{{ progressDescription }}</div>
              </div>

              <div class="progress-stats-grid">
                <div class="progress-stat-card">
                  <span class="progress-stat-card-label">总任务</span>
                  <strong class="progress-stat-card-value">{{ aiProgress.total }}</strong>
                </div>
                <div class="progress-stat-card">
                  <span class="progress-stat-card-label">已完成</span>
                  <strong class="progress-stat-card-value success">{{ aiProgress.completed }}</strong>
                </div>
                <div class="progress-stat-card">
                  <span class="progress-stat-card-label">待处理</span>
                  <strong class="progress-stat-card-value">{{ remainingCount }}</strong>
                </div>
                <div class="progress-stat-card" :class="{ warning: aiProgress.failed > 0 }">
                  <span class="progress-stat-card-label">失败</span>
                  <strong class="progress-stat-card-value danger">{{ aiProgress.failed }}</strong>
                </div>
              </div>
            </div>

            <div class="progress-track-panel">
              <div class="modern-progress">
                <div class="modern-progress-bar" :style="{ width: progressPercentage + '%' }"></div>
              </div>

              <div class="progress-info">
                <div class="progress-stat">
                  <span class="progress-label">当前照片</span>
                  <span class="progress-value compact">{{ currentPhotoText }}</span>
                </div>
                <div class="progress-stat">
                  <span class="progress-label">运行模式</span>
                  <span class="progress-value compact">{{ progressModeText }}</span>
                </div>
                <div class="progress-stat">
                  <span class="progress-label">开始时间</span>
                  <span class="progress-value compact">{{ startedAtText }}</span>
                </div>
                <div class="progress-stat">
                  <span class="progress-label">当前状态</span>
                  <span class="progress-value compact">{{ progressStatusText }}</span>
                </div>
              </div>
            </div>

            <div class="progress-meta-row" v-if="aiProgress.current_message">
              <span class="progress-meta-label">运行消息</span>
              <span class="progress-meta-text">{{ aiProgress.current_message }}</span>
            </div>
          </div>

          <el-empty v-else description="暂无分析任务" :image-size="80">
            <el-button type="primary" size="small" @click="handleStartAnalysis" class="action-pill action-pill-primary">
              <el-icon><VideoPlay /></el-icon>
              开始分析
            </el-button>
          </el-empty>
        </el-card>
      </el-col>
    </el-row>

    <!-- 最近照片 -->
    <el-row :gutter="20" class="photos-row">
      <el-col :span="24">
        <el-card shadow="never" class="photos-card animate-fade-in animate-delay-2">
          <template #header>
            <SectionHeader :icon="Picture" title="最近照片">
              <template #actions>
                <div class="photos-title-actions">
                  <span class="count-pill">共 {{ recentPhotos.length }} 张</span>
                  <el-button size="small" plain @click="gotoPhotos" class="view-all-btn">
                    查看全部
                    <el-icon><ArrowRight /></el-icon>
                  </el-button>
                </div>
              </template>
            </SectionHeader>
          </template>

          <div v-if="recentPhotos.length" class="recent-photos-grid">
            <div
              v-for="(photo, index) in recentPhotos"
              :key="photo.id"
              class="recent-photo-card animate-scale-in"
              :style="{ animationDelay: `${index * 30}ms` }"
              @click="gotoPhotoDetail(photo.id)"
            >
              <div class="recent-photo-cover">
                <el-image
                  :src="getPhotoThumbnailUrl(photo.id, photo.updated_at)"
                  :preview-src-list="[]"
                  fit="cover"
                  class="recent-photo-image"
                  loading="lazy"
                />
                <div v-if="photo.ai_analyzed && photo.overall_score !== undefined" class="recent-photo-badge score">
                  <el-icon><Star /></el-icon>
                  {{ photo.overall_score.toFixed(1) }}
                </div>

                <div class="recent-photo-status-icons">
                  <span class="recent-photo-status-icon" :class="photo.ai_analyzed ? 'is-ready' : 'is-idle'" title="AI 分析状态">
                    <el-icon><MagicStick /></el-icon>
                  </span>
                  <span class="recent-photo-status-icon" :class="photo.thumbnail_status === 'ready' ? 'is-ready' : 'is-idle'" title="缩略图状态">
                    <el-icon><Files /></el-icon>
                  </span>
                  <span class="recent-photo-status-icon" :class="photo.location ? 'is-ready' : 'is-idle'" :title="hasValidGPS(photo) ? 'GPS 位置状态' : '无 GPS 信息'">
                    <el-icon><Location /></el-icon>
                  </span>
                </div>
              </div>
            </div>
          </div>

          <el-empty v-else description="暂无照片" :image-size="100">
            <el-button type="primary" @click="handleScan">
              <el-icon><FolderOpened /></el-icon>
              扫描照片
            </el-button>
          </el-empty>
        </el-card>
      </el-col>
    </el-row>

    <!-- 系统运行环境（合并自原系统管理页） -->
    <el-row :gutter="20" class="runtime-row">
      <el-col :span="24">
        <el-card shadow="never" class="runtime-card animate-fade-in">
          <template #header>
            <SectionHeader :icon="Platform" title="系统运行环境">
              <template #actions>
                <div class="runtime-header-actions">
                  <el-tag :type="systemHealth?.status === 'healthy' ? 'success' : 'danger'" size="small" effect="dark">
                    {{ systemHealth?.status === 'healthy' ? 'HEALTHY · 运行正常' : '异常' }}
                  </el-tag>
                  <span class="runtime-check-time">最后检查: {{ formatFullDateTime(systemHealth?.timestamp) }}</span>
                </div>
              </template>
            </SectionHeader>
          </template>

          <div class="runtime-env-grid">
            <div class="runtime-env-item">
              <span class="runtime-env-label">系统版本</span>
              <strong class="runtime-env-value">{{ systemHealth?.version || '-' }}</strong>
            </div>
            <div class="runtime-env-item">
              <span class="runtime-env-label">Go 版本</span>
              <strong class="runtime-env-value">{{ systemStats?.go_version || '-' }}</strong>
            </div>
            <div class="runtime-env-item">
              <span class="runtime-env-label">运行时长</span>
              <strong class="runtime-env-value">{{ formatDuration(systemStats?.uptime) }}</strong>
            </div>
            <div class="runtime-env-item">
              <span class="runtime-env-label">数据库大小</span>
              <strong class="runtime-env-value">{{ databaseSize }}</strong>
            </div>
            <div class="runtime-env-item">
              <span class="runtime-env-label">数据库更新</span>
              <strong class="runtime-env-value">{{ formatFullDateTime(systemStats?.database_updated_at) }}</strong>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { hasValidGPS } from '@/utils/gps'
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'
import duration from 'dayjs/plugin/duration'
import {
  ArrowRight,
  DataLine,
  Files,
  FolderOpened,
  Location,
  MagicStick,
  Monitor,
  Picture,
  Platform,
  Star,
  VideoPlay,
} from '@element-plus/icons-vue'
import { useSystemStore } from '@/stores/system'
import { photoApi } from '@/api/photo'
import { aiApi } from '@/api/ai'
import { thumbnailApi } from '@/api/thumbnail'
import { geocodeApi } from '@/api/geocode'
import { peopleApi } from '@/api/people'
import { deviceApi } from '@/api/device'
import type { Photo } from '@/types/photo'
import type { AIAnalyzeProgress } from '@/types/ai'
import type { ThumbnailStats, ThumbnailTask } from '@/types/thumbnail'
import type { GeocodeStats, GeocodeTask } from '@/types/geocode'
import type { PeopleStats, PeopleTask } from '@/types/people'
import type { Device } from '@/types/device'
import SectionHeader from '@/components/SectionHeader.vue'

dayjs.extend(duration)

const router = useRouter()
const systemStore = useSystemStore()

const recentPhotos = ref<Photo[]>([])
const aiProgress = ref<AIAnalyzeProgress | null>(null)
const analyzing = ref(false)
const devices = ref<Device[]>([])
const devicesLoaded = ref(false)
const scanTaskRunning = ref(false)
const thumbnailTask = ref<ThumbnailTask | null>(null)
const thumbnailStats = ref<ThumbnailStats | null>(null)
const geocodeTask = ref<GeocodeTask | null>(null)
const geocodeStats = ref<GeocodeStats | null>(null)
const peopleTask = ref<PeopleTask | null>(null)
const peopleStats = ref<PeopleStats | null>(null)
const pendingMergeSuggestions = ref(0)

const systemStats = computed(() => systemStore.stats)
const systemHealth = computed(() => systemStore.health)

const DISPLAY_DEVICE_TYPES = new Set(['embedded', 'mobile', 'web'])
const displayDevices = computed(() => devices.value.filter(d => DISPLAY_DEVICE_TYPES.has(d.device_type || 'embedded')))
const displayDeviceTotal = computed(() =>
  devicesLoaded.value ? displayDevices.value.length : (systemStats.value?.total_devices || 0)
)
const displayDeviceOnline = computed(() =>
  devicesLoaded.value
    ? displayDevices.value.filter(d => d.online).length
    : (systemStats.value?.online_devices || 0)
)

const analysisRate = computed(() => {
  if (!systemStats.value?.total_photos) return 0
  return Math.round((systemStats.value.analyzed_photos / systemStats.value.total_photos) * 100)
})

const formatBytes = (size?: number) => {
  if (!size) return '-'
  if (size < 1024) return `${size} B`
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(2)} KB`
  if (size < 1024 * 1024 * 1024) return `${(size / 1024 / 1024).toFixed(2)} MB`
  return `${(size / 1024 / 1024 / 1024).toFixed(2)} GB`
}

const storageSize = computed(() => formatBytes(systemStats.value?.storage_size || 0))
const databaseSize = computed(() => formatBytes(systemStats.value?.database_size))

const formatDuration = (seconds?: number) => {
  if (!seconds) return '-'
  const d = dayjs.duration(seconds, 'seconds')
  const days = Math.floor(d.asDays())
  const hours = d.hours()
  const minutes = d.minutes()
  if (days > 0) return `${days} 天 ${hours} 小时`
  if (hours > 0) return `${hours} 小时 ${minutes} 分钟`
  return `${minutes} 分钟`
}

const formatFullDateTime = (time?: string | number) => {
  if (!time) return '-'
  return dayjs(time).format('YYYY-MM-DD HH:mm:ss')
}

const pipelineItems = computed(() => {
  const thumbRunning = thumbnailTask.value?.status === 'running' || thumbnailTask.value?.status === 'stopping'
  const thumbPending = (thumbnailStats.value?.pending || 0) + (thumbnailStats.value?.queued || 0) + (thumbnailStats.value?.processing || 0)
  const geoRunning = geocodeTask.value?.status === 'running' || geocodeTask.value?.status === 'stopping'
  const geoPending = (geocodeStats.value?.pending || 0) + (geocodeStats.value?.queued || 0) + (geocodeStats.value?.processing || 0)
  const peopleRunning = peopleTask.value?.status === 'running' || peopleTask.value?.status === 'stopping'
  const peoplePending = (peopleStats.value?.pending_photos || 0) + (peopleStats.value?.pending_faces_total || 0)

  return [
    {
      key: 'scan',
      title: '照片扫描',
      to: '/photos?tab=paths',
      statusText: scanTaskRunning.value ? '运行中' : '空闲',
      tagType: (scanTaskRunning.value ? 'warning' : 'info') as 'warning' | 'info' | 'success',
      meta: scanTaskRunning.value ? '正在扫描路径文件' : '查看扫描路径与自动扫描配置',
    },
    {
      key: 'thumbnails',
      title: '缩略图生成',
      to: '/tasks?tab=thumbnails',
      statusText: thumbRunning ? '运行中' : '未运行',
      tagType: (thumbRunning ? 'warning' : 'info') as 'warning' | 'info' | 'success',
      meta: thumbnailStats.value
        ? `已完成 ${thumbnailStats.value.completed} · 待处理 ${thumbPending}`
        : '点击查看缩略图队列',
    },
    {
      key: 'geocode',
      title: 'GPS 位置解析',
      to: '/tasks?tab=geocode',
      statusText: geoRunning ? '运行中' : '未运行',
      tagType: (geoRunning ? 'warning' : 'info') as 'warning' | 'info' | 'success',
      meta: geocodeStats.value
        ? `已完成 ${geocodeStats.value.completed} · 待处理 ${geoPending}`
        : '点击查看 GPS 队列',
    },
    {
      key: 'people',
      title: '人物识别',
      to: '/tasks?tab=people',
      statusText: peopleRunning ? '运行中' : '未运行',
      tagType: (peopleRunning ? 'warning' : pendingMergeSuggestions.value > 0 ? 'success' : 'info') as 'warning' | 'info' | 'success',
      meta: peopleStats.value
        ? `待处理 ${peoplePending} · 待审核合并 ${pendingMergeSuggestions.value}`
        : '点击查看人物 Worker 状态',
    },
  ]
})

const progressPercentage = computed(() => {
  if (!aiProgress.value?.total) return 0
  return Math.round((aiProgress.value.completed / aiProgress.value.total) * 100)
})

const remainingCount = computed(() => {
  if (!aiProgress.value) return 0
  return Math.max(aiProgress.value.total - aiProgress.value.completed - aiProgress.value.failed, 0)
})

const progressModeText = computed(() => {
  switch (aiProgress.value?.mode) {
    case 'batch':
      return '批量分析'
    case 'background':
      return '后台分析'
    default:
      return aiProgress.value?.mode || '未指定'
  }
})

const progressStatusText = computed(() => {
  switch (aiProgress.value?.status) {
    case 'running':
      return '运行中'
    case 'completed':
      return '已完成'
    case 'failed':
      return '失败'
    case 'pending':
      return '排队中'
    default:
      return aiProgress.value?.is_running ? '处理中' : '待机'
  }
})

const progressStateText = computed(() => {
  if (!aiProgress.value) return '待机'
  if (aiProgress.value.is_running) return '分析进行中'
  if (aiProgress.value.total === 0) return '暂无待处理任务'
  if (remainingCount.value === 0) return aiProgress.value.failed > 0 ? '任务已结束' : '任务已完成'
  return '等待开始'
})

const progressDescription = computed(() => {
  if (!aiProgress.value) return '当前没有运行中的分析任务'
  if (aiProgress.value.current_message) return aiProgress.value.current_message
  if (aiProgress.value.is_running) {
    return `已完成 ${aiProgress.value.completed} 张，剩余 ${remainingCount.value} 张待处理`
  }
  if (aiProgress.value.total === 0) return '当前没有待分析照片'
  if (aiProgress.value.failed > 0) return `本轮任务已停止，失败 ${aiProgress.value.failed} 张`
  return '当前批量分析任务已经完成'
})

const currentPhotoText = computed(() => {
  if (!aiProgress.value?.current_photo_id) return '—'
  return `#${aiProgress.value.current_photo_id}`
})

const startedAtText = computed(() => formatDateTime(aiProgress.value?.started_at))

const getPhotoThumbnailUrl = (photoId: number, version?: string) => {
  const baseUrl = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1'
  const params = new URLSearchParams()
  if (version) params.set('v', version)
  const query = params.toString()
  return `${baseUrl}/photos/${photoId}/thumbnail${query ? `?${query}` : ''}`
}

const formatDateTime = (dateStr?: string) => {
  if (!dateStr) return '—'
  try {
    const date = new Date(dateStr)
    return date.toLocaleString('zh-CN', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
    })
  } catch {
    return '—'
  }
}

const loadRecentPhotos = async () => {
  try {
    const res = await photoApi.getList({ page: 1, page_size: 12, no_total: true })
    recentPhotos.value = res.data?.data?.items || []
  } catch (error) {
    console.error('Failed to load recent photos:', error)
  }
}

const loadAIProgress = async () => {
  try {
    const res = await aiApi.getProgress({ lite: true })
    aiProgress.value = res.data?.data || null
    analyzing.value = Boolean(aiProgress.value?.is_running)
  } catch (error: any) {
    if (error?.response?.status === 503) {
      aiProgress.value = null
      analyzing.value = false
    } else {
      console.error('Failed to load AI progress:', error)
    }
  }
}

const loadPipelineAndDevices = async () => {
  const results = await Promise.allSettled([
    deviceApi.getList({ page: 1, page_size: 100 }),
    photoApi.getScanTask(),
    thumbnailApi.getTask(),
    thumbnailApi.getStats(),
    geocodeApi.getTask(),
    geocodeApi.getStats(),
    peopleApi.getTask(),
    peopleApi.getStats(),
    peopleApi.getMergeSuggestionStats(),
  ])

  const [devRes, scanRes, thumbTaskRes, thumbStatsRes, geoTaskRes, geoStatsRes, pplTaskRes, pplStatsRes, mergeStatsRes] = results

  if (devRes.status === 'fulfilled') {
    devices.value = devRes.value.data?.data?.items || []
    devicesLoaded.value = true
  }
  if (scanRes.status === 'fulfilled') {
    scanTaskRunning.value = Boolean(scanRes.value.data?.data?.is_running)
  }
  if (thumbTaskRes.status === 'fulfilled') {
    thumbnailTask.value = thumbTaskRes.value.data?.data || null
  }
  if (thumbStatsRes.status === 'fulfilled') {
    thumbnailStats.value = thumbStatsRes.value.data?.data || null
  }
  if (geoTaskRes.status === 'fulfilled') {
    geocodeTask.value = geoTaskRes.value.data?.data || null
  }
  if (geoStatsRes.status === 'fulfilled') {
    geocodeStats.value = geoStatsRes.value.data?.data || null
  }
  if (pplTaskRes.status === 'fulfilled') {
    peopleTask.value = pplTaskRes.value.data?.data || null
  }
  if (pplStatsRes.status === 'fulfilled') {
    peopleStats.value = pplStatsRes.value.data?.data || null
  }
  if (mergeStatsRes.status === 'fulfilled') {
    pendingMergeSuggestions.value = mergeStatsRes.value.data?.data?.pending || 0
  }
}

const activeTimers: number[] = []
onBeforeUnmount(() => {
  activeTimers.forEach(id => clearInterval(id))
  activeTimers.length = 0
})

const handleStartAnalysis = async () => {
  try {
    analyzing.value = true
    await aiApi.startBackground()
    await loadAIProgress()
    ElMessage.success('后台分析已启动')

    const timer = window.setInterval(async () => {
      await loadAIProgress()
      if (!aiProgress.value?.is_running) {
        clearInterval(timer)
        activeTimers.splice(activeTimers.indexOf(timer), 1)
        analyzing.value = false
        await systemStore.fetchStats()
        ElMessage.success('后台分析已停止')
      }
    }, 2000)
    activeTimers.push(timer)
  } catch (error: any) {
    analyzing.value = false
    ElMessage.error(error.message || '启动后台分析失败')
  }
}

const handleScan = async () => {
  try {
    await photoApi.startScan()
    ElMessage.success('扫描任务已启动，正在后台处理')

    const timer = window.setInterval(async () => {
      try {
        const res = await photoApi.getScanTask()
        const { task, is_running } = res.data?.data || {}
        scanTaskRunning.value = Boolean(is_running)
        if (!task || !is_running) {
          clearInterval(timer)
          activeTimers.splice(activeTimers.indexOf(timer), 1)
          await loadRecentPhotos()
          await systemStore.fetchStats()
          ElMessage.success('扫描任务已完成')
        }
      } catch {
        clearInterval(timer)
        activeTimers.splice(activeTimers.indexOf(timer), 1)
      }
    }, 2000)
    activeTimers.push(timer)
  } catch (error: any) {
    ElMessage.error(error.message || '启动扫描任务失败')
  }
}

const gotoPhotos = () => router.push('/photos')
const gotoPhotoDetail = (photoId: number) => router.push(`/photos/${photoId}`)

onMounted(() => {
  Promise.all([
    systemStore.fetchHealth(),
    systemStore.fetchStats(),
    loadRecentPhotos(),
    loadAIProgress(),
    loadPipelineAndDevices(),
  ])
})
</script>

<style scoped>
.dashboard {
  padding: var(--spacing-xl);
  background: var(--color-bg-primary);
  min-height: 100vh;
}

.stats-row,
.pipeline-row,
.progress-row,
.photos-row {
  margin-bottom: var(--spacing-xl);
}

.clickable-card {
  cursor: pointer;
}

.stat-subtext {
  margin-top: 8px;
  font-size: 12px;
  color: var(--color-text-tertiary);
}

.pipeline-card {
  padding: 16px 18px;
  border-radius: 16px;
  border: 1px solid var(--color-border);
  background: #fff;
  cursor: pointer;
  transition: transform var(--transition-fast), border-color var(--transition-fast), box-shadow var(--transition-fast);
  margin-bottom: 12px;
}

.pipeline-card:hover {
  transform: translateY(-2px);
  border-color: var(--color-primary);
  box-shadow: var(--shadow-sm);
}

.pipeline-card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 8px;
}

.pipeline-title {
  font-size: 14px;
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
}

.pipeline-meta {
  font-size: 12px;
  color: var(--color-text-secondary);
}

.photo-icon {
  color: var(--color-primary);
}

.success-icon {
  color: var(--color-success);
}

.warning-icon {
  color: var(--color-warning);
}

.info-icon {
  color: var(--color-info);
}

.stat-suffix {
  font-size: var(--font-size-sm);
  color: var(--color-text-tertiary);
}

.success-text {
  color: var(--color-success);
  font-weight: var(--font-weight-semibold);
}

.progress-card,
.photos-card,
.runtime-card {
  border-radius: 24px;
  border: 1px solid var(--color-border);
  overflow: hidden;
}

.progress-card :deep(.el-card__header),
.photos-card :deep(.el-card__header),
.runtime-card :deep(.el-card__header) {
  padding: 20px 28px;
  border-bottom: 1px solid var(--color-border);
}

.progress-card :deep(.el-card__body),
.photos-card :deep(.el-card__body),
.runtime-card :deep(.el-card__body) {
  padding: 24px 28px;
}

.runtime-header-actions {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.runtime-check-time {
  font-size: 12px;
  color: var(--color-text-tertiary);
}

.runtime-env-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(170px, 1fr));
  gap: 14px;
}

.runtime-env-item {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 14px 16px;
  border-radius: 14px;
  background: var(--color-bg-secondary);
}

.runtime-env-label {
  font-size: 12px;
  color: var(--color-text-tertiary);
}

.runtime-env-value {
  font-size: 15px;
  color: var(--color-text-primary);
}

.panel-actions,
.photos-title-actions {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.count-pill {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 32px;
  padding: 0 12px;
  border-radius: 999px;
  border: 1px solid #d9d9d9;
  background: #fff;
  color: var(--color-text-secondary);
  font-size: 13px;
  font-weight: var(--font-weight-medium);
}

.action-pill {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 32px;
  padding-inline: 16px;
  border-radius: 999px;
  font-weight: var(--font-weight-semibold);
}

.action-pill-primary {
  background: var(--color-primary);
  border-color: var(--color-primary);
}

.view-all-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  height: 32px;
  padding-inline: 14px;
  border-radius: 999px;
  border-color: var(--color-border);
  color: var(--color-text-secondary);
  background: #fff;
  font-weight: var(--font-weight-medium);
}

.view-all-btn:hover {
  border-color: var(--color-primary);
  color: var(--color-primary);
  background: #fff;
}

.progress-content {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.progress-overview-panel {
  display: grid;
  grid-template-columns: minmax(240px, 320px) 1fr;
  gap: 20px;
  padding: 24px;
  background: linear-gradient(180deg, #f9fbfd 0%, #f5f7fa 100%);
  border: 1px solid var(--color-border);
  border-radius: 20px;
}

.progress-hero {
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 8px 4px;
}

.progress-hero-top {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 10px;
}

.progress-status-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: #cfd8dc;
}

.progress-status-dot.running {
  background: #52c41a;
  box-shadow: 0 0 0 6px rgba(82, 196, 26, 0.12);
}

.progress-status-text {
  font-size: 14px;
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
}

.progress-hero-value {
  font-size: 52px;
  line-height: 1;
  font-weight: 700;
  color: var(--color-text-primary);
}

.progress-hero-value span {
  margin-left: 4px;
  font-size: 22px;
  color: var(--color-text-secondary);
}

.progress-hero-desc {
  margin-top: 12px;
  color: var(--color-text-secondary);
  font-size: 14px;
  line-height: 1.7;
}

.progress-stats-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.progress-stat-card {
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 8px;
  min-height: 112px;
  padding: 18px 20px;
  background: #fff;
  border: 1px solid var(--color-border);
  border-radius: 18px;
}

.progress-stat-card.warning {
  border-color: #ffd591;
  background: #fffaf2;
}

.progress-stat-card-label {
  color: var(--color-text-secondary);
  font-size: 13px;
}

.progress-stat-card-value {
  color: var(--color-text-primary);
  font-size: 32px;
  line-height: 1;
}

.progress-stat-card-value.success {
  color: #0d8a4f;
}

.progress-stat-card-value.danger {
  color: #cf1322;
}

.progress-track-panel {
  padding: 22px 24px;
  border-radius: 20px;
  border: 1px solid var(--color-border);
  background: #fff;
}

.modern-progress {
  height: 12px;
  margin-bottom: 20px;
  background: #eef2f6;
  border-radius: 999px;
  overflow: hidden;
}

.modern-progress-bar {
  height: 100%;
  border-radius: 999px;
  background: linear-gradient(90deg, #33c18d 0%, #20b2aa 100%);
  transition: width var(--transition-slow);
}

.progress-info {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 16px;
}

.progress-stat {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 16px 18px;
  border-radius: 16px;
  background: var(--color-bg-secondary);
}

.progress-label {
  font-size: 12px;
  color: var(--color-text-tertiary);
  font-weight: var(--font-weight-medium);
}

.progress-value {
  color: var(--color-text-primary);
  font-size: 20px;
  font-weight: var(--font-weight-semibold);
}

.progress-value.compact {
  font-size: 15px;
  line-height: 1.5;
}

.progress-meta-row {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 16px 18px;
  background: #f8fafc;
  border: 1px dashed #d9e2ec;
  border-radius: 16px;
}

.progress-meta-label {
  flex-shrink: 0;
  color: var(--color-text-secondary);
  font-size: 13px;
  font-weight: var(--font-weight-semibold);
}

.progress-meta-text {
  color: var(--color-text-primary);
  font-size: 14px;
  line-height: 1.6;
}

.recent-photos-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(210px, 1fr));
  gap: 18px;
}

.recent-photo-card {
  overflow: hidden;
  border-radius: 18px;
  border: 1px solid var(--color-border);
  background: #fff;
  cursor: pointer;
  transition: transform var(--transition-fast), box-shadow var(--transition-fast), border-color var(--transition-fast);
}

.recent-photo-card:hover {
  transform: translateY(-2px);
  border-color: rgba(0, 184, 148, 0.28);
  box-shadow: 0 12px 28px rgba(15, 23, 42, 0.08);
}

.recent-photo-cover {
  position: relative;
  aspect-ratio: 4 / 3;
  background: var(--color-bg-secondary);
}

.recent-photo-image {
  display: block;
  width: 100%;
  height: 100%;
}

.recent-photo-image :deep(.el-image__inner) {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.recent-photo-badge {
  position: absolute;
  top: 12px;
  right: 12px;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 6px 10px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: var(--font-weight-semibold);
  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.12);
}

.recent-photo-badge.score {
  background: rgba(19, 194, 194, 0.94);
  color: #fff;
}

.recent-photo-status-icons {
  position: absolute;
  left: 10px;
  bottom: 10px;
  display: flex;
  align-items: center;
  gap: 6px;
  z-index: 3;
  pointer-events: none;
}

.recent-photo-status-icon {
  width: 18px;
  height: 18px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 999px;
  background: rgba(80, 80, 80, 0.72);
  color: rgba(255, 255, 255, 0.82);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.16);
  backdrop-filter: blur(8px);
}

.recent-photo-status-icon.is-ready {
  background: rgba(103, 194, 58, 0.92);
  color: #fff;
}

.recent-photo-status-icon :deep(.el-icon) {
  font-size: 10px;
}

@media (max-width: 1200px) {
  .progress-overview-panel {
    grid-template-columns: 1fr;
  }

  .progress-info {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 768px) {
  .dashboard {
    padding: var(--spacing-lg);
  }

  .progress-card :deep(.el-card__header),
  .photos-card :deep(.el-card__header),
  .runtime-card :deep(.el-card__header),
  .progress-card :deep(.el-card__body),
  .photos-card :deep(.el-card__body),
  .runtime-card :deep(.el-card__body) {
    padding: 20px;
  }

  .progress-stats-grid,
  .progress-info,
  .recent-photos-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 480px) {
  .dashboard {
    padding: var(--spacing-md);
  }

  .panel-actions,
  .photos-title-actions {
    align-items: stretch;
  }
}
</style>
