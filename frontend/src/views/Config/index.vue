<template>
  <div class="config-page">
    <el-tabs v-model="activeTab" class="config-tabs" @tab-change="handleTabChange">
      <!-- Tab 1: AI 服务 -->
      <el-tab-pane label="AI 服务" name="ai">
        <el-card shadow="never" class="config-card">
          <template #header>
            <SectionHeader :icon="Cpu" title="AI 分析服务配置">
              <template #actions>
                <el-button type="primary" @click="handleSaveAIConfig" :loading="savingAI">
                  <el-icon><Check /></el-icon>
                  保存配置
                </el-button>
              </template>
            </SectionHeader>
          </template>

          <div v-loading="loadingAI">
            <el-form :model="aiConfig" label-width="140px" class="ai-form">
              <el-form-item label="主要提供商">
                <el-select v-model="aiConfig.provider" placeholder="选择 AI 提供商" class="full-width">
                  <el-option value="" label="未配置">
                    <div class="provider-option">
                      <span>未配置</span>
                      <el-tag size="small" type="info">禁用 AI</el-tag>
                    </div>
                  </el-option>
                  <el-option value="qwen" label="通义千问 (Qwen)">
                    <div class="provider-option">
                      <span>通义千问 (Qwen)</span>
                      <el-tag size="small" type="success">推荐</el-tag>
                    </div>
                  </el-option>
                  <el-option value="openai" label="OpenAI (Compatible)">
                    <div class="provider-option">
                      <span>OpenAI (Compatible)</span>
                      <el-tag size="small">Chat Completions</el-tag>
                    </div>
                  </el-option>
                  <el-option value="openai_responses" label="OpenAI (Responses)">
                    <div class="provider-option">
                      <span>OpenAI (Responses)</span>
                      <el-tag size="small">GPT-5</el-tag>
                    </div>
                  </el-option>
                  <el-option value="ollama" label="Ollama (本地)">
                    <div class="provider-option">
                      <span>Ollama (本地)</span>
                      <el-tag size="small" type="warning">免费</el-tag>
                    </div>
                  </el-option>
                  <el-option value="vllm" label="vLLM (自部署)">
                    <div class="provider-option">
                      <span>vLLM (自部署)</span>
                      <el-tag size="small" type="warning">自部署</el-tag>
                    </div>
                  </el-option>
                  <el-option value="hybrid" label="混合模式">
                    <div class="provider-option">
                      <span>混合模式</span>
                      <el-tag size="small" type="info">主备切换</el-tag>
                    </div>
                  </el-option>
                </el-select>
                <div class="form-hint">AI 提供商用于照片内容分析和标签生成</div>
              </el-form-item>

              <el-divider content-position="left">全局设置</el-divider>

              <el-form-item label="温度参数">
                <el-slider v-model="aiConfig.temperature" :min="0" :max="1" :step="0.1" show-input class="slider-width-md" />
                <div class="form-hint">较低的值产生更一致的结果，较高的值产生更多样化的结果</div>
              </el-form-item>

              <el-form-item label="超时时间">
                <el-input-number v-model="aiConfig.timeout" :min="10" :max="300" class="input-number-width-sm" />
                <span class="unit-label">秒</span>
              </el-form-item>

              <template v-if="aiConfig.provider === 'hybrid'">
                <el-divider content-position="left">
                  <el-icon><Cpu /></el-icon>
                  混合模式配置
                </el-divider>

                <el-form-item label="主提供商">
                  <el-select v-model="aiConfig.hybrid_primary" placeholder="选择主提供商" class="full-width">
                    <el-option value="qwen" label="通义千问 (Qwen)" />
                    <el-option value="openai" label="OpenAI (Compatible)" />
                    <el-option value="openai_responses" label="OpenAI (Responses)" />
                    <el-option value="ollama" label="Ollama" />
                    <el-option value="vllm" label="vLLM" />
                  </el-select>
                </el-form-item>

                <el-form-item label="备用提供商">
                  <el-select v-model="aiConfig.hybrid_fallback" placeholder="选择备用提供商" class="full-width">
                    <el-option value="" label="无备用" />
                    <el-option value="qwen" label="通义千问 (Qwen)" />
                    <el-option value="openai" label="OpenAI (Compatible)" />
                    <el-option value="openai_responses" label="OpenAI (Responses)" />
                    <el-option value="ollama" label="Ollama" />
                    <el-option value="vllm" label="vLLM" />
                  </el-select>
                </el-form-item>

                <el-form-item label="失败自动切换">
                  <el-switch v-model="aiConfig.hybrid_retry_on_error" />
                  <div class="form-hint">主提供商失败时自动切换到备用提供商</div>
                </el-form-item>
              </template>

              <template v-for="providerId in activeAIProviderIds" :key="`active-${providerId}`">
                <el-divider content-position="left">
                  <el-icon><Cpu /></el-icon>
                  {{ aiProviderLabels[providerId] }}
                </el-divider>
                <AIProviderFields
                  :provider-id="providerId"
                  :ai-config="aiConfig"
                  v-model:qwen-selection="qwenModelSelection"
                  v-model:open-a-i-selection="openAIModelSelection"
                  v-model:open-a-i-responses-selection="openAIResponsesModelSelection"
                  @qwen-change="handleQwenModelSelectionChange"
                  @openai-change="handleOpenAIModelSelectionChange"
                  @openai-responses-change="handleOpenAIResponsesModelSelectionChange"
                />
              </template>

              <el-collapse v-if="inactiveAIProviderIds.length > 0" v-model="expandedOtherAI" class="other-providers-collapse">
                <el-collapse-item name="other" title="其他 AI 提供商参数（备用 / 预配置）">
                  <template v-for="providerId in inactiveAIProviderIds" :key="`inactive-${providerId}`">
                    <el-divider content-position="left">
                      <el-icon><Cpu /></el-icon>
                      {{ aiProviderLabels[providerId] }}
                    </el-divider>
                    <AIProviderFields
                      :provider-id="providerId"
                      :ai-config="aiConfig"
                      v-model:qwen-selection="qwenModelSelection"
                      v-model:open-a-i-selection="openAIModelSelection"
                      v-model:open-a-i-responses-selection="openAIResponsesModelSelection"
                      @qwen-change="handleQwenModelSelectionChange"
                      @openai-change="handleOpenAIModelSelectionChange"
                      @openai-responses-change="handleOpenAIResponsesModelSelectionChange"
                    />
                  </template>
                </el-collapse-item>
              </el-collapse>

              <el-alert title="配置提示" type="info" :closable="false" class="section-alert">
                <template #default>
                  <div>AI 配置保存后立即生效，无需重启服务。</div>
                  <div class="hint-block">
                    <strong>推荐配置：</strong>
                    <ul class="info-list compact">
                      <li>日常使用：通义千问 (性价比高，¥0.004/张)</li>
                      <li>高质量分析：OpenAI (Responses) + gpt-5.4</li>
                      <li>免费方案：Ollama + llava (本地运行)</li>
                    </ul>
                  </div>
                </template>
              </el-alert>
            </el-form>
          </div>
        </el-card>
      </el-tab-pane>

      <!-- Tab 2: AI 提示词 -->
      <el-tab-pane label="AI 提示词" name="prompts">
        <el-card shadow="never" class="config-card prompt-card">
          <template #header>
            <SectionHeader :icon="Document" title="AI 提示词配置">
              <template #actions>
                <div class="header-actions">
                  <el-button @click="handleResetPrompts" :loading="resettingPrompts">
                    <el-icon><RefreshLeft /></el-icon>
                    恢复默认
                  </el-button>
                  <el-button type="primary" @click="handleSavePromptConfig" :loading="savingPrompts">
                    <el-icon><Check /></el-icon>
                    保存配置
                  </el-button>
                </div>
              </template>
            </SectionHeader>
          </template>

          <div v-loading="loadingPrompts">
            <el-form :model="promptConfig" label-width="120px" class="prompt-form">
              <el-form-item label="分析提示词">
                <div class="prompt-textarea-wrapper">
                  <el-input v-model="promptConfig.analysis_prompt" type="textarea" :rows="8" placeholder="输入 AI 照片分析的提示词..." />
                  <div class="prompt-description">用于第一次会话，指导 AI 分析照片内容、分类、评分等</div>
                </div>
              </el-form-item>

              <el-form-item label="文案生成提示词">
                <div class="prompt-textarea-wrapper">
                  <el-input v-model="promptConfig.caption_prompt" type="textarea" :rows="8" placeholder="输入 AI 生成照片文案的提示词..." />
                  <div class="prompt-description">用于第二次会话，指导 AI 为照片生成创意旁白短句</div>
                </div>
              </el-form-item>

              <el-form-item label="批量分析提示词">
                <div class="prompt-textarea-wrapper">
                  <el-input v-model="promptConfig.batch_prompt" type="textarea" :rows="6" placeholder="输入批量分析的提示词..." />
                  <div class="prompt-description">仅用于支持批量分析的 provider（如 Qwen），包含 %d 占位符表示照片数量</div>
                </div>
              </el-form-item>

              <el-alert title="提示词配置说明" type="info" :closable="false" class="section-alert">
                <template #default>
                  <ul class="info-list">
                    <li>修改提示词后，新的分析将使用新的提示词</li>
                    <li>已分析的照片不会自动重新分析</li>
                    <li>提示词为空时将使用系统默认值</li>
                    <li>批量分析提示词需要包含 <code>%d</code> 占位符表示照片数量</li>
                  </ul>
                </template>
              </el-alert>
            </el-form>
          </div>
        </el-card>
      </el-tab-pane>

      <!-- Tab 3: GPS 解析 -->
      <el-tab-pane label="GPS 解析" name="geocode">
        <el-card shadow="never" class="config-card">
          <template #header>
            <SectionHeader :icon="Location" title="GPS 逆地理编码配置">
              <template #actions>
                <el-button type="primary" @click="handleSaveGeocodeConfig" :loading="savingGeocode">
                  <el-icon><Check /></el-icon>
                  保存配置
                </el-button>
              </template>
            </SectionHeader>
          </template>

          <div v-loading="loadingGeocode">
            <el-form :model="geocodeConfig" label-width="140px" class="geocode-form">
              <el-form-item label="主要提供商">
                <el-select v-model="geocodeConfig.provider" placeholder="选择主要提供商" class="full-width">
                  <el-option value="offline" label="离线数据库 (Offline)">
                    <div class="provider-option">
                      <span>离线数据库 (Offline)</span>
                      <el-tag size="small" type="success">最快</el-tag>
                    </div>
                  </el-option>
                  <el-option value="amap" label="高德地图 (AMap)">
                    <div class="provider-option">
                      <span>高德地图 (AMap)</span>
                      <el-tag size="small">中国优选</el-tag>
                    </div>
                  </el-option>
                  <el-option value="nominatim" label="OpenStreetMap (Nominatim)">
                    <div class="provider-option">
                      <span>OpenStreetMap (Nominatim)</span>
                      <el-tag size="small" type="info">全球覆盖</el-tag>
                    </div>
                  </el-option>
                  <el-option value="weibo" label="微博地图RGC (Weibo)">
                    <div class="provider-option">
                      <span>微博地图RGC (Weibo)</span>
                      <el-tag size="small" type="warning">国内+海外</el-tag>
                    </div>
                  </el-option>
                </el-select>
                <div class="form-hint">当前使用的地理编码服务提供商，优先级最高</div>
              </el-form-item>

              <el-form-item label="备用提供商">
                <el-select v-model="geocodeConfig.fallback" placeholder="选择备用提供商" class="full-width">
                  <el-option value="" label="无备用" />
                  <el-option value="offline" label="离线数据库 (Offline)" />
                  <el-option value="amap" label="高德地图 (AMap)" />
                  <el-option value="nominatim" label="OpenStreetMap (Nominatim)" />
                  <el-option value="weibo" label="微博地图RGC (Weibo)" />
                </el-select>
                <div class="form-hint">主提供商失败时自动切换到备用提供商</div>
              </el-form-item>

              <el-divider content-position="left">缓存设置</el-divider>

              <el-form-item label="启用缓存">
                <el-switch v-model="geocodeConfig.cache_enabled" />
                <div class="form-hint">缓存可大幅提升性能，相同坐标不会重复查询</div>
              </el-form-item>

              <el-form-item label="缓存有效期" v-if="geocodeConfig.cache_enabled">
                <el-input-number
                  v-model="geocodeConfig.cache_ttl"
                  :min="3600"
                  :max="604800"
                  :step="3600"
                  class="input-number-width-lg"
                />
                <span class="unit-label">秒 ({{ Math.floor(geocodeConfig.cache_ttl / 3600) }} 小时)</span>
                <div class="form-hint">缓存数据保留时长，默认 24 小时</div>
              </el-form-item>

              <template v-for="geoId in activeGeocodeProviderIds" :key="`active-geo-${geoId}`">
                <el-divider content-position="left">
                  <el-icon><Location /></el-icon>
                  {{ geocodeProviderLabels[geoId] }}
                </el-divider>
                <GeocodeProviderFields :geo-id="geoId" :geocode-config="geocodeConfig" show-details />
              </template>

              <el-collapse v-if="inactiveGeocodeProviderIds.length > 0" v-model="expandedOtherGeocode" class="other-providers-collapse">
                <el-collapse-item name="other" title="其他地理编码提供商参数（备用 / 预配置）">
                  <template v-for="geoId in inactiveGeocodeProviderIds" :key="`inactive-geo-${geoId}`">
                    <el-divider content-position="left">
                      <el-icon><Location /></el-icon>
                      {{ geocodeProviderLabels[geoId] }}
                    </el-divider>
                    <GeocodeProviderFields :geo-id="geoId" :geocode-config="geocodeConfig" />
                  </template>
                </el-collapse-item>
              </el-collapse>
            </el-form>
          </div>
        </el-card>
      </el-tab-pane>

      <!-- Tab 4: 危险操作 -->
      <el-tab-pane name="danger">
        <template #label>
          <span class="danger-tab-label">
            <el-icon><Warning /></el-icon>
            危险操作
          </span>
        </template>
        <DangerResetPanel />
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import SectionHeader from '@/components/SectionHeader.vue'
import AIProviderFields from './AIProviderFields.vue'
import GeocodeProviderFields from './GeocodeProviderFields.vue'
import DangerResetPanel from './DangerResetPanel.vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { configApi, promptApi, type GeocodeConfig, type AIConfig, type PromptConfig, defaultPrompts } from '@/api/config'
import { Document, RefreshLeft, Check, Location, Cpu, Warning } from '@element-plus/icons-vue'

