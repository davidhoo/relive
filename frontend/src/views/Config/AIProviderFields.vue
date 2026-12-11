<template>
  <div>
    <template v-if="providerId === 'qwen'">
      <el-form-item label="API Key">
        <div class="input-with-button">
          <el-input v-model="aiConfig.qwen_api_key" placeholder="请输入通义千问 API Key" type="password" show-password />
          <el-button @click="openUrl('https://dashscope.console.aliyun.com/')"><el-icon><Link /></el-icon>申请</el-button>
        </div>
        <div class="form-hint">访问 <a href="https://dashscope.console.aliyun.com/" target="_blank">阿里云 DashScope</a> 申请 API Key</div>
      </el-form-item>
      <el-form-item label="API 端点">
        <el-input v-model="aiConfig.qwen_endpoint" placeholder="默认使用阿里云端点" />
      </el-form-item>
      <el-form-item label="模型">
        <div class="model-select-row">
          <el-select v-model="qwenSelection" class="select-width-lg" @change="onQwenModelChange">
            <el-option value="qwen-vl-max" label="qwen-vl-max (推荐)" />
            <el-option value="qwen-vl-plus" label="qwen-vl-plus (经济)" />
            <el-option value="qwen3.5-flash" label="qwen3.5-flash (更快更便宜)" />
            <el-option value="qwen3.5-plus" label="qwen3.5-plus (最新，需更长超时)" />
            <el-option value="qwen3-vl-plus" label="qwen3-vl-plus (新一代视觉增强)" />
            <el-option value="qwen3-vl-flash" label="qwen3-vl-flash (新一代视觉快速版)" />
            <el-option value="__custom__" label="自定义" />
          </el-select>
          <el-input v-if="qwenSelection === '__custom__'" v-model="aiConfig.qwen_model" placeholder="请输入自定义千问模型名" class="model-input" />
        </div>
      </el-form-item>
      <el-form-item label="超时时间(秒)">
        <el-input-number v-model="aiConfig.qwen_timeout" :min="30" :max="300" :step="10" class="input-number-width-sm" />
        <span class="unit-label">秒</span>
        <div class="form-hint">默认 60 秒，使用 qwen3.5-plus 建议设置为 120 秒或更长</div>
      </el-form-item>
    </template>

    <template v-else-if="providerId === 'openai'">
      <el-form-item label="API Key">
        <div class="input-with-button">
          <el-input v-model="aiConfig.openai_api_key" placeholder="请输入 OpenAI Compatible API Key" type="password" show-password />
          <el-button @click="openUrl('https://platform.openai.com/api-keys')"><el-icon><Link /></el-icon>申请</el-button>
        </div>
        <div class="form-hint">访问 <a href="https://platform.openai.com/api-keys" target="_blank">OpenAI Platform</a> 申请 API Key</div>
      </el-form-item>
      <el-form-item label="API 端点">
        <el-input v-model="aiConfig.openai_endpoint" placeholder="https://api.openai.com/v1/chat/completions" />
      </el-form-item>
      <el-form-item label="模型">
        <div class="model-select-row">
          <el-select v-model="openAISelection" class="select-width-lg" @change="onOpenAIModelChange">
            <el-option value="gpt-4-vision-preview" label="GPT-4 Vision (推荐)" />
            <el-option value="gpt-4o" label="GPT-4o" />
            <el-option value="gpt-4o-mini" label="GPT-4o Mini (经济)" />
            <el-option value="__custom__" label="自定义" />
          </el-select>
          <el-input v-if="openAISelection === '__custom__'" v-model="aiConfig.openai_model" placeholder="请输入自定义 OpenAI 模型名" class="model-input" />
        </div>
      </el-form-item>
      <el-form-item label="最大 Tokens">
        <el-input-number v-model="aiConfig.openai_max_tokens" :min="100" :max="4000" class="input-number-width-sm" />
      </el-form-item>
    </template>

    <template v-else-if="providerId === 'openai_responses'">
      <el-form-item label="API Key">
        <div class="input-with-button">
          <el-input v-model="aiConfig.openai_responses_api_key" placeholder="请输入 OpenAI Responses API Key" type="password" show-password />
          <el-button @click="openUrl('https://platform.openai.com/api-keys')"><el-icon><Link /></el-icon>申请</el-button>
        </div>
      </el-form-item>
      <el-form-item label="API 端点">
        <el-input v-model="aiConfig.openai_responses_endpoint" placeholder="https://api.openai.com/v1/responses" />
      </el-form-item>
      <el-form-item label="模型">
        <div class="model-select-row">
          <el-select v-model="openAIResponsesSelection" class="select-width-lg" @change="onOpenAIResponsesModelChange">
            <el-option value="gpt-5.5" label="gpt-5.5" />
            <el-option value="gpt-5.4" label="gpt-5.4 (默认)" />
            <el-option value="gpt-5.4-mini" label="gpt-5.4-mini" />
            <el-option value="__custom__" label="自定义" />
          </el-select>
          <el-input v-if="openAIResponsesSelection === '__custom__'" v-model="aiConfig.openai_responses_model" placeholder="请输入自定义 Responses 模型名" class="model-input" />
        </div>
      </el-form-item>
    </template>

    <template v-else-if="providerId === 'ollama'">
      <el-form-item label="API 端点">
        <el-input v-model="aiConfig.ollama_endpoint" placeholder="http://localhost:11434/api/generate" />
        <div class="form-hint">确保已安装并运行 Ollama，且已下载视觉模型 (如 llava)</div>
      </el-form-item>
      <el-form-item label="模型">
        <el-input v-model="aiConfig.ollama_model" placeholder="llava" />
        <div class="form-hint">推荐模型: llava, bakllava, moondream</div>
      </el-form-item>
    </template>

    <template v-else-if="providerId === 'vllm'">
      <el-form-item label="API 端点">
        <el-input v-model="aiConfig.vllm_endpoint" placeholder="http://localhost:8000/v1/chat/completions" />
        <div class="form-hint">自部署的 vLLM 服务端点</div>
      </el-form-item>
      <el-form-item label="模型名称">
        <el-input v-model="aiConfig.vllm_model" placeholder="模型标识符" />
      </el-form-item>
      <el-form-item label="最大 Tokens">
        <el-input-number v-model="aiConfig.vllm_max_tokens" :min="100" :max="4000" class="input-number-width-sm" />
      </el-form-item>
      <el-form-item label="并发数">
        <el-input-number v-model="aiConfig.vllm_concurrency" :min="1" :max="20" class="input-number-width-sm" />
        <div class="form-hint">批量分析时的并发请求数（默认 5）</div>
      </el-form-item>
      <el-form-item label="启用思考">
        <el-switch v-model="aiConfig.vllm_enable_thinking" />
        <div class="form-hint">是否启用模型的思考功能（默认关闭）</div>
      </el-form-item>
    </template>
  </div>
