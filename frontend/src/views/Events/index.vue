<template>
  <div class="events-page">
    <!-- 顶部控制与筛选栏（含事件聚类操作与列表筛选排序） -->
    <el-card shadow="never" class="events-toolbar-card">
      <template #header>
        <SectionHeader :icon="Collection" :title="`事件浏览（共 ${total} 个事件）`">
          <template #actions>
            <div class="clustering-actions">
              <template v-if="clusteringTask">
                <el-tag :type="clusteringStatusType" effect="plain">{{ clusteringStatusText }}</el-tag>
                <span v-if="clusteringTask.progress" class="clustering-progress-text">
                  {{ clusteringTask.progress.processed_photos }}/{{ clusteringTask.progress.total_photos }} 照片 ·
                  {{ clusteringTask.progress.events_created }} 新建 / {{ clusteringTask.progress.events_updated }} 更新
                </span>
                <el-button
                  v-if="clusteringTask.status === 'running'"
                  size="small"
                  type="danger"
                  text
                  @click="handleStopClustering"
                >
                  停止
                </el-button>
              </template>
              <el-button size="small" :loading="clusteringLoading" @click="handleStartClustering('incremental')">
                增量聚类
              </el-button>
              <el-button size="small" type="danger" plain :loading="clusteringLoading" @click="handleStartClustering('rebuild')">
                全量重建
              </el-button>
            </div>
          </template>
        </SectionHeader>
      </template>

      <div class="events-filter-bar">
        <el-input
          v-model="filters.search"
          clearable
          placeholder="搜索地点、主标签、主分类..."
          class="event-search-input"
          @keyup.enter="handleFilterApply"
          @clear="handleFilterApply"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>

        <el-select
          v-model="filters.category"
          clearable
          placeholder="全部分类"
          class="event-filter-select"
          @change="handleFilterApply"
        >
          <el-option v-for="cat in categories" :key="cat" :label="cat" :value="cat" />
        </el-select>

        <el-select
          v-model="filters.sort_by"
          class="event-filter-select"
          @change="handleFilterApply"
        >
          <el-option label="按时间倒序" value="start_time" />
          <el-option label="按事件评分" value="event_score" />
          <el-option label="按照片数量" value="photo_count" />
          <el-option label="按展示次数" value="display_count" />
        </el-select>

        <el-checkbox v-model="filters.scored_only" @change="handleFilterApply">
          仅看有评分事件
        </el-checkbox>

        <el-button type="primary" size="small" @click="handleFilterApply">搜索</el-button>
        <el-button v-if="hasActiveFilters" size="small" plain @click="resetFilters">重置</el-button>
      </div>
    </el-card>

    <div v-if="loading" v-loading="true" class="loading-placeholder" />

    <template v-else-if="events.length > 0">
      <div class="event-grid">
        <div
          v-for="event in events"
          :key="event.id"
          class="event-card"
          @click="router.push(`/events/${event.id}`)"
        >
          <div class="event-cover">
            <el-image
              v-if="event.cover_photo_id"
              :src="getThumbnailUrl(event.cover_photo_id)"
              fit="cover"
              class="cover-img"
            >
              <template #error>
                <div class="cover-placeholder">
                  <el-icon :size="32"><Picture /></el-icon>
                </div>
              </template>
            </el-image>
            <div v-else class="cover-placeholder">
              <el-icon :size="32"><Picture /></el-icon>
            </div>
            <div class="event-photo-count">
              <el-icon><PictureFilled /></el-icon>
              {{ event.photo_count }}
            </div>
          </div>
          <div class="event-info">
            <div class="event-date">{{ formatDateRange(event.start_time, event.end_time) }}</div>
            <div v-if="event.location" class="event-location">
              <el-icon :size="12"><Location /></el-icon>
              {{ event.location }}
            </div>
            <div class="event-tags">
              <el-tag v-if="event.primary_category" size="small" type="info">{{ event.primary_category }}</el-tag>
              <el-tag v-if="event.primary_tag" size="small">{{ event.primary_tag }}</el-tag>
            </div>
            <div class="event-meta">
              <span class="event-score" :title="`事件评分 ${event.event_score.toFixed(1)}`">
                <el-icon :size="12"><Star /></el-icon>
                {{ event.event_score.toFixed(1) }}
              </span>
              <span v-if="event.display_count > 0" class="event-display-count">
                已展示 {{ event.display_count }} 次
              </span>
            </div>
          </div>
        </div>
      </div>

      <div class="pagination-wrapper">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          :page-sizes="[20, 40, 60]"
          layout="total, sizes, prev, pager, next"
          @current-change="fetchEvents"
          @size-change="handleSizeChange"
        />
      </div>
    </template>

    <el-empty v-else :description="hasActiveFilters ? '没有符合筛选条件的事件' : '暂无事件数据，请先运行事件聚类'">
      <el-button v-if="hasActiveFilters" @click="resetFilters">清除筛选条件</el-button>
      <el-button v-else type="primary" :loading="clusteringLoading" @click="handleStartClustering('incremental')">
        运行增量聚类
      </el-button>
    </el-empty>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Collection, Location, Picture, PictureFilled, Search, Star } from '@element-plus/icons-vue'
