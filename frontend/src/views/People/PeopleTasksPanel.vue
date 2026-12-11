<template>
  <div class="people-tasks-panel">
    <div v-if="backgroundStatus" class="background-pressure-bar">
      <span class="pressure-chip" :class="{ 'is-foreground': backgroundStatus.foreground_active }">
        {{ backgroundStatus.foreground_active ? `前台进行中 (${backgroundStatus.foreground_count})` : '前台空闲' }}
      </span>
      <span v-if="backgroundPauseReason" class="pressure-chip is-pause">{{ backgroundPauseReason }}</span>
      <span v-if="backgroundRunningLabel" class="pressure-chip">运行: {{ backgroundRunningLabel }}</span>
      <span v-if="backgroundLoadLabel" class="pressure-chip is-load">{{ backgroundLoadLabel }}</span>
      <span v-if="!backgroundStatus.auto_tasks_enabled" class="pressure-chip is-pause">自动任务已禁用</span>
    </div>

    <div class="section-stack">
      <el-card shadow="never" class="section-card animate-fade-in">
        <template #header>
          <SectionHeader :icon="Clock" title="人物 Worker 控制">
            <template #actions>
              <span class="status-pill" :class="taskMeta.type">{{ taskMeta.label }}</span>
              <el-button size="small" plain @click="$router.push('/people')">
                <el-icon><User /></el-icon>
                前往人物管理
              </el-button>
              <el-button size="small" plain class="mini-action-btn" @click="loadTaskData">刷新</el-button>
              <el-button
                v-if="!workerActive"
                size="small"
                type="primary"
                :loading="starting"
                @click="handleStart"
              >
                启动任务
              </el-button>
              <el-button
                v-else
                size="small"
                type="danger"
                :loading="stopping"
                :disabled="taskStopping"
                @click="handleStop"
              >
                {{ taskStopping ? '停止中...' : '停止任务' }}
              </el-button>
              <el-button
                size="small"
                type="primary"
                :loading="enqueueing"
                :disabled="taskStopping"
                @click="handleEnqueueUnprocessed"
              >
                检测未处理照片
              </el-button>
              <el-button
                size="small"
                type="danger"
                plain
                :loading="resetting"
                :disabled="taskStopping"
                @click="handleReset"
              >
                全量重建
              </el-button>
            </template>
          </SectionHeader>
        </template>

        <div class="task-body">
          <div v-if="queuePending > 0" class="queue-progress">
            <div class="queue-progress-header">
              <span>照片检测</span>
              <span class="queue-progress-numbers">{{ stats.detected_photos }} / {{ stats.detected_photos + queuePending }}</span>
            </div>
            <el-progress :percentage="queueProgressPercent" :stroke-width="10" :show-text="false" />
            <div class="queue-progress-detail">
              剩余 {{ queuePending }} 张照片<template v-if="stats.failed > 0"> · <span class="danger">失败 {{ stats.failed }}</span></template>
            </div>
          </div>

          <div v-if="clusteringPending > 0" class="queue-progress">
            <div class="queue-progress-header">
              <span>人脸聚类</span>
              <span class="queue-progress-numbers">{{ clusteringProgressPercent }}%</span>
            </div>
            <el-progress :percentage="clusteringProgressPercent" :stroke-width="10" :show-text="false" />
            <div class="queue-progress-detail">
              已归类 {{ stats.total_faces - clusteringPending }} / {{ stats.total_faces }} 张人脸
            </div>
          </div>

          <div v-if="queuePending === 0 && clusteringPending === 0" class="queue-empty">
            队列已清空，等待新任务入队
          </div>

          <div class="task-summary">
            <span>已检测 <strong>{{ stats.detected_photos }}</strong> 张照片</span>
            <span v-if="stats.failed > 0"> · 失败 <strong class="danger">{{ stats.failed }}</strong></span>
          </div>
        </div>
      </el-card>

      <el-card shadow="never" class="section-card animate-fade-in animate-delay-1">
        <template #header>
          <SectionHeader :icon="Connection" title="合并建议 Worker">
            <template #actions>
              <span class="status-pill" :class="mergeSuggestionTaskMeta.type">{{ mergeSuggestionTaskMeta.label }}</span>
              <el-button
                v-if="mergeSuggestionTask?.status === 'paused'"
                size="small"
                type="primary"
                :loading="mergeSuggestionAction === 'resume'"
                @click="handleResumeMergeSuggestionTask"
              >
                恢复巡检
              </el-button>
              <el-button
                v-else
                size="small"
                type="warning"
                plain
                :loading="mergeSuggestionAction === 'pause'"
                @click="handlePauseMergeSuggestionTask"
              >
                暂停巡检
              </el-button>
              <el-button
                size="small"
                type="danger"
                plain
                :loading="mergeSuggestionAction === 'rebuild'"
                @click="handleRebuildMergeSuggestionTask"
              >
                立即重跑
              </el-button>
            </template>
          </SectionHeader>
        </template>

        <div class="task-body">
          <div class="merge-task-stats">
            <div class="merge-stat-card">
              <span class="merge-stat-label">待审核建议</span>
              <strong>{{ mergeSuggestionStats.pending }}</strong>
            </div>
            <div class="merge-stat-card">
              <span class="merge-stat-label">已应用</span>
              <strong>{{ mergeSuggestionStats.applied }}</strong>
            </div>
            <div class="merge-stat-card">
              <span class="merge-stat-label">已忽略</span>
              <strong>{{ mergeSuggestionStats.dismissed }}</strong>
            </div>
            <div class="merge-stat-card">
              <span class="merge-stat-label">待处理候选</span>
              <strong>{{ mergeSuggestionStats.pending_items }}</strong>
            </div>
          </div>

          <div v-if="mergeSuggestionTask?.current_message" class="task-phase">
            <span class="task-phase-label">当前状态</span>
            <span class="task-phase-message">{{ mergeSuggestionTask.current_message }}</span>
          </div>

          <div class="task-summary">
            <span>累计扫描候选对 <strong>{{ mergeSuggestionTask?.processed_pairs || 0 }}</strong></span>
            <span v-if="mergeSuggestionTask?.retry_total_count">
              · 身份重试 <strong>{{ mergeSuggestionTask.retry_total_count }}</strong>
              （到期 {{ mergeSuggestionTask.retry_due_count || 0 }} / 延期 {{ mergeSuggestionTask.retry_deferred_count || 0 }}）
            </span>
            <span v-if="mergeSuggestionTask?.retry_exhausted_count">
              · 重试已耗尽 <strong>{{ mergeSuggestionTask.retry_exhausted_count }}</strong>
            </span>
            <span v-if="mergeSuggestionTask?.waiting_evidence_count">
              · 等待证据 <strong>{{ mergeSuggestionTask.waiting_evidence_count }}</strong>
            </span>
            <span v-if="mergeSuggestionTask?.unresolved_target_count">
              · 未解决 <strong>{{ mergeSuggestionTask.unresolved_target_count }}</strong>
            </span>
          </div>

          <div v-if="mergeSuggestionEmptyMessage" class="task-phase">
            <span class="task-phase-label">结果</span>
            <span class="task-phase-message">{{ mergeSuggestionEmptyMessage }}</span>
          </div>

          <div v-if="(mergeSuggestionTask?.unresolved_target_count || 0) > 0" class="merge-failure-panel">
            <div class="merge-failure-header">
              <span>未解决目标</span>
              <el-button
                size="small"
                plain
                class="mini-action-btn"
                :loading="mergeFailureLoading"
                @click="loadMergeSuggestionFailures()"
              >
                {{ mergeFailuresExpanded ? '刷新详情' : '展开详情' }}
              </el-button>
            </div>
            <div v-if="mergeFailuresExpanded" v-loading="mergeFailureLoading" class="merge-failure-list">
              <div v-if="mergeFailures.length === 0" class="background-log-empty">暂无未解决目标</div>
              <div
                v-for="row in mergeFailures"
                :key="row.target_person_id"
                class="merge-failure-row"
              >
                <div class="merge-failure-main">
                  <strong>#{{ row.target_person_id }}</strong>
                  <span class="status-pill warning">{{ getMergeSuggestionFailureStateLabel(row.state, row.reason_code) }}</span>
                  <span class="merge-failure-meta">尝试 {{ row.attempts }}</span>
                  <span v-if="row.blocking_person_ids?.length" class="merge-failure-meta">
                    阻塞 {{ row.blocking_person_ids.join(', ') }}
                  </span>
                </div>
                <el-button
                  size="small"
                  type="primary"
                  plain
                  :loading="mergeFailureRetryingId === row.target_person_id"
                  :disabled="row.state === 'waiting_evidence' && row.reason_code === 'no_usable_evidence'"
                  @click="handleRetryMergeSuggestionFailure(row.target_person_id)"
                >
                  人工重试
                </el-button>
              </div>
              <div v-if="mergeFailureTotal > mergeFailures.length" class="merge-failure-more">
                <el-button size="small" plain :loading="mergeFailureLoading" @click="loadMoreMergeSuggestionFailures()">
                  加载更多（{{ mergeFailures.length }}/{{ mergeFailureTotal }}）
                </el-button>
              </div>
            </div>
          </div>
        </div>
      </el-card>

      <el-card shadow="never" class="section-card animate-fade-in animate-delay-1">
        <template #header>
          <SectionHeader :icon="Document" title="人物 Worker 最近活动">
            <template #actions>
              <el-button size="small" plain class="mini-action-btn" @click="loadTaskData">刷新</el-button>
            </template>
          </SectionHeader>
        </template>

        <div ref="logContainerRef" class="background-log-body">
          <pre v-if="backgroundLogs.length">{{ backgroundLogs.join('\n') }}</pre>
          <div v-else class="background-log-empty">暂无最近活动记录</div>
        </div>
      </el-card>

      <el-card shadow="never" class="section-card animate-fade-in animate-delay-2">
        <template #header>
          <SectionHeader :icon="Document" title="合并建议 Worker 最近活动">
            <template #actions>
              <el-button size="small" plain class="mini-action-btn" @click="loadTaskData">刷新</el-button>
            </template>
          </SectionHeader>
        </template>

        <div ref="mergeLogContainerRef" class="background-log-body">
          <pre v-if="mergeSuggestionLogs.length">{{ mergeSuggestionLogs.join('\n') }}</pre>
          <div v-else class="background-log-empty">暂无最近活动记录</div>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { Clock, Connection, Document, User } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import SectionHeader from '@/components/SectionHeader.vue'
