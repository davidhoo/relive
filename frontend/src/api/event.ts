import http from '@/utils/request'
import type { Event } from '@/types/event'
import type { Photo } from '@/types/photo'
import type { ApiResponse, PagedResponse } from '@/types/api'

export interface EventListParams {
  search?: string
  category?: string
  scored_only?: boolean
  sort_by?: string
}

export const eventApi = {
  // 获取事件列表
  getList(page: number, pageSize: number, filters?: EventListParams) {
    const params: Record<string, string | number | boolean> = {
      page,
      page_size: pageSize,
    }
    if (filters?.search?.trim()) params.search = filters.search.trim()
    if (filters?.category) params.category = filters.category
    if (filters?.scored_only) params.scored_only = true
    if (filters?.sort_by && filters.sort_by !== 'start_time') params.sort_by = filters.sort_by

    return http.get<ApiResponse<PagedResponse<Event>>>('/events', {
      params,
    })
  },

  // 获取事件详情（含照片列表）
  getDetail(id: number, page?: number, pageSize?: number) {
    return http.get<ApiResponse<{ event: Event; photos: PagedResponse<Photo> }>>(
      `/events/${id}`,
      { params: { page: page || 1, page_size: pageSize || 50 } },
    )
  },
}