import SectionHeader from '@/components/SectionHeader.vue'
import { eventApi } from '@/api/event'
import { photoApi } from '@/api/photo'
import http from '@/utils/request'
import type { ApiResponse } from '@/types/api'
import type { Event } from '@/types/event'

interface ClusteringProgress {
  phase: string
  total_photos: number
  processed_photos: number
  events_created: number
  events_updated: number
}

interface ClusteringTask {
  id: string
  type: string
  status: string
  progress?: ClusteringProgress
  error_message?: string
  started_at: string
  completed_at?: string
}

const route = useRoute()
const router = useRouter()

const events = ref<Event[]>([])
const loading = ref(false)
const page = ref(Number(route.query.page) || 1)
const pageSize = ref(Number(route.query.pageSize) || 20)
const total = ref(0)
const categories = ref<string[]>([])

const filters = reactive({
  search: typeof route.query.search === 'string' ? route.query.search : '',
  category: typeof route.query.category === 'string' ? route.query.category : '',
  sort_by: typeof route.query.sort_by === 'string' ? route.query.sort_by : 'start_time',
  scored_only: route.query.scored_only === 'true' || route.query.scored_only === '1',
})

const hasActiveFilters = computed(() =>
  Boolean(filters.search.trim() || filters.category || filters.scored_only || filters.sort_by !== 'start_time')
)

const syncQuery = () => {
  const query: Record<string, string> = {
    page: String(page.value),
    pageSize: String(pageSize.value),
  }
  if (filters.search.trim()) query.search = filters.search.trim()
  if (filters.category) query.category = filters.category
  if (filters.scored_only) query.scored_only = 'true'
  if (filters.sort_by && filters.sort_by !== 'start_time') query.sort_by = filters.sort_by
  router.replace({ query })
}

const fetchEvents = async () => {
  loading.value = true
  syncQuery()
  try {
    const { data: res } = await eventApi.getList(page.value, pageSize.value, {
      search: filters.search,
      category: filters.category,
      scored_only: filters.scored_only,
      sort_by: filters.sort_by,
    })
    if (res.success && res.data) {
      events.value = res.data.items || []
      total.value = res.data.total
    }
  } catch {
    ElMessage.error('获取事件列表失败')
  } finally {
    loading.value = false
  }
}

const handleFilterApply = () => {
  page.value = 1
  void fetchEvents()
}

const handleSizeChange = () => {
  page.value = 1
  void fetchEvents()
}

const resetFilters = () => {
  filters.search = ''
  filters.category = ''
  filters.sort_by = 'start_time'
  filters.scored_only = false
  page.value = 1
  void fetchEvents()
}

const loadCategories = async () => {
  try {
    const res = await photoApi.getCategories()
    if (Array.isArray(res.data?.data)) {
      categories.value = res.data.data
    }
  } catch {
    // 忽略分类列表拉取失败
  }
}

const getThumbnailUrl = (photoId: number) => {
  const baseUrl = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1'
  return `${baseUrl}/photos/${photoId}/thumbnail`
}