import { peopleApi } from '@/api/people'
import { backgroundApi } from '@/api/background'
import type {
  PeopleStats,
  PeopleTask,
  PersonMergeSuggestionFailureItem,
  PersonMergeSuggestionStats,
  PersonMergeSuggestionTask,
} from '@/types/people'
import type { BackgroundTaskStatus } from '@/types/background'
import {
  getMergeSuggestionEmptyResultMessage,
  getMergeSuggestionFailureStateLabel,
  getMergeSuggestionRetryFeedback,
  getMergeSuggestionTaskStatusMeta,
  getPeopleTaskStatusMeta,
} from './peopleHelpers'

const emit = defineEmits<{
  (e: 'status-change'): void
}>()

const task = ref<PeopleTask | null>(null)
const stats = ref<PeopleStats>({
  total: 0,
  pending: 0,
  queued: 0,
  processing: 0,
  completed: 0,
  failed: 0,
  cancelled: 0,
  pending_faces_total: 0,
  pending_faces_never_clustered: 0,
  pending_faces_retried: 0,
  total_faces: 0,
  detected_photos: 0,
  pending_photos: 0,
})
const backgroundLogs = ref<string[]>([])
const mergeSuggestionTask = ref<PersonMergeSuggestionTask | null>(null)
const mergeSuggestionStats = ref<PersonMergeSuggestionStats>({
  total: 0,
  pending: 0,
  applied: 0,
  dismissed: 0,
  obsolete: 0,
  pending_items: 0,
  excluded_items: 0,
  merged_items: 0,
})
const mergeSuggestionLogs = ref<string[]>([])
const mergeSuggestionAction = ref<'pause' | 'resume' | 'rebuild' | ''>('')
const mergeFailuresExpanded = ref(false)
const mergeFailureLoading = ref(false)
const mergeFailures = ref<PersonMergeSuggestionFailureItem[]>([])
const mergeFailureTotal = ref(0)
const mergeFailurePage = ref(1)
const mergeFailureRetryingId = ref<number | null>(null)

