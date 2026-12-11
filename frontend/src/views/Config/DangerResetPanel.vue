<template>
  <div class="danger-reset-panel">
    <el-card shadow="never" class="danger-card">
      <div class="danger-header">
        <div class="danger-icon">
          <el-icon><DeleteFilled /></el-icon>
        </div>
        <div class="danger-title">
          <h3>系统还原</h3>
          <p class="danger-desc">清除所有数据，恢复到初始状态</p>
        </div>
      </div>

      <div class="danger-content">
        <p class="danger-warning">
          <el-icon><WarningFilled /></el-icon>
          此操作将永久删除以下数据，无法恢复：
        </p>
        <ul class="danger-list">
          <li>所有照片记录和元数据</li>
          <li>所有设备信息</li>
          <li>所有展示历史记录</li>
          <li>所有应用配置</li>
          <li>所有 API Key</li>
          <li>所有缩略图文件</li>
          <li>所有缓存数据</li>
          <li><strong>管理员密码将重置为 admin/admin</strong></li>
          <li><strong>服务会退出并重启，若未自动重启请手动启动</strong></li>
        </ul>
      </div>

      <div class="danger-footer">
        <el-button
          type="danger"
          size="large"
          @click="handleResetClick"
          class="reset-btn"
        >
          <el-icon><DeleteFilled /></el-icon>
          系统还原
        </el-button>
      </div>
    </el-card>

    <!-- 系统还原确认对话框 -->
    <el-dialog
      v-model="resetDialogVisible"
      title="系统还原确认"
      width="500px"
      :close-on-click-modal="false"
      class="reset-dialog"
    >
      <div class="reset-dialog-content">
        <div class="reset-warning-icon">
          <el-icon color="#f56c6c" :size="48"><WarningFilled /></el-icon>
        </div>
        <h3 class="reset-title">确定要还原系统吗？</h3>
        <p class="reset-desc">
          此操作将<strong>永久删除</strong>所有数据，包括照片记录、设备信息、展示历史、API Key、缩略图和缓存。
          删除的数据<strong>无法恢复</strong>！<br />
          管理员密码将重置为 <strong>admin/admin</strong>。系统会在还原后退出并重启，若未自动重启，请手动启动服务后重新登录。
        </p>
        <div class="reset-confirm-input">
          <p class="reset-hint">
            请输入 <strong>RESET</strong> 以确认操作：
          </p>
          <el-input
            v-model="resetConfirmText"
            placeholder="请输入 RESET"
            size="large"
            input-class="reset-confirm-input-field"
          />
        </div>
      </div>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="handleResetCancel" size="large">取消</el-button>
          <el-button
            type="danger"
            size="large"
            :loading="resetLoading"
            :disabled="resetConfirmText !== 'RESET'"
            @click="handleResetConfirm"
          >
            <el-icon><DeleteFilled /></el-icon>
            确认还原
          </el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { DeleteFilled, WarningFilled } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/stores/user'
import { systemApi } from '@/api/system'

const userStore = useUserStore()
const router = useRouter()

const resetDialogVisible = ref(false)
const resetConfirmText = ref('')
const resetLoading = ref(false)

const handleResetClick = () => {
  resetConfirmText.value = ''
  resetDialogVisible.value = true
}

const handleResetConfirm = async () => {
  if (resetConfirmText.value !== 'RESET') {
    ElMessage.error('请输入正确的确认文本 "RESET"')
    return
  }

  resetLoading.value = true
  try {
    const response = await systemApi.reset({ confirm_text: resetConfirmText.value })
    if (response.data.success) {
      ElMessage.success('已安排恢复出厂设置，服务即将退出；若未自动重启，请手动启动服务。')
      resetDialogVisible.value = false

      setTimeout(() => {
        userStore.clearUserState()
        router.push('/login')
      }, 1000)
    } else {
      ElMessage.error(response.data.message || '系统还原失败')
    }
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error?.message || '系统还原失败')
  } finally {
    resetLoading.value = false
  }
}

const handleResetCancel = () => {
  resetDialogVisible.value = false
  resetConfirmText.value = ''
}
</script>

<style scoped>
.danger-reset-panel {
  max-width: 760px;
}

.danger-card {
  border-radius: 18px;
  border: 1px solid var(--color-error);
  overflow: hidden;
}

.danger-card :deep(.el-card__body) {
  padding: 0;
}

.danger-header {
  display: flex;
  align-items: center;
  gap: var(--spacing-lg);
  padding: var(--spacing-xl);
  background: linear-gradient(135deg, rgba(245, 108, 108, 0.1) 0%, rgba(245, 108, 108, 0.05) 100%);
  border-bottom: 1px solid rgba(245, 108, 108, 0.2);
}

.danger-icon {
  width: 56px;
  height: 56px;
  border-radius: var(--radius-lg);
  background: var(--color-error);
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 28px;
  flex-shrink: 0;
}

.danger-title h3 {
  font-size: var(--font-size-xl);
  font-weight: var(--font-weight-semibold);
  color: var(--color-error);
  margin: 0 0 var(--spacing-xs) 0;
}

.danger-desc {
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
  margin: 0;
}

.danger-content {
  padding: var(--spacing-xl);
}

.danger-warning {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  font-size: var(--font-size-base);
  font-weight: var(--font-weight-semibold);
  color: var(--color-error);
  margin: 0 0 var(--spacing-md) 0;
}

.danger-list {
  margin: 0;
  padding-left: var(--spacing-xl);
  color: var(--color-text-secondary);
  font-size: var(--font-size-sm);
  line-height: 1.8;
}

.danger-footer {
  padding: var(--spacing-lg) var(--spacing-xl);
  background: var(--color-bg-secondary);
  border-top: 1px solid var(--color-border);
  display: flex;
  justify-content: flex-end;
}

.reset-btn {
  font-weight: var(--font-weight-semibold);
}

.reset-dialog-content {
  text-align: center;
  padding: var(--spacing-lg);
}

.reset-warning-icon {
  margin-bottom: var(--spacing-lg);
}

.reset-title {
  font-size: var(--font-size-xl);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
  margin: 0 0 var(--spacing-md) 0;
}

.reset-desc {
  font-size: var(--font-size-base);
  color: var(--color-text-secondary);
  margin: 0 0 var(--spacing-xl) 0;
  line-height: 1.6;
}

.reset-desc strong {
  color: var(--color-error);
}

.reset-confirm-input {
  background: var(--color-bg-secondary);
  padding: var(--spacing-lg);
  border-radius: var(--radius-lg);
}

.reset-hint {
  font-size: var(--font-size-sm);
  color: var(--color-text-primary);
  margin: 0 0 var(--spacing-md) 0;
}

.reset-hint strong {
  color: var(--color-error);
  font-family: monospace;
  font-size: var(--font-size-base);
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: var(--spacing-md);
}

.reset-confirm-input-field {
  text-align: center;
  font-size: 16px;
  letter-spacing: 2px;
}
</style>