type ConfigTab = 'ai' | 'prompts' | 'geocode' | 'danger'
const VALID_TABS: ConfigTab[] = ['ai', 'prompts', 'geocode', 'danger']

const route = useRoute()
const router = useRouter()

const resolveTab = (raw: unknown): ConfigTab => {
  const val = typeof raw === 'string' ? raw : ''
  return VALID_TABS.includes(val as ConfigTab) ? (val as ConfigTab) : 'ai'
}

const activeTab = ref<ConfigTab>(resolveTab(route.query.tab))

watch(() => route.query.tab, (nextTab) => {
  const resolved = resolveTab(nextTab)
  if (resolved !== activeTab.value) {
    activeTab.value = resolved
  }
})

const handleTabChange = (tabName: string | number) => {
  const tab = resolveTab(tabName)
  router.replace({ query: { ...route.query, tab } })
}

const allAIProviders = ['qwen', 'openai', 'openai_responses', 'ollama', 'vllm'] as const
type AIProviderId = typeof allAIProviders[number]

const aiProviderLabels: Record<AIProviderId, string> = {
  qwen: '通义千问 (Qwen) 配置',
  openai: 'OpenAI (Compatible) 配置',
  openai_responses: 'OpenAI (Responses) 配置',
  ollama: 'Ollama (本地) 配置',
  vllm: 'vLLM (自部署) 配置',
}