const starting = ref(false)
const stopping = ref(false)
const resetting = ref(false)
const enqueueing = ref(false)
const taskDataLoading = ref(false)
const logContainerRef = ref<HTMLElement | null>(null)
const mergeLogContainerRef = ref<HTMLElement | null>(null)

const backgroundStatus = ref<BackgroundTaskStatus | null>(null)
const backgroundStatusLoading = ref(false)
let taskTimer: number | null = null
let backgroundStatusTimer: number | null = null

const backgroundRunningLabel = computed(() => {
  const running = backgroundStatus.value?.running || []
  if (running.length === 0) return ''
  return running.map(r => r.class).join(', ')
})
const backgroundPauseReason = computed(() => {
  const s = backgroundStatus.value
  if (!s) return ''
  if (s.foreground_active) return '前台操作进行中'
  const classes = Object.keys(s.cooldowns || {})
  if (classes.length > 0) return `${classes.length} 项冷却中`
  if (!s.auto_tasks_enabled) return '自动任务已禁用'
  return ''
})
const backgroundLoadLabel = computed(() => {
  const load = backgroundStatus.value?.load
  if (!load) return ''
  const parts: string[] = []
  if (load.cpu_user_pct >= 0) parts.push(`CPU ${Math.round(load.cpu_user_pct)}%`)
  if (load.cpu_iowait_pct >= 0) parts.push(`IO ${Math.round(load.cpu_iowait_pct)}%`)
  if (load.mem_used_pct >= 0) parts.push(`MEM ${Math.round(load.mem_used_pct)}%`)
  return parts.join(' · ')
})

