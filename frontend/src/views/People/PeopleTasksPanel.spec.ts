import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import PeopleTasksPanel from './PeopleTasksPanel.vue'

const mockGetTask = vi.fn()
const mockGetStats = vi.fn()
const mockGetBackgroundLogs = vi.fn()
const mockGetMergeSuggestionTask = vi.fn()
const mockGetMergeSuggestionStats = vi.fn()
const mockGetMergeSuggestionLogs = vi.fn()
const mockListMergeSuggestionFailures = vi.fn()
const mockRetryMergeSuggestionFailures = vi.fn()

vi.mock('@/api/people', () => ({
  peopleApi: {
    getTask: (...a: unknown[]) => mockGetTask(...a),
    getStats: (...a: unknown[]) => mockGetStats(...a),
    getBackgroundLogs: (...a: unknown[]) => mockGetBackgroundLogs(...a),
    getMergeSuggestionTask: (...a: unknown[]) => mockGetMergeSuggestionTask(...a),
    getMergeSuggestionStats: (...a: unknown[]) => mockGetMergeSuggestionStats(...a),
    getMergeSuggestionLogs: (...a: unknown[]) => mockGetMergeSuggestionLogs(...a),
    listMergeSuggestionFailures: (...a: unknown[]) => mockListMergeSuggestionFailures(...a),
    retryMergeSuggestionFailures: (...a: unknown[]) => mockRetryMergeSuggestionFailures(...a),
  },
}))

vi.mock('@/api/background', () => ({
  backgroundApi: {
    getStatus: vi.fn().mockResolvedValue({ data: { data: null } }),
  },
}))

vi.mock('element-plus', () => ({
  ElMessage: { success: vi.fn(), error: vi.fn(), info: vi.fn(), warning: vi.fn() },
  ElMessageBox: { confirm: vi.fn() },
}))

const stubs = {
  'el-card': { template: '<div><slot name="header"/><slot/></div>' },
  'el-button': { template: '<button @click="$emit(\'click\')"><slot/></button>' },
  'el-icon': { template: '<span/>' },
  'el-progress': { template: '<div/>' },
  SectionHeader: { template: '<div><slot name="actions"/></div>' },
}

describe('PeopleTasksPanel.vue - 合并推荐失败人工重试', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockGetTask.mockResolvedValue({ data: { data: null } })
    mockGetStats.mockResolvedValue({ data: { data: null } })
    mockGetBackgroundLogs.mockResolvedValue({ data: { data: { lines: [] } } })
    mockGetMergeSuggestionTask.mockResolvedValue({ data: { data: null } })
    mockGetMergeSuggestionStats.mockResolvedValue({ data: { data: null } })
    mockGetMergeSuggestionLogs.mockResolvedValue({ data: { data: { lines: [] } } })
    mockListMergeSuggestionFailures.mockResolvedValue({ data: { data: { items: [], total: 0 } } })
  })

  it('RetryFailures API 抛错时走 ElMessage.error，不显示成功安排', async () => {
    const { ElMessage } = await import('element-plus')
    mockRetryMergeSuggestionFailures.mockRejectedValueOnce(new Error('load failure row 1001: boom'))
    const wrapper = mount(PeopleTasksPanel, {
      global: {
        stubs,
        mocks: { $router: { push: vi.fn() } },
      },
    })
    await flushPromises()
    const vm: any = wrapper.vm
    await vm.handleRetryMergeSuggestionFailure(1001)
    await flushPromises()
    expect(ElMessage.error).toHaveBeenCalledWith('load failure row 1001: boom')
    expect(ElMessage.success).not.toHaveBeenCalled()
    wrapper.unmount()
  })
})