const expandedOtherAI = ref<string[]>([])

const activeAIProviderIds = computed<AIProviderId[]>(() => {
  const active = new Set<AIProviderId>()
  if (aiConfig.value.provider === 'hybrid') {
    if (allAIProviders.includes(aiConfig.value.hybrid_primary as AIProviderId)) {
      active.add(aiConfig.value.hybrid_primary as AIProviderId)
    }
    if (allAIProviders.includes(aiConfig.value.hybrid_fallback as AIProviderId)) {
      active.add(aiConfig.value.hybrid_fallback as AIProviderId)
    }
  } else if (allAIProviders.includes(aiConfig.value.provider as AIProviderId)) {
    active.add(aiConfig.value.provider as AIProviderId)
  }
  return Array.from(active)
})

const inactiveAIProviderIds = computed<AIProviderId[]>(() =>
  allAIProviders.filter((id) => !activeAIProviderIds.value.includes(id))
)

const allGeocodeProviders = ['weibo', 'amap', 'nominatim', 'offline'] as const
type GeocodeProviderId = typeof allGeocodeProviders[number]

const geocodeProviderLabels: Record<GeocodeProviderId, string> = {
  amap: '高德地图 (AMap) 配置',
  nominatim: 'Nominatim (OpenStreetMap) 配置',
  weibo: '微博地图RGC (Weibo) 配置',
  offline: '离线数据库配置',
}