const workerActive = computed(() => {
  const s = task.value?.status
  return s === 'running' || s === 'idle' || s === 'stopping'
})
const taskStopping = computed(() => task.value?.status === 'stopping')
const queuePending = computed(() => stats.value.pending + stats.value.queued + stats.value.processing)
const clusteringPending = computed(() => stats.value.pending_faces_total)
const clusteringProgressPercent = computed(() => {
  const totalFaces = stats.value.total_faces
  if (totalFaces === 0) return 0
  return Math.round(((totalFaces - clusteringPending.value) / totalFaces) * 100)
})
const queueProgressPercent = computed(() => {
  const done = stats.value.detected_photos
  const totalCount = done + queuePending.value
  if (totalCount === 0) return 0
  return Math.round((done / totalCount) * 100)
})

const taskMeta = computed(() => getPeopleTaskStatusMeta(task.value))
const mergeSuggestionTaskMeta = computed(() => getMergeSuggestionTaskStatusMeta(mergeSuggestionTask.value))
const mergeSuggestionEmptyMessage = computed(() => getMergeSuggestionEmptyResultMessage(mergeSuggestionTask.value))

const loadBackgroundStatus = async () => {
  if (backgroundStatusLoading.value) return
  backgroundStatusLoading.value = true
  try {
    const res = await backgroundApi.getStatus()
    backgroundStatus.value = res.data?.data || null
  } catch {
    // 静默忽略
  } finally {
    backgroundStatusLoading.value = false
  }
}

const loadMergeSuggestionFailures = async (silent = false) => {
  const silentOnly = silent === true
  if (!silentOnly) mergeFailuresExpanded.value = true
  mergeFailureLoading.value = true
  mergeFailurePage.value = 1
  try {
    const res = await peopleApi.listMergeSuggestionFailures({ page: 1, page_size: 20 })
    mergeFailures.value = res.data?.data?.items || []
    mergeFailureTotal.value = Number(res.data?.data?.total || 0)
  } catch (error: any) {
    ElMessage.error(error.message || '加载未解决目标失败')
  } finally {
    mergeFailureLoading.value = false
  }
}

const loadMoreMergeSuggestionFailures = async () => {
  mergeFailureLoading.value = true
  try {
    const nextPage = mergeFailurePage.value + 1
    const res = await peopleApi.listMergeSuggestionFailures({ page: nextPage, page_size: 20 })
    const items = res.data?.data?.items || []
    mergeFailures.value = [...mergeFailures.value, ...items]
    mergeFailureTotal.value = Number(res.data?.data?.total || mergeFailureTotal.value)
    mergeFailurePage.value = nextPage
  } catch (error: any) {
    ElMessage.error(error.message || '加载更多失败')
  } finally {
    mergeFailureLoading.value = false
  }
}

const loadMergeSuggestionTaskData = async () => {
  const [taskRes, statsRes, logsRes] = await Promise.all([
    peopleApi.getMergeSuggestionTask(),
    peopleApi.getMergeSuggestionStats(),
    peopleApi.getMergeSuggestionLogs(),
  ])
  mergeSuggestionTask.value = taskRes.data?.data || null
  mergeSuggestionStats.value = statsRes.data?.data || mergeSuggestionStats.value
  mergeSuggestionLogs.value = logsRes.data?.data?.lines || []
  if ((mergeSuggestionTask.value?.unresolved_target_count || 0) === 0) {
    mergeFailuresExpanded.value = false
    mergeFailures.value = []
    mergeFailureTotal.value = 0
    mergeFailurePage.value = 1
  } else if (mergeFailuresExpanded.value) {
    await loadMergeSuggestionFailures(true)
  }
}