</template>

<script setup lang="ts">
import { Link } from '@element-plus/icons-vue'
import type { AIConfig } from '@/api/config'

defineProps<{
  providerId: 'qwen' | 'openai' | 'openai_responses' | 'ollama' | 'vllm'
  aiConfig: AIConfig
}>()

const qwenSelection = defineModel<string>('qwenSelection', { required: true })
const openAISelection = defineModel<string>('openAISelection', { required: true })
const openAIResponsesSelection = defineModel<string>('openAIResponsesSelection', { required: true })

const emit = defineEmits<{
  (e: 'qwen-change', val: string): void
  (e: 'openai-change', val: string): void
  (e: 'openai-responses-change', val: string): void
}>()

const onQwenModelChange = (val: string) => emit('qwen-change', val)
const onOpenAIModelChange = (val: string) => emit('openai-change', val)
const onOpenAIResponsesModelChange = (val: string) => emit('openai-responses-change', val)
const openUrl = (url: string) => window.open(url, '_blank')
</script>

<style scoped>
.input-with-button {
  display: flex;
  gap: 12px;
  align-items: center;
  width: 100%;
}

.input-with-button .el-input {
  flex: 1;
  min-width: 0;
}

.input-with-button .el-button {
  flex-shrink: 0;
}

.model-select-row {
  display: flex;
  gap: 12px;
  width: 100%;
  align-items: center;
}

.select-width-lg {
  width: 360px;
}

.model-input {
  flex: 1;
  min-width: 280px;
}

.input-number-width-sm {
  width: 150px;
}

.unit-label {
  margin-left: 12px;
}

.form-hint {
  font-size: 13px;
  color: var(--color-text-tertiary);
  margin-top: 4px;
  padding-left: 4px;
  line-height: 1.5;
}

.form-hint a {
  color: var(--color-primary);
  text-decoration: none;
}

.form-hint a:hover {
  text-decoration: underline;
}
</style>