const expandedOtherGeocode = ref<string[]>([])

const geocodeConfig = ref<GeocodeConfig>({
  provider: 'offline',
  fallback: 'nominatim',
  cache_enabled: true,
  cache_ttl: 86400,
  amap_api_key: '',
  amap_timeout: 10,
  nominatim_endpoint: 'https://nominatim.openstreetmap.org/reverse',
  nominatim_timeout: 10,
  offline_max_distance: 100,
  weibo_api_key: '',
  weibo_timeout: 10,
})
const loadingGeocode = ref(false)
const savingGeocode = ref(false)

const activeGeocodeProviderIds = computed<GeocodeProviderId[]>(() => {
  const active = new Set<GeocodeProviderId>()
  if (allGeocodeProviders.includes(geocodeConfig.value.provider as GeocodeProviderId)) {
    active.add(geocodeConfig.value.provider as GeocodeProviderId)
  }
  if (allGeocodeProviders.includes(geocodeConfig.value.fallback as GeocodeProviderId)) {
    active.add(geocodeConfig.value.fallback as GeocodeProviderId)
  }
  return Array.from(active)
})

const inactiveGeocodeProviderIds = computed<GeocodeProviderId[]>(() =>
  allGeocodeProviders.filter((id) => !activeGeocodeProviderIds.value.includes(id))
)