const loadTaskData = async () => {
  if (taskDataLoading.value) return
  taskDataLoading.value = true
  try {
    const [taskRes, statsRes, logsRes] = await Promise.all([
      peopleApi.getTask(),
      peopleApi.getStats(),
      peopleApi.getBackgroundLogs(),
    ])
    task.value = taskRes.data?.data || null
    stats.value = statsRes.data?.data || stats.value
    backgroundLogs.value = logsRes.data?.data?.lines || []
    await loadMergeSuggestionTaskData()
    emit('status-change')
  } catch (error: any) {
    ElMessage.error(error.message || '加载人物任务状态失败')
  } finally {
    taskDataLoading.value = false
  }
}

const handleRetryMergeSuggestionFailure = async (targetId: number) => {
  mergeFailureRetryingId.value = targetId
  try {
    const res = await peopleApi.retryMergeSuggestionFailures([targetId])
    const feedback = getMergeSuggestionRetryFeedback(res.data?.data)
    if (feedback?.kind === 'warning') ElMessage.warning(feedback.message)
    else if (feedback?.kind === 'info') ElMessage.info(feedback.message)
    else if (feedback?.kind === 'success') ElMessage.success(feedback.message)
    else if (feedback?.kind === 'error') ElMessage.error(feedback.message)
    await Promise.all([loadMergeSuggestionTaskData(), loadMergeSuggestionFailures(true)])
  } catch (error: any) {
    ElMessage.error(error.message || '人工重试失败')
  } finally {
    mergeFailureRetryingId.value = null
  }
}

const handleStart = async () => {
  starting.value = true
  try {
    await peopleApi.startBackground()
    ElMessage.success('人物后台任务已启动')
    await loadTaskData()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error?.message || error.message || '启动失败')
  } finally {
    starting.value = false
  }
}

const handleStop = async () => {
  stopping.value = true
  try {
    await peopleApi.stopBackground()
    ElMessage.success('停止请求已发送')
    await loadTaskData()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error?.message || error.message || '停止失败')
  } finally {
    stopping.value = false
  }
}

const handleReset = async () => {
  try {
    await ElMessageBox.confirm(
      '全量重建将清除所有人物数据（人物、人脸、聚类结果），并重新对所有照片进行人脸检测与聚类。此操作不可撤销，确定继续？',
      '全量重建确认',
      { confirmButtonText: '确认重建', cancelButtonText: '取消', type: 'warning' },
    )
  } catch {
    return
  }
  resetting.value = true
  try {
    const res = await peopleApi.resetAllPeople()
    const data = res.data?.data
    ElMessage.success(`人物数据已重置，已入队 ${data?.photos_enqueued || 0} 张照片`)
    await loadTaskData()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error?.message || error.message || '重建失败')
  } finally {
    resetting.value = false
  }
}

const handleEnqueueUnprocessed = async () => {
  enqueueing.value = true
  try {
    const res = await peopleApi.enqueueUnprocessed()
    const data = res.data?.data
    ElMessage.success(`已入队 ${data?.enqueued || 0} 张未处理照片`)
    await loadTaskData()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error?.message || error.message || '入队失败')
  } finally {
    enqueueing.value = false
  }
}

const handlePauseMergeSuggestionTask = async () => {
  mergeSuggestionAction.value = 'pause'
  try {
    await peopleApi.pauseMergeSuggestionTask()
    ElMessage.success('人物合并建议巡检已暂停')
    await loadTaskData()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error?.message || error.message || '暂停失败')
  } finally {
    mergeSuggestionAction.value = ''
  }
}

const handleResumeMergeSuggestionTask = async () => {
  mergeSuggestionAction.value = 'resume'
  try {
    await peopleApi.resumeMergeSuggestionTask()
    ElMessage.success('人物合并建议巡检已恢复')
    await loadTaskData()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error?.message || error.message || '恢复失败')
  } finally {
    mergeSuggestionAction.value = ''
  }
}

