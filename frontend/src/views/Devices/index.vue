<template>
  <div class="devices-page">
    <!-- 设备统计：区分展示终端与离线客户端/服务 -->
    <el-row :gutter="20" class="stats-row">
      <el-col :xs="24" :sm="8">
        <el-card shadow="hover">
          <el-statistic title="展示终端（相框 / 移动端 / Web）" :value="displayOnlineCount">
            <template #prefix>
              <el-icon class="success-icon"><Monitor /></el-icon>
            </template>
            <template #suffix>
              <span class="stat-suffix">/ {{ displayTotalCount }}</span>
            </template>
          </el-statistic>
          <div class="stat-hint">当前在线展示终端数 / 总展示终端数</div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="8">
        <el-card shadow="hover">
          <el-statistic title="客户端与后台服务" :value="clientOnlineCount">
            <template #prefix>
              <el-icon class="info-icon"><Cpu /></el-icon>
            </template>
            <template #suffix>
              <span class="stat-suffix">/ {{ clientTotalCount }}</span>
            </template>
          </el-statistic>
          <div class="stat-hint">离线分析程序与批处理服务凭证</div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="8">
        <el-card shadow="hover">
          <el-statistic title="全部接入设备" :value="stats?.total || 0">
            <template #prefix>
              <el-icon><CircleCheck /></el-icon>
            </template>
            <template #suffix>
              <span class="stat-suffix">在线 {{ stats?.online || 0 }}</span>
            </template>
          </el-statistic>
          <div class="stat-hint">包含全部展示终端与客户端凭证</div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 设备列表 -->
    <el-card shadow="never" class="devices-list-card" v-loading="loading">
      <template #header>
        <SectionHeader :icon="List" title="设备列表">
          <template #actions>
            <div class="list-header-actions">
              <el-radio-group v-model="deviceCategoryFilter" size="small" @change="handleCategoryChange">
                <el-radio-button value="all">全部 ({{ stats?.total ?? devices.length }})</el-radio-button>
                <el-radio-button value="display">展示终端 ({{ displayTotalCount }})</el-radio-button>
                <el-radio-button value="client">离线程序与服务 ({{ clientTotalCount }})</el-radio-button>
              </el-radio-group>
              <el-button type="primary" size="small" @click="openCreateDialog">
                <el-icon><Plus /></el-icon>
                新增设备
              </el-button>
              <el-button size="small" @click="refreshAll">
                <el-icon><Refresh /></el-icon>
                刷新
              </el-button>
            </div>
          </template>
        </SectionHeader>
      </template>

      <el-table :data="visibleDevices" stripe class="devices-table" size="small">
        <el-table-column prop="device_id" label="设备 ID" width="120" />
        <el-table-column prop="name" label="设备名称" min-width="140" />
        <el-table-column label="类型" width="110">
          <template #default="{ row }">
            <el-tag size="small" :type="isDisplayDevice(row.device_type) ? 'primary' : 'info'" effect="light">
              {{ formatDeviceType(row.device_type) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="可用" width="70">
          <template #default="{ row }">
            <el-switch
              v-model="row.is_enabled"
              @change="(val: boolean) => toggleEnabled(row, val)"
              class="enabled-switch"
            />
          </template>
        </el-table-column>
        <el-table-column label="规格" min-width="180">
          <template #default="{ row }">
            <span>{{ formatRenderProfile(row.render_profile) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="70">
          <template #default="{ row }">
            <el-tag :type="row.online ? 'success' : 'info'" size="small">
              {{ row.online ? '在线' : '离线' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="ip_address" label="IP 地址" width="130" />
        <el-table-column label="最后请求" width="170">
          <template #default="{ row }">
            <span class="last-request-time">{{ formatTime(row.last_seen) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="{ row }">
            <el-button link @click="viewDevice(row.device_id)" class="action-link">
              详情
            </el-button>
            <el-button link type="danger" @click="deleteDevice(row)">
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-wrapper" v-if="deviceCategoryFilter === 'all' && total > pageSize">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadDevices"
          @current-change="loadDevices"
        />
      </div>
    </el-card>

    <!-- 创建设备对话框 -->
    <el-dialog v-model="createDialogVisible" title="新增设备" width="550px">
      <el-form :model="createForm" label-width="100px" ref="createFormRef">
        <el-form-item label="设备名称" required>
          <el-input v-model="createForm.name" placeholder="例如: 客厅相框" />
        </el-form-item>
        <el-form-item label="设备类型">
          <el-select v-model="createForm.device_type" placeholder="选择设备类型" class="full-width">
            <el-option label="嵌入式" value="embedded" />
            <el-option label="移动端" value="mobile" />
            <el-option label="Web" value="web" />
            <el-option label="离线程序" value="offline" />
            <el-option label="服务" value="service" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="createForm.device_type === 'embedded'" label="渲染规格">
          <el-select v-model="createForm.render_profile" placeholder="选择嵌入式规格" class="full-width">
            <el-option
              v-for="profile in renderProfiles"
              :key="profile.name"
              :label="profile.display_name"
              :value="profile.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="createForm.description" type="textarea" rows="2" placeholder="可选" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="createDevice" :loading="creating">
          创建设备
        </el-button>
      </template>
    </el-dialog>

    <!-- 创建成功 - 显示 API Key -->
    <el-dialog v-model="apiKeyDialogVisible" title="设备创建成功" width="550px" :close-on-click-modal="false">
      <el-alert
        title="请妥善保存 API Key"
        description="此 API Key 仅在创建时显示一次，关闭后将无法再次查看。请将其配置到设备中使用。"
        type="warning"
        :closable="false"
        class="api-key-alert"
      />
      <el-descriptions :column="1" border>
        <el-descriptions-item label="设备 ID">{{ createdDevice?.device_id }}</el-descriptions-item>
        <el-descriptions-item label="设备名称">{{ createdDevice?.name }}</el-descriptions-item>
        <el-descriptions-item label="API Key">
          <div class="api-key-row">
            <el-input
              :model-value="createdDevice?.api_key"
              type="password"
              show-password
              readonly
              class="flex-1"
            />
            <el-button type="primary" @click="copyApiKey(createdDevice?.api_key)">
              <el-icon><CopyDocument /></el-icon>
              复制
            </el-button>
          </div>
        </el-descriptions-item>
      </el-descriptions>
      <template #footer>
        <el-button type="primary" @click="closeApiKeyDialog">我已保存</el-button>
      </template>
    </el-dialog>

    <!-- 设备详情对话框（含展示记录） -->
    <el-dialog v-model="detailVisible" title="设备详情" width="680px">
      <template v-if="currentDevice">
        <el-descriptions :column="1" border>
          <el-descriptions-item label="设备 ID">{{ currentDevice.device_id }}</el-descriptions-item>
          <el-descriptions-item label="设备名称">{{ currentDevice.name }}</el-descriptions-item>
          <el-descriptions-item label="API Key">
            <div class="detail-row">
              <el-input
                v-model="currentDevice.api_key"
                type="password"
                show-password
                readonly
                class="flex-1"
              />
              <el-button type="primary" @click="copyApiKey(currentDevice.api_key)">
                <el-icon><CopyDocument /></el-icon>
                复制
              </el-button>
            </div>
            <div class="form-hint">设备使用此 API Key 访问系统</div>
          </el-descriptions-item>
          <el-descriptions-item label="可用状态">
            <el-tag :type="currentDevice.is_enabled ? 'success' : 'danger'">
              {{ currentDevice.is_enabled ? '可用' : '已禁用' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="在线状态">
            <el-tag :type="currentDevice.online ? 'success' : 'info'">
              {{ currentDevice.online ? '在线' : '离线' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="设备类型">{{ formatDeviceType(currentDevice.device_type) }}</el-descriptions-item>
          <el-descriptions-item label="渲染规格">
            <div class="render-profile-row">
              <el-select
                v-if="currentDevice.device_type === 'embedded'"
                v-model="renderProfileDraft"
                placeholder="选择渲染规格"
                class="render-profile-select"
              >
                <el-option
                  v-for="profile in renderProfiles"
                  :key="profile.name"
                  :label="profile.display_name"
                  :value="profile.name"
                />
              </el-select>
              <span v-else>{{ formatRenderProfile(currentDevice.render_profile) }}</span>
              <el-button
                v-if="currentDevice.device_type === 'embedded'"
                type="primary"
                @click="saveRenderProfile"
              >
                保存规格
              </el-button>
            </div>
          </el-descriptions-item>
          <el-descriptions-item label="IP 地址">{{ currentDevice.ip_address || '-' }}</el-descriptions-item>
          <el-descriptions-item label="最后请求">{{ formatTime(currentDevice.last_seen) }}</el-descriptions-item>
          <el-descriptions-item label="创建时间">{{ formatTime(currentDevice.created_at) }}</el-descriptions-item>
        </el-descriptions>

        <!-- 最近展示记录（仅展示类终端查询展示） -->
        <div v-if="isDisplayDevice(currentDevice.device_type)" class="display-history-section">
          <div class="display-history-header">
            <span class="display-history-title">最近展示记录</span>
            <span class="display-history-count" v-if="displayRecordsTotal > 0">共 {{ displayRecordsTotal }} 条</span>
          </div>

          <el-skeleton v-if="displayRecordsLoading" :rows="3" animated />
          <div v-else-if="displayRecordsUnavailable" class="display-history-empty">
            当前服务端暂未启用单设备展示记录查询
          </div>
          <el-empty v-else-if="displayRecords.length === 0" description="暂无展示记录" :image-size="60" />
          <div v-else class="display-history-list">
            <div
              v-for="record in displayRecords"
              :key="record.id"
              class="display-history-item"
              @click="gotoPhoto(record.photo_id)"
            >
              <el-image
                :src="getPhotoThumbnailUrl(record.photo_id)"
                fit="cover"
                class="display-history-thumb"
              />
              <div class="display-history-meta">
                <div class="display-history-caption">
                  {{ record.photo_caption || record.photo_file_name || `Photo #${record.photo_id}` }}
                </div>
                <div class="display-history-sub">
                  <span>{{ formatTime(record.displayed_at) }}</span>
                  <span v-if="record.photo_location"> · {{ record.photo_location }}</span>
                  <span> · {{ formatTriggerType(record.trigger_type) }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import SectionHeader from '@/components/SectionHeader.vue'
import { deviceApi, type CreateDeviceRequest, type CreateDeviceResponse } from '@/api/device'
import { dailyDisplayApi, type RenderProfileOption } from '@/api/display'
import type { Device, DeviceDisplayRecordItem, DeviceStats } from '@/types/device'
import dayjs from 'dayjs'
import { Monitor, CircleCheck, Cpu, List, Refresh, Plus, CopyDocument } from '@element-plus/icons-vue'

const router = useRouter()

const DISPLAY_DEVICE_TYPES = new Set(['embedded', 'mobile', 'web'])
const isDisplayDevice = (type?: string) => DISPLAY_DEVICE_TYPES.has(type || 'embedded')

const devices = ref<Device[]>([])
const stats = ref<DeviceStats | null>(null)
const renderProfiles = ref<RenderProfileOption[]>([])
const loading = ref(false)
const currentPage = ref(1)
const pageSize = ref(20)
const total = ref(0)
const deviceCategoryFilter = ref<'all' | 'display' | 'client'>('all')

const detailVisible = ref(false)
const currentDevice = ref<Device | null>(null)
const renderProfileDraft = ref('')

const displayRecords = ref<DeviceDisplayRecordItem[]>([])
const displayRecordsTotal = ref(0)
const displayRecordsLoading = ref(false)
const displayRecordsUnavailable = ref(false)

const displayTotalCount = computed(() => {
  const byType = stats.value?.by_type
  if (byType) {
    return (byType.embedded || 0) + (byType.mobile || 0) + (byType.web || 0)
  }
  return devices.value.filter(d => isDisplayDevice(d.device_type)).length
})

const clientTotalCount = computed(() => {
  const byType = stats.value?.by_type
  if (byType) {
    return (byType.offline || 0) + (byType.service || 0)
  }
  return devices.value.filter(d => !isDisplayDevice(d.device_type)).length
})

const displayOnlineCount = computed(() =>
  devices.value.filter(d => isDisplayDevice(d.device_type) && d.online).length
)

const clientOnlineCount = computed(() =>
  devices.value.filter(d => !isDisplayDevice(d.device_type) && d.online).length
)

const visibleDevices = computed(() => {
  if (deviceCategoryFilter.value === 'display') {
    return devices.value.filter(d => isDisplayDevice(d.device_type))
  }
  if (deviceCategoryFilter.value === 'client') {
    return devices.value.filter(d => !isDisplayDevice(d.device_type))
  }
  return devices.value
})

const createDialogVisible = ref(false)
const creating = ref(false)
const createFormRef = ref()
const createForm = reactive<CreateDeviceRequest>({
  name: '',
  device_type: 'embedded',
  description: '',
  render_profile: '',
})

const apiKeyDialogVisible = ref(false)
const createdDevice = ref<CreateDeviceResponse | null>(null)

const formatTime = (time?: string) => {
  if (!time) return '-'
  return dayjs(time).format('YYYY-MM-DD HH:mm:ss')
}

const formatTriggerType = (trigger?: string) => {
  switch (trigger) {
    case 'scheduled': return '定时切换'
    case 'manual': return '手动触发'
    case 'boot': return '开机加载'
    default: return trigger || '-'
  }
}

const getPhotoThumbnailUrl = (photoId: number) => {
  const baseUrl = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1'
  return `${baseUrl}/photos/${photoId}/thumbnail`
}

const gotoPhoto = (photoId: number) => {
  detailVisible.value = false
  router.push(`/photos/${photoId}`)
}

const loadDevices = async () => {
  loading.value = true
  try {
    const requestedSize = deviceCategoryFilter.value === 'all' ? pageSize.value : 100
    const res = await deviceApi.getList({
      page: deviceCategoryFilter.value === 'all' ? currentPage.value : 1,
      page_size: requestedSize,
    })
    devices.value = res.data?.data?.items || []
    total.value = res.data?.data?.total || 0
  } catch (error: any) {
    ElMessage.error(error.message || '加载设备列表失败')
  } finally {
    loading.value = false
  }
}

const handleCategoryChange = () => {
  currentPage.value = 1
  void loadDevices()
}

const refreshAll = async () => {
  await Promise.all([loadDevices(), loadStats()])
}

const loadRenderProfiles = async () => {
  try {
    renderProfiles.value = await dailyDisplayApi.getRenderProfiles()
    if (!createForm.render_profile) {
      const defaultProfile = renderProfiles.value.find((profile) => profile.default_for_device)
      createForm.render_profile = defaultProfile?.name || renderProfiles.value[0]?.name || ''
    }
  } catch (error) {
    console.error('Failed to load render profiles:', error)
  }
}

const loadStats = async () => {
  try {
    const res = await deviceApi.getStats()
    stats.value = res.data?.data || null
  } catch (error) {
    console.error('Failed to load device stats:', error)
  }
}

const openCreateDialog = () => {
  createForm.name = ''
  createForm.device_type = 'embedded'
  createForm.description = ''
  createForm.render_profile = renderProfiles.value.find((profile) => profile.default_for_device)?.name || renderProfiles.value[0]?.name || ''
  createDialogVisible.value = true
}

const formatDeviceType = (type?: string) => {
  const typeMap: Record<string, string> = {
    embedded: '嵌入式',
    mobile: '移动端',
    web: 'Web',
    offline: '离线程序',
    service: '服务',
  }
  return typeMap[type || ''] || type || '-'
}

const formatRenderProfile = (profileName?: string) => {
  if (!profileName) return '-'
  return renderProfiles.value.find((profile) => profile.name === profileName)?.display_name || profileName
}

const createDevice = async () => {
  if (!createForm.name) {
    ElMessage.warning('请填写设备名称')
    return
  }

  const payload: CreateDeviceRequest = {
    ...createForm,
    render_profile: createForm.device_type === 'embedded' ? createForm.render_profile : undefined,
  }

  creating.value = true
  try {
    const res = await deviceApi.create(payload)
    if (res.data?.data) {
      createdDevice.value = res.data.data
      createDialogVisible.value = false
      apiKeyDialogVisible.value = true
      ElMessage.success('设备创建成功')
      await Promise.all([loadDevices(), loadStats()])
    }
  } catch (error: any) {
    ElMessage.error(error.message || '创建设备失败')
  } finally {
    creating.value = false
  }
}

const toggleEnabled = async (row: Device, enabled: boolean) => {
  try {
    await deviceApi.updateEnabled(row.id, enabled)
    ElMessage.success(enabled ? '设备已启用' : '设备已禁用')
    row.is_enabled = enabled
  } catch (error: any) {
    ElMessage.error(error.message || '操作失败')
    row.is_enabled = !enabled
  }
}

const closeApiKeyDialog = () => {
  apiKeyDialogVisible.value = false
  createdDevice.value = null
}

const deleteDevice = async (row: Device) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除设备「${row.name || row.device_id}」吗？此操作不可恢复！`,
      '确认删除',
      {
        type: 'warning',
        confirmButtonText: '确认删除',
        cancelButtonText: '取消',
      }
    )

    await deviceApi.delete(row.id)
    ElMessage.success('删除成功')
    await Promise.all([loadDevices(), loadStats()])
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '删除失败')
    }
  }
}

const loadDeviceDisplayRecords = async (deviceId: string) => {
  displayRecordsLoading.value = true
  displayRecordsUnavailable.value = false
  displayRecords.value = []
  displayRecordsTotal.value = 0
  try {
    const res = await deviceApi.getDisplayRecords(deviceId, { page: 1, page_size: 8 })
    displayRecords.value = res.data?.data?.items || []
    displayRecordsTotal.value = res.data?.data?.total || 0
  } catch (error: any) {
    if (error?.response?.status === 404) {
      displayRecordsUnavailable.value = true
    }
  } finally {
    displayRecordsLoading.value = false
  }
}

const viewDevice = async (deviceId: string) => {
  try {
    const res = await deviceApi.getById(deviceId)
    currentDevice.value = res.data?.data || null
    renderProfileDraft.value = currentDevice.value?.render_profile || ''
    detailVisible.value = true
    if (currentDevice.value && isDisplayDevice(currentDevice.value.device_type)) {
      void loadDeviceDisplayRecords(deviceId)
    }
  } catch (error: any) {
    ElMessage.error(error.message || '加载设备详情失败')
  }
}

const saveRenderProfile = async () => {
  if (!currentDevice.value?.id || !renderProfileDraft.value) return
  try {
    await deviceApi.updateRenderProfile(currentDevice.value.id, renderProfileDraft.value)
    currentDevice.value.render_profile = renderProfileDraft.value
    const target = devices.value.find((item) => item.id === currentDevice.value?.id)
    if (target) target.render_profile = renderProfileDraft.value
    ElMessage.success('渲染规格已更新')
  } catch (error: any) {
    ElMessage.error(error.message || '更新渲染规格失败')
  }
}

const copyApiKey = async (apiKey?: string) => {
  if (!apiKey) {
    ElMessage.warning('API Key 不存在')
    return
  }
  try {
    await navigator.clipboard.writeText(apiKey)
    ElMessage.success('API Key 已复制到剪贴板')
  } catch {
    const textarea = document.createElement('textarea')
    textarea.value = apiKey
    document.body.appendChild(textarea)
    textarea.select()
    document.execCommand('copy')
    document.body.removeChild(textarea)
    ElMessage.success('API Key 已复制到剪贴板')
  }
}

onMounted(async () => {
  await Promise.all([loadRenderProfiles(), loadDevices(), loadStats()])
})
</script>

<style scoped>
.devices-page {
  padding: var(--spacing-xl);
}

.form-hint {
  font-size: 12px;
  color: var(--color-text-tertiary);
  margin-top: 4px;
}

.stat-hint {
  margin-top: 8px;
  font-size: 12px;
  color: var(--color-text-tertiary);
}

.stat-suffix {
  font-size: var(--font-size-sm);
  color: var(--color-text-tertiary);
}

.last-request-time {
  white-space: nowrap;
}

.stats-row {
  margin-bottom: 20px;
}

.stats-row .el-col {
  margin-bottom: 12px;
}

.success-icon {
  color: #67c23a;
}

.info-icon {
  color: var(--color-info);
}

.enabled-switch {
  --el-switch-on-color: #67c23a;
}

.action-link {
  color: var(--color-primary);
}

.list-header-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}

.devices-list-card :deep(.el-card__body) {
  padding: var(--spacing-md);
}

.devices-list-card > :deep(.section-header) {
  margin-bottom: var(--spacing-md);
}

.devices-table {
  border-radius: var(--radius-sm);
  overflow: hidden;
}

.devices-table :deep(.el-table__header) {
  background: var(--color-bg-secondary);
}

.devices-table :deep(th.el-table__cell) {
  font-size: var(--font-size-xs);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-secondary);
}

.devices-table :deep(td.el-table__cell) {
  font-size: var(--font-size-xs);
  color: var(--color-text-primary);
}

.devices-table :deep(.cell) {
  line-height: 1.6;
}

.pagination-wrapper {
  margin-top: 20px;
  text-align: center;
}

.api-key-alert {
  margin-bottom: 20px;
}

.render-profile-row {
  display: flex;
  gap: 12px;
  align-items: center;
}

.render-profile-select {
  width: 320px;
}

.full-width {
  width: 100%;
}

.api-key-row {
  display: flex;
  gap: 12px;
}

.detail-row {
  display: flex;
  align-items: center;
  gap: 12px;
}

.flex-1 {
  flex: 1;
}

.display-history-section {
  margin-top: 20px;
  padding-top: 16px;
  border-top: 1px solid var(--color-border);
}

.display-history-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}

.display-history-title {
  font-size: 14px;
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
}

.display-history-count,
.display-history-empty {
  font-size: 12px;
  color: var(--color-text-tertiary);
}

.display-history-list {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  max-height: 280px;
  overflow-y: auto;
}

.display-history-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px;
  border-radius: 10px;
  border: 1px solid var(--color-border);
  background: var(--color-bg-secondary);
  cursor: pointer;
  transition: border-color var(--transition-fast);
}

.display-history-item:hover {
  border-color: var(--color-primary);
}

.display-history-thumb {
  width: 48px;
  height: 48px;
  border-radius: 6px;
  flex-shrink: 0;
}

.display-history-meta {
  min-width: 0;
  flex: 1;
}

.display-history-caption {
  font-size: 13px;
  font-weight: var(--font-weight-medium);
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.display-history-sub {
  font-size: 11px;
  color: var(--color-text-tertiary);
  margin-top: 2px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

@media (max-width: 640px) {
  .display-history-list {
    grid-template-columns: 1fr;
  }
}
</style>
