<template>
  <div class="tasks-page">
    <!-- 全局流水线状态总览 -->
    <div class="tasks-summary-bar">
      <button
        v-for="item in summaryCards"
        :key="item.tab"
        type="button"
        class="summary-chip"
        :class="{ active: activeTab === item.tab }"
        @click="switchTab(item.tab)"
      >
        <span class="summary-dot" :class="item.dotClass"></span>
        <span class="summary-name">{{ item.label }}</span>
        <span class="summary-state">{{ item.stateText }}</span>
      </button>

      <div class="summary-shortcuts">
        <el-button size="small" plain @click="router.push('/photos?tab=paths')">
          扫描路径
        </el-button>
        <el-button size="small" plain @click="router.push('/events')">
          事件聚类{{ clusteringRunning ? '（运行中）' : '' }}
        </el-button>
      </div>
    </div>

    <el-tabs v-model="activeTab" class="tasks-tabs" @tab-change="handleTabChange">
      <el-tab-pane label="AI 分析" name="ai">
        <AnalysisPanel v-if="activeTab === 'ai'" embedded />
      </el-tab-pane>

      <el-tab-pane label="缩略图生成" name="thumbnails">
        <ThumbnailsPanel v-if="activeTab === 'thumbnails'" embedded />
      </el-tab-pane>

      <el-tab-pane label="GPS 位置解析" name="geocode">
        <GeocodePanel v-if="activeTab === 'geocode'" embedded />
      </el-tab-pane>

      <el-tab-pane label="人物 Worker" name="people">
        <PeopleTasksPanel v-if="activeTab === 'people'" @status-change="loadSummary" />
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AnalysisPanel from '@/views/Analysis/index.vue'
import ThumbnailsPanel from '@/views/Thumbnails/index.vue'
import GeocodePanel from '@/views/Geocode/index.vue'
import PeopleTasksPanel from '@/views/People/PeopleTasksPanel.vue'
import { aiApi } from '@/api/ai'
import { thumbnailApi } from '@/api/thumbnail'
import { geocodeApi } from '@/api/geocode'
import { peopleApi } from '@/api/people'
import http from '@/utils/request'
import type { ApiResponse } from '@/types/api'

type TaskTab = 'ai' | 'thumbnails' | 'geocode' | 'people'
const VALID_TABS: TaskTab[] = ['ai', 'thumbnails', 'geocode', 'people']

const route = useRoute()
const router = useRouter()

const resolveTab = (raw: unknown): TaskTab => {
  const val = typeof raw === 'string' ? raw : ''
  return VALID_TABS.includes(val as TaskTab) ? (val as TaskTab) : 'ai'
}

const activeTab = ref<TaskTab>(resolveTab(route.query.tab))

watch(() => route.query.tab, (nextTab) => {
  const resolved = resolveTab(nextTab)
  if (resolved !== activeTab.value) {
    activeTab.value = resolved
  }
})

const switchTab = (tab: TaskTab) => {
  activeTab.value = tab
  router.replace({ query: { ...route.query, tab } })
}

const handleTabChange = (tabName: string | number) => {
  switchTab(resolveTab(tabName))
}

const aiRunning = ref(false)
const aiOwnerType = ref('')
const thumbRunning = ref(false)
const geoRunning = ref(false)
const peopleRunning = ref(false)
const mergePending = ref(0)
const clusteringRunning = ref(false)
let summaryTimer: number | null = null

const loadSummary = async () => {
  const results = await Promise.allSettled([
    aiApi.getRuntimeStatus(),
    thumbnailApi.getTask(),
    geocodeApi.getTask(),
    peopleApi.getTask(),
    peopleApi.getMergeSuggestionStats(),
    http.get<ApiResponse<{ status: string }>>('/events/cluster/task'),
  ])

  const [aiRes, thumbRes, geoRes, pplRes, mergeRes, clusterRes] = results

  if (aiRes.status === 'fulfilled') {
    const rt = aiRes.value.data?.data
    aiRunning.value = Boolean(rt?.is_active)
    aiOwnerType.value = rt?.owner_type || ''
  }
  if (thumbRes.status === 'fulfilled') {
    const status = thumbRes.value.data?.data?.status
    thumbRunning.value = status === 'running' || status === 'stopping'
  }
  if (geoRes.status === 'fulfilled') {
    const status = geoRes.value.data?.data?.status
    geoRunning.value = status === 'running' || status === 'stopping'
  }
  if (pplRes.status === 'fulfilled') {
    const status = pplRes.value.data?.data?.status
    peopleRunning.value = status === 'running' || status === 'idle' || status === 'stopping'
  }
  if (mergeRes.status === 'fulfilled') {
    mergePending.value = mergeRes.value.data?.data?.pending || 0
  }
  if (clusterRes.status === 'fulfilled') {
    const status = clusterRes.value.data?.data?.status
    clusteringRunning.value = status === 'running' || status === 'stopping'
  }
}

const summaryCards = computed(() => {
  const aiState = aiRunning.value
    ? (aiOwnerType.value === 'analyzer' ? '离线运行中' : '运行中')
    : '空闲'
  return [
    {
      tab: 'ai' as TaskTab,
      label: 'AI 分析',
      stateText: aiState,
      dotClass: aiRunning.value ? 'running' : 'idle',
    },
    {
      tab: 'thumbnails' as TaskTab,
      label: '缩略图生成',
      stateText: thumbRunning.value ? '运行中' : '未运行',
      dotClass: thumbRunning.value ? 'running' : 'idle',
    },
    {
      tab: 'geocode' as TaskTab,
      label: 'GPS 位置解析',
      stateText: geoRunning.value ? '运行中' : '未运行',
      dotClass: geoRunning.value ? 'running' : 'idle',
    },
    {
      tab: 'people' as TaskTab,
      label: '人物 Worker',
      stateText: peopleRunning.value
        ? '运行中'
        : mergePending.value > 0
          ? `待审核 ${mergePending.value}`
          : '未运行',
      dotClass: peopleRunning.value ? 'running' : 'idle',
    },
  ]
})

onMounted(() => {
  void loadSummary()
  summaryTimer = window.setInterval(() => {
    void loadSummary()
  }, 10000)
})

onBeforeUnmount(() => {
  if (summaryTimer) {
    clearInterval(summaryTimer)
    summaryTimer = null
  }
})
</script>

<style scoped>
.tasks-page {
  padding: var(--spacing-xl);
}

.tasks-summary-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin-bottom: var(--spacing-md);
}

.summary-chip {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 8px 14px;
  border-radius: 999px;
  border: 1px solid var(--color-border);
  background: #fff;
  cursor: pointer;
  transition: all var(--transition-fast);
  font-size: 13px;
}

.summary-chip:hover {
  border-color: var(--color-primary);
}

.summary-chip.active {
  border-color: var(--color-primary);
  background: var(--color-bg-tertiary);
}

.summary-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #cfd8dc;
}

.summary-dot.running {
  background: #52c41a;
  box-shadow: 0 0 0 4px rgba(82, 196, 26, 0.14);
}

.summary-name {
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
}

.summary-state {
  color: var(--color-text-secondary);
  font-size: 12px;
}

.summary-shortcuts {
  margin-left: auto;
  display: flex;
  gap: 8px;
}

.tasks-tabs :deep(.el-tabs__header) {
  margin-bottom: var(--spacing-lg);
}

@media (max-width: 768px) {
  .tasks-page {
    padding: var(--spacing-md);
  }

  .summary-shortcuts {
    margin-left: 0;
  }
}
</style>