const handleRebuildMergeSuggestionTask = async () => {
  mergeSuggestionAction.value = 'rebuild'
  try {
    await peopleApi.rebuildMergeSuggestionTask()
    ElMessage.success('人物合并建议已标记重跑')
    await loadTaskData()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error?.message || error.message || '重跑失败')
  } finally {
    mergeSuggestionAction.value = ''
  }
}

watch(backgroundLogs, async () => {
  await nextTick()
  if (logContainerRef.value) {
    logContainerRef.value.scrollTop = logContainerRef.value.scrollHeight
  }
})

watch(mergeSuggestionLogs, async () => {
  await nextTick()
  if (mergeLogContainerRef.value) {
    mergeLogContainerRef.value.scrollTop = mergeLogContainerRef.value.scrollHeight
  }
})

onMounted(async () => {
  await Promise.all([loadTaskData(), loadBackgroundStatus()])
  taskTimer = window.setInterval(() => {
    void loadTaskData()
  }, 10000)
  backgroundStatusTimer = window.setInterval(() => {
    void loadBackgroundStatus()
  }, 30000)
})

onBeforeUnmount(() => {
  if (taskTimer) {
    clearInterval(taskTimer)
    taskTimer = null
  }
  if (backgroundStatusTimer) {
    clearInterval(backgroundStatusTimer)
    backgroundStatusTimer = null
  }
})
</script>

<style scoped>
.people-tasks-panel {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.section-stack {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.section-card {
  border-radius: 18px;
}

.section-card :deep(.el-card__header) {
  padding: 20px 24px;
}

.section-card :deep(.el-card__body) {
  padding: 22px 24px;
}

.background-pressure-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.pressure-chip {
  display: inline-flex;
  align-items: center;
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 12px;
  background: var(--el-fill-color-light);
  color: var(--color-text-secondary);
}

.pressure-chip.is-foreground {
  background: rgba(230, 162, 60, 0.14);
  color: #d46b08;
}

.pressure-chip.is-pause {
  background: rgba(245, 108, 108, 0.12);
  color: #cf1322;
}

.pressure-chip.is-load {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
}

.task-body {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.queue-progress {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.queue-progress-header,
.queue-progress-detail,
.queue-empty,
.task-summary,
.task-phase,
.merge-stat-label {
  font-size: 13px;
  color: var(--color-text-secondary);
}

.queue-progress-header {
  display: flex;
  justify-content: space-between;
}

.queue-progress-numbers {
  font-weight: 600;
  color: var(--color-text-primary);
}

.queue-empty {
  padding: 12px 0;
}

.task-summary {
  padding: 12px 16px;
  border-radius: 12px;
  background: var(--color-bg-secondary);
  border: 1px solid var(--color-border);
}

.task-phase {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}

.task-phase-message {
  color: var(--color-text-primary);
  font-weight: 500;
}

.status-pill {
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
}

.status-pill.info {
  color: #909399;
  background: rgba(144, 147, 153, 0.12);
}

.status-pill.warning {
  color: #e6a23c;
  background: rgba(230, 162, 60, 0.12);
}

.status-pill.danger {
  color: #f56c6c;
  background: rgba(245, 108, 108, 0.12);
}

.danger {
  color: #f56c6c;
}

.background-log-body {
  max-height: 280px;
  overflow: auto;
  padding: 16px 18px;
  border-radius: 14px;
  background: #111827;
  color: #e5e7eb;
}

.background-log-body pre {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-word;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 12px;
  line-height: 1.7;
}

.background-log-empty {
  color: #9ca3af;
}

.merge-task-stats {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.merge-stat-card {
  padding: 14px 16px;
  border-radius: 14px;
  border: 1px solid var(--color-border);
  background: var(--color-bg-secondary);
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.merge-stat-card strong {
  font-size: 22px;
  line-height: 1;
  color: var(--color-text-primary);
}

.merge-failure-panel {
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid var(--color-border);
}

.merge-failure-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
  color: var(--color-text-secondary);
  font-size: 13px;
}

.merge-failure-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.merge-failure-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 8px 10px;
  border: 1px solid var(--color-border);
  background: var(--color-bg-secondary);
  border-radius: 8px;
}

.merge-failure-main {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.merge-failure-meta {
  color: var(--color-text-secondary);
  font-size: 12px;
}

.merge-failure-more {
  display: flex;
  justify-content: center;
  padding-top: 4px;
}

@media (max-width: 768px) {
  .merge-task-stats {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