const aiConfig = ref<AIConfig>(configApi.getDefaultAIConfig())
const loadingAI = ref(false)
const savingAI = ref(false)
const qwenPresetModels = ['qwen-vl-max', 'qwen-vl-plus', 'qwen3.5-flash', 'qwen3.5-plus', 'qwen3-vl-plus', 'qwen3-vl-flash']
const openAIPresetModels = ['gpt-4-vision-preview', 'gpt-4o', 'gpt-4o-mini']
const openAIResponsesPresetModels = ['gpt-5.5', 'gpt-5.4', 'gpt-5.4-mini']
const qwenModelSelection = ref('qwen-vl-max')
const openAIModelSelection = ref('gpt-4-vision-preview')
const openAIResponsesModelSelection = ref('gpt-5.4')

const syncAIModelSelections = () => {
  qwenModelSelection.value = qwenPresetModels.includes(aiConfig.value.qwen_model) ? aiConfig.value.qwen_model : '__custom__'
  openAIModelSelection.value = openAIPresetModels.includes(aiConfig.value.openai_model) ? aiConfig.value.openai_model : '__custom__'
  openAIResponsesModelSelection.value = openAIResponsesPresetModels.includes(aiConfig.value.openai_responses_model) ? aiConfig.value.openai_responses_model : '__custom__'
}

const handleQwenModelSelectionChange = (value: string) => {
  if (value !== '__custom__') {
    aiConfig.value.qwen_model = value
  } else if (qwenPresetModels.includes(aiConfig.value.qwen_model)) {
    aiConfig.value.qwen_model = ''
  }
}

const handleOpenAIModelSelectionChange = (value: string) => {
  if (value !== '__custom__') {
    aiConfig.value.openai_model = value
  } else if (openAIPresetModels.includes(aiConfig.value.openai_model)) {
    aiConfig.value.openai_model = ''
  }
}

const handleOpenAIResponsesModelSelectionChange = (value: string) => {
  if (value !== '__custom__') {
    aiConfig.value.openai_responses_model = value
  } else if (openAIResponsesPresetModels.includes(aiConfig.value.openai_responses_model)) {
    aiConfig.value.openai_responses_model = ''
  }
}

const promptConfig = ref<PromptConfig>({ ...defaultPrompts })
const loadingPrompts = ref(false)
const savingPrompts = ref(false)
const resettingPrompts = ref(false)

const loadGeocodeConfig = async () => {
  loadingGeocode.value = true
  try {
    geocodeConfig.value = await configApi.getGeocodeConfig()
  } catch {
    ElMessage.error('加载地理编码配置失败')
  } finally {
    loadingGeocode.value = false
  }
}

const handleSaveGeocodeConfig = async () => {
  savingGeocode.value = true
  try {
    await configApi.updateGeocodeConfig(geocodeConfig.value)
    ElMessage.success('地理编码配置保存成功')
  } catch (error: any) {
    ElMessage.error('保存失败: ' + (error.message || '未知错误'))
  } finally {
    savingGeocode.value = false
  }
}

const loadAIConfig = async () => {
  loadingAI.value = true
  try {
    aiConfig.value = await configApi.getAIConfig()
    syncAIModelSelections()
  } catch {
    ElMessage.error('加载 AI 配置失败')
  } finally {
    loadingAI.value = false
  }
}

