<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { NAlert, NButton, NSelect, NSpin, NText } from 'naive-ui'
import { api, type UserDailyActivity } from '../../api'
import { formatBytes } from '../../composables/format'

const props = defineProps<{ userId: number }>()
const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const data = ref<UserDailyActivity | null>(null)
const loading = ref(false)
const error = ref('')
const count = computed(() => ['7', '30', '90', '400'].includes(String(route.query.activityDays)) ? Number(route.query.activityDays) : 30)
const sort = computed(() => route.query.activitySort === 'bytes' ? 'bytes' : 'conns')
const ranges = computed(() => [7, 30, 90, 400].map(value => ({ value, label: t('dailyActivity.range', { n: value }) })))
const sorts = computed(() => [
  { value: 'conns', label: t('dailyActivity.byConnections') },
  { value: 'bytes', label: t('dailyActivity.byBytes') },
])
let generation = 0
let controller: AbortController | undefined
async function load(clear = false) {
  const current = ++generation
  controller?.abort()
  controller = new AbortController()
  if (clear) data.value = null
  loading.value = true
  error.value = ''
  try {
    const result = await api<UserDailyActivity>(`/users/${props.userId}/activity?days=${count.value}&sort=${sort.value}`, { signal: controller.signal })
    if (current === generation) data.value = result
  } catch (e) {
    if (current === generation && !(e instanceof DOMException && e.name === 'AbortError')) error.value = t('common.requestFailed', { msg: e instanceof Error ? e.message : String(e) })
  } finally {
    if (current === generation) loading.value = false
  }
}
function filter(key: string, value: string | number) {
  router.replace({ query: { ...route.query, [key]: String(value) } })
}
function missing(day: string) {
  return data.value && day < data.value.since.slice(0, 10) ? t('dailyActivity.notCollected') : t('dailyActivity.noObservation')
}
watch(() => [props.userId, count.value, sort.value], () => load(true), { immediate: true })
const timer = setInterval(() => { if (!loading.value && !document.hidden) void load() }, 60_000)
onUnmounted(() => { generation++; controller?.abort(); clearInterval(timer) })
</script>

<template>
  <section class="daily-activity" :aria-label="t('dailyActivity.title')">
    <div class="filters">
      <NSelect :value="count" :options="ranges" :aria-label="t('dailyActivity.rangeLabel')" @update:value="filter('activityDays', $event)" />
      <NSelect :value="sort" :options="sorts" :aria-label="t('dailyActivity.sortLabel')" @update:value="filter('activitySort', $event)" />
      <NButton :loading="loading" @click="load()">{{ t('dailyActivity.refresh') }}</NButton>
    </div>
    <NAlert v-if="error" type="error" class="notice">{{ error }}</NAlert>
    <NSpin :show="loading && !data">
      <template v-if="data">
        <div class="meta-line">
          <NText depth="3">{{ t('dailyActivity.timezone', { zone: data.timezone }) }}</NText>
          <NText depth="3">{{ t('dailyActivity.sinceShort', { at: data.since.slice(0, 10) }) }}</NText>
        </div>
        <NAlert v-if="!data.collector_healthy" type="warning" class="notice">{{ t('dailyActivity.collectorUnavailable') }}</NAlert>
        <NAlert v-if="!data.flows_available || !data.flows_enabled" type="info" class="notice">
          {{ t(data.flows_available ? 'dailyActivity.flowsDisabled' : 'dailyActivity.flowsUnavailable') }}
        </NAlert>
        <details class="help"><summary>{{ t('dailyActivity.about') }}</summary><NText depth="3">{{ t('dailyActivity.hint', { n: data.site_keep_days }) }}</NText></details>
        <div class="head daily-grid" aria-hidden="true">
          <span>{{ t('dailyActivity.date') }}</span><span>{{ t('dailyActivity.first') }}</span><span>{{ t('dailyActivity.last') }}</span><span>{{ t('dailyActivity.details') }}</span>
        </div>
        <details v-for="day in data.days" :key="`${userId}-${day.day}`" class="day">
          <summary class="daily-grid">
            <span class="date">{{ day.day }}<small v-if="day.day === data.today">{{ t('dailyActivity.updating') }}</small><small v-else-if="day.day === data.since.slice(0, 10)">{{ t('dailyActivity.partial') }}</small></span>
            <span v-if="day.first" class="time"><b>{{ day.first }}</b></span>
            <span v-else class="empty">{{ missing(day.day) }}</span>
            <span v-if="day.last" class="time"><b>{{ day.last }}</b></span>
            <span v-else class="empty">—</span>
            <span class="detail-link">{{ day.sites.length ? t('dailyActivity.viewDetails') : t('dailyActivity.noDetails') }}</span>
          </summary>
          <div class="ranking">
            <NText v-if="!day.sites.length" depth="3">{{ t('dailyActivity.noSitesHint') }}</NText>
            <template v-else>
              <strong>{{ t('dailyActivity.topTen') }}</strong>
              <div v-for="(site, index) in day.sites" :key="site.site" class="rank-row">
                <span class="site">{{ index + 1 }}. {{ site.site }}</span>
                <span class="metrics">{{ t('dailyActivity.connections', { n: site.conns }) }}<br>{{ formatBytes(site.up + site.down) }}</span>
              </div>
            </template>
          </div>
        </details>
      </template>
    </NSpin>
  </section>
</template>

<style scoped>
.daily-activity { margin-top: 8px; min-width: 0; }
.filters { display: flex; gap: 8px; margin-bottom: 12px; }
.filters :deep(.n-select) { min-width: 0; flex: 1; }
.meta-line { display: flex; gap: 18px; font-size: 12px; margin: 4px 0 12px; }
.notice { margin: 10px 0; }
.help { margin: 12px 0 16px; font-size: 12px; }
.help summary { display: inline-block; color: var(--n-text-color-3); cursor: pointer; padding: 4px 0; }
.help > .n-text { display: block; margin-top: 8px; line-height: 1.7; }
.daily-grid { display: grid; grid-template-columns: 1.2fr 1fr 1fr 92px; gap: 10px; align-items: center; }
.head { font-size: 12px; opacity: .65; padding: 10px 0; }
.day { border-top: 1px solid var(--n-border-color, rgba(127, 127, 127, .2)); border-radius: 0; margin: 0; padding: 0; background: transparent; }
summary { cursor: pointer; padding: 13px 0; font-size: 12px; list-style: none; }
summary::-webkit-details-marker { display: none; }
summary:focus-visible { outline: 2px solid var(--viz-cat-1); outline-offset: 2px; }
small { display: block; opacity: .65; margin-top: 4px; }
.time b { font-weight: 500; font-variant-numeric: tabular-nums; }
.detail-link { color: var(--viz-cat-1, #63a8ff); }
.site { min-width: 0; overflow-wrap: anywhere; }
.empty { opacity: .65; }
.date strong, .times b { color: var(--n-text-color); font-weight: 500; }
.site small, .date small { color: var(--n-text-color-3); }
.ranking { border-top: 1px solid var(--n-border-color, rgba(127, 127, 127, .2)); padding: 12px 0 12px 12px; font-size: 12px; }
.rank-row { display: flex; justify-content: space-between; align-items: center; gap: 12px; padding: 8px 0; }
.metrics { flex-shrink: 0; text-align: right; opacity: .75; }
@media (max-width: 767px) {
  .head { display: none; }
  .daily-grid { grid-template-columns: 1.2fr 1fr 1fr 70px; gap: 6px; }
  .filters { flex-wrap: wrap; }
}
</style>