const formatDateRange = (start: string, end: string) => {
  const s = new Date(start)
  const e = new Date(end)
  const fmt = (d: Date) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
  const fmtTime = (d: Date) => `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
  const sDate = fmt(s)
  const eDate = fmt(e)
  if (sDate === eDate) {
    return `${sDate} ${fmtTime(s)} - ${fmtTime(e)}`
  }
  return `${sDate} - ${eDate}`
}

// --- 事件聚类（由原展示策略页迁入） ---
const clusteringLoading = ref(false)
const clusteringTask = ref<ClusteringTask | null>(null)
let clusteringPollTimer: number | undefined

const clusteringStatusType = computed<'' | 'success' | 'warning' | 'danger' | 'info'>(() => {
  switch (clusteringTask.value?.status) {
    case 'running': return 'warning'
    case 'completed': return 'success'
    case 'failed': return 'danger'
    default: return 'info'
  }
})

const clusteringStatusText = computed(() => {
  const task = clusteringTask.value
  if (!task) return ''
  const typeLabel = task.type === 'rebuild' ? '全量重建' : '增量聚类'
  switch (task.status) {
    case 'running': return `${typeLabel}运行中…`
    case 'stopping': return `${typeLabel}停止中…`
    case 'completed': return `${typeLabel}已完成`
    case 'failed': return `${typeLabel}失败: ${task.error_message || '未知错误'}`
    default: return `${typeLabel}: ${task.status}`
  }
})

const pollClusteringTask = async () => {
  const prevStatus = clusteringTask.value?.status
  try {
    const res = await http.get<ApiResponse<ClusteringTask>>('/events/cluster/task')
    clusteringTask.value = res.data?.data || null
    const currStatus = clusteringTask.value?.status
    if (currStatus === 'running' || currStatus === 'stopping') {
      clusteringPollTimer = window.setTimeout(pollClusteringTask, 2000)
    } else {
      clusteringLoading.value = false
      if (prevStatus === 'running' || prevStatus === 'stopping') {
        void fetchEvents()
      }
    }
  } catch {
    clusteringLoading.value = false
  }
}

const handleStartClustering = async (type: 'incremental' | 'rebuild') => {
  if (type === 'rebuild') {
    try {
      await ElMessageBox.confirm(
        '全量重建将删除所有现有事件并重新聚类，确定继续？',
        '确认全量重建',
        { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' }
      )
    } catch {
      return
    }
  }

  clusteringLoading.value = true
  try {
    const endpoint = type === 'rebuild' ? '/events/rebuild' : '/events/cluster'
    await http.post(endpoint)
    ElMessage.success(type === 'rebuild' ? '全量重建任务已启动' : '增量聚类任务已启动')
    await pollClusteringTask()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error?.message || error.message || '启动聚类失败')
    clusteringLoading.value = false
  }
}

const handleStopClustering = async () => {
  try {
    await http.post('/events/cluster/stop')
    ElMessage.success('停止请求已发送')
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error?.message || '停止失败')
  }
}

onMounted(() => {
  void fetchEvents()
  void loadCategories()
  void pollClusteringTask()
})

onUnmounted(() => {
  if (clusteringPollTimer && typeof window !== 'undefined') {
    window.clearTimeout(clusteringPollTimer)
  }
})
</script>

<style scoped>
.events-page {
  padding: var(--spacing-xl);
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.events-toolbar-card {
  border-radius: 18px;
}

.clustering-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.clustering-progress-text {
  font-size: 12px;
  color: var(--color-text-secondary);
}

.events-filter-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
}

.event-search-input {
  width: 260px;
}

.event-filter-select {
  width: 150px;
}

.loading-placeholder {
  min-height: 300px;
}

.event-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: var(--spacing-lg);
}

.event-card {
  background: var(--color-bg-secondary);
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border);
  overflow: hidden;
  cursor: pointer;
  transition: all var(--transition-base);
}

.event-card:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-md);
  border-color: var(--color-primary);
}

.event-cover {
  position: relative;
  width: 100%;
  aspect-ratio: 16 / 10;
  overflow: hidden;
  background: var(--color-bg-tertiary);
}

.cover-img {
  width: 100%;
  height: 100%;
}

.cover-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--color-text-tertiary);
}

.event-photo-count {
  position: absolute;
  bottom: 8px;
  right: 8px;
  background: rgba(0, 0, 0, 0.6);
  color: #fff;
  padding: 2px 8px;
  border-radius: var(--radius-sm);
  font-size: var(--font-size-sm);
  display: flex;
  align-items: center;
  gap: 4px;
}

.event-info {
  padding: var(--spacing-md);
  display: flex;
  flex-direction: column;
  gap: var(--spacing-xs);
}

.event-date {
  font-size: var(--font-size-base);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
}

.event-location {
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
  display: flex;
  align-items: center;
  gap: 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.event-tags {
  display: flex;
  gap: var(--spacing-xs);
  flex-wrap: wrap;
}

.event-meta {
  display: flex;
  align-items: center;
  gap: var(--spacing-md);
  font-size: var(--font-size-sm);
  color: var(--color-text-tertiary);
  margin-top: var(--spacing-xs);
}

.event-score {
  display: flex;
  align-items: center;
  gap: 2px;
  color: var(--color-warning);
}

.event-display-count {
  color: var(--color-text-tertiary);
}

.pagination-wrapper {
  margin-top: var(--spacing-md);
  display: flex;
  justify-content: center;
}

@media (max-width: 768px) {
  .events-page {
    padding: var(--spacing-md);
  }

  .event-search-input {
    width: 100%;
  }

  .event-grid {
    grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
    gap: var(--spacing-md);
  }
}
</style>