const handleSaveAIConfig = async () => {
  if (qwenModelSelection.value === '__custom__' && !aiConfig.value.qwen_model.trim()) {
    ElMessage.warning('请输入自定义千问模型名')
    return
  }
  if (openAIModelSelection.value === '__custom__' && !aiConfig.value.openai_model.trim()) {
    ElMessage.warning('请输入自定义 OpenAI 模型名')
    return
  }
  if (openAIResponsesModelSelection.value === '__custom__' && !aiConfig.value.openai_responses_model.trim()) {
    ElMessage.warning('请输入自定义 Responses 模型名')
    return
  }

  savingAI.value = true
  try {
    await configApi.updateAIConfig(aiConfig.value)
    ElMessage.success('AI 配置保存成功，已立即生效')
  } catch (error: any) {
    ElMessage.error('保存失败: ' + (error.message || '未知错误'))
  } finally {
    savingAI.value = false
  }
}

const loadPromptConfig = async () => {
  loadingPrompts.value = true
  try {
    promptConfig.value = await promptApi.getPromptConfig()
  } catch {
    ElMessage.error('加载提示词配置失败')
  } finally {
    loadingPrompts.value = false
  }
}

const handleSavePromptConfig = async () => {
  savingPrompts.value = true
  try {
    await promptApi.updatePromptConfig(promptConfig.value)
    ElMessage.success('提示词配置保存成功')
  } catch (error: any) {
    ElMessage.error('保存失败: ' + (error.message || '未知错误'))
  } finally {
    savingPrompts.value = false
  }
}

const handleResetPrompts = async () => {
  try {
    await ElMessageBox.confirm(
      '确定要恢复默认提示词吗？这将覆盖当前的自定义提示词。',
      '确认恢复默认',
      {
        type: 'warning',
        confirmButtonText: '恢复默认',
        cancelButtonText: '取消',
      }
    )

    resettingPrompts.value = true
    promptConfig.value = await promptApi.resetPromptConfig()
    ElMessage.success('已恢复默认提示词')
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('恢复失败: ' + (error.message || '未知错误'))
    }
  } finally {
    resettingPrompts.value = false
  }
}

onMounted(() => {
  loadGeocodeConfig()
  loadAIConfig()
  loadPromptConfig()
})
</script>

<style scoped>
.config-page {
  padding: var(--spacing-xl);
}

.config-tabs :deep(.el-tabs__header) {
  margin-bottom: var(--spacing-lg);
}

.config-card {
  border-radius: 18px;
}

.danger-tab-label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--color-error);
}

.other-providers-collapse {
  margin: 18px 0 8px;
  border-radius: 12px;
  overflow: hidden;
}

.other-providers-collapse :deep(.el-collapse-item__header) {
  padding-inline: 14px;
  font-size: 13px;
  color: var(--color-text-secondary);
  background: var(--color-bg-secondary);
}

.other-providers-collapse :deep(.el-collapse-item__content) {
  padding: 12px 14px 4px;
}

.form-hint {
  font-size: 13px;
  color: var(--color-text-tertiary);
  margin-top: 4px;
  padding-left: 4px;
  line-height: 1.5;
}

.provider-option {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
}

:deep(.el-divider__text) {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
}

:deep(.el-alert) {
  line-height: 1.8;
}

.prompt-textarea-wrapper {
  width: 100%;
}

.prompt-textarea-wrapper .el-textarea {
  width: 100%;
}

.prompt-description {
  font-size: 13px;
  color: var(--color-text-tertiary);
  margin-top: 8px;
  line-height: 1.5;
}

.header-actions {
  display: flex;
  gap: 12px;
}

.prompt-card :deep(.el-form-item__content) {
  width: calc(100% - 120px);
}

.full-width {
  width: 100%;
}

.input-number-width-sm {
  width: 150px;
}

.input-number-width-lg {
  width: 200px;
}

.slider-width-md {
  max-width: 400px;
}

.unit-label {
  margin-left: 12px;
}

.section-alert {
  margin-top: 16px;
}

.hint-block {
  margin-top: 8px;
}

.info-list {
  margin: 8px 0;
  padding-left: 20px;
}

.info-list.compact {
  margin: 4px 0;
}

@media (max-width: 768px) {
  .config-page {
    padding: var(--spacing-md);
  }
}
</style>
