<template>
  <div>
    <template v-if="geoId === 'amap'">
      <el-form-item label="API Key">
        <div class="input-with-button">
          <el-input v-model="geocodeConfig.amap_api_key" placeholder="请输入高德地图 API Key" type="password" show-password />
          <el-button @click="openUrl('https://lbs.amap.com/')"><el-icon><Link /></el-icon>申请</el-button>
        </div>
        <div class="form-hint">访问 <a href="https://lbs.amap.com/" target="_blank">https://lbs.amap.com/</a> 申请 API Key</div>
      </el-form-item>
      <el-form-item label="超时时间">
        <el-input-number v-model="geocodeConfig.amap_timeout" :min="5" :max="60" class="input-number-width-sm" />
        <span class="unit-label">秒</span>
      </el-form-item>
    </template>

    <template v-else-if="geoId === 'nominatim'">
      <el-form-item label="服务端点">
        <el-input v-model="geocodeConfig.nominatim_endpoint" placeholder="https://nominatim.openstreetmap.org/reverse" />
        <div class="form-hint">默认使用官方服务，也可使用自建 Nominatim 服务</div>
      </el-form-item>
      <el-form-item label="超时时间">
        <el-input-number v-model="geocodeConfig.nominatim_timeout" :min="5" :max="60" class="input-number-width-sm" />
        <span class="unit-label">秒</span>
      </el-form-item>
    </template>

    <template v-else-if="geoId === 'weibo'">
      <el-form-item label="API Key">
        <div class="input-with-button">
          <el-input v-model="geocodeConfig.weibo_api_key" placeholder="请输入微博地图RGC API Key" type="password" show-password />
          <el-button @click="openUrl('https://github.com/laochai-beijing/map-reverse-geocoding-skill')"><el-icon><Link /></el-icon>申请</el-button>
        </div>
        <div class="form-hint">
          访问 GitHub 项目 <a href="https://github.com/laochai-beijing/map-reverse-geocoding-skill" target="_blank">map-reverse-geocoding-skill</a> 申请 API Key
        </div>
      </el-form-item>
      <el-form-item label="超时时间">
        <el-input-number v-model="geocodeConfig.weibo_timeout" :min="5" :max="60" class="input-number-width-sm" />
        <span class="unit-label">秒</span>
      </el-form-item>
      <el-alert v-if="showDetails" title="微博地图RGC 说明" type="info" :closable="false" class="section-alert section-alert-double">
        <template #default>
          <ul class="info-list">
            <li>全球覆盖：支持国内+海外全区域逆地理编码</li>
            <li>坐标自适应：国内自动适配WGS84坐标、海外自动切换GCJ02坐标</li>
            <li>合规内置：接口层自动完成台湾、三沙群岛等国土敏感区域政策校验</li>
          </ul>
        </template>
      </el-alert>
    </template>

    <template v-else-if="geoId === 'offline'">
      <el-form-item label="最大搜索距离">
        <el-input-number v-model="geocodeConfig.offline_max_distance" :min="10" :max="500" :step="10" class="input-number-width-sm" />
        <span class="unit-label">公里</span>
        <div class="form-hint">超过此距离的坐标将无法匹配到城市</div>
      </el-form-item>
      <el-alert v-if="showDetails" title="离线数据库说明" type="info" :closable="false" class="section-alert">
        <template #default>
          <div>离线提供商使用内置的城市数据库（含中文地名），开箱即用，无需额外配置。</div>
          <div class="hint-block">
            数据源：<a href="https://download.geonames.org/export/dump/" target="_blank">GeoNames</a>
            cities500（23 万城市 + 4 万中文地名）
          </div>
        </template>
      </el-alert>
    </template>
  </div>
</template>

<script setup lang="ts">
import { Link } from '@element-plus/icons-vue'
import type { GeocodeConfig } from '@/api/config'

defineProps<{
  geoId: 'weibo' | 'amap' | 'nominatim' | 'offline'
  geocodeConfig: GeocodeConfig
  showDetails?: boolean
}>()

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

.section-alert {
  margin-top: 16px;
}

.section-alert-double {
  margin-bottom: 16px;
}

.hint-block {
  margin-top: 8px;
}

.info-list {
  margin: 8px 0;
  padding-left: 20px;
}
</style>
