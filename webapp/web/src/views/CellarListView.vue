<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import AppButton from '../components/AppButton.vue'
import ColorSwatch from '../components/ColorSwatch.vue'
import FilterBar from '../components/FilterBar.vue'
import GardeStatusBadge from '../components/GardeStatusBadge.vue'
import IncludeEmptyFilter from '../components/IncludeEmptyFilter.vue'
import PageHeader from '../components/PageHeader.vue'
import ReadyNowFilter from '../components/ReadyNowFilter.vue'
import StatusLine from '../components/StatusLine.vue'
import { useAppellations } from '../composables/useAppellations'
import { useCellarRefresh } from '../composables/useCellarRefresh'
import { useMeals } from '../composables/useMeals'
import { useSearch } from '../composables/useSearch'
import { pageToQueryParams, paginate, parsePage } from '../domain/pagination'
import {
  emptySearchFilters,
  filtersToQueryParams,
  queryParamsToFilters,
  type SearchFilters,
} from '../domain/searchFilters'
import {
  defaultWineSort,
  nextSort,
  queryParamsToSort,
  sortAxes,
  sortToQueryParams,
  type SortBy,
  type WineSort,
} from '../domain/wineSort'
import { formatYear } from '../i18n/formatters'
import type { Locale } from '../i18n/locales'
import { setListRendered } from '../router/listScroll'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()

const {
  appellations,
  loading: appellationsLoading,
  error: appellationsError,
  load: loadAppellations,
} = useAppellations()
const { meals, loading: mealsLoading, error: mealsError, load: loadMeals } = useMeals()
const { results, loading: searchLoading, error: searchError, search } = useSearch()
const { downloading, needsConnectedVisit, neverDownloaded } = useCellarRefresh()

const filters = computed<SearchFilters>(() => queryParamsToFilters(route.query))
const sort = computed<WineSort>(() => queryParamsToSort(route.query))

const pageData = computed(() => paginate(results.value, parsePage(route.query.page)))

const loading = computed(
  () => appellationsLoading.value || mealsLoading.value || searchLoading.value || downloading.value,
)
const error = computed(() =>
  [appellationsError.value, mealsError.value, searchError.value]
    .filter((e): e is string => e !== null)
    .join('; '),
)
// Not an error: with nothing downloaded yet, failing to reach the server is what the message explains.
const hasError = computed(() => error.value !== '' && !needsConnectedVisit.value)

const listTitle = computed(() => {
  if (loading.value || hasError.value || needsConnectedVisit.value) return t('cellar.list.title')
  return t('cellar.list.count', pageData.value.total)
})

function millesimeText(millesime: number | null): string {
  return millesime === null ? t('cellar.list.noMillesime') : formatYear(millesime, locale.value as Locale)
}

const appellationNameById = computed(() => {
  const map = new Map<number, string>()
  for (const a of appellations.value) map.set(a.id, a.name)
  return map
})

function appellationName(appellationId: number): string {
  return appellationNameById.value.get(appellationId) ?? t('cellar.list.unknownAppellation')
}

// Sort axes that are wine vocabulary share the vocabulary labels; Status is the list's own column.
function axisLabel(sortBy: SortBy): string {
  if (sortBy === 'status') return t('cellar.sort.status')
  if (sortBy === 'created_at') return t('cellar.sort.createdAt')
  return t(`vocabulary.${sortBy}`)
}

function updateFilters(next: SearchFilters) {
  router.push({ query: { ...filtersToQueryParams(next), ...sortToQueryParams(sort.value) } })
}

function updateSort(next: WineSort) {
  router.push({ query: { ...filtersToQueryParams(filters.value), ...sortToQueryParams(next) } })
}

function goToPage(page: number) {
  router.push({
    query: { ...filtersToQueryParams(filters.value), ...sortToQueryParams(sort.value), ...pageToQueryParams(page) },
  })
}

function sortByColumn(column: SortBy) {
  updateSort(nextSort(sort.value, column))
}

function sortIndicator(column: SortBy) {
  if (sort.value.sortBy !== column) return ''
  return sort.value.sortDir === 'asc' ? '↑' : '↓'
}

function loadFilterOptions() {
  loadAppellations()
  loadMeals()
}

function retry() {
  loadFilterOptions()
  search(filters.value, sort.value)
}

// Keyed on the search params only: a page change must not refetch.
const searchKey = computed(() =>
  new URLSearchParams({ ...filtersToQueryParams(filters.value), ...sortToQueryParams(sort.value) }).toString(),
)

// The filter options could not be read while nothing was downloaded; read them once something is.
watch(neverDownloaded, (never, wasNever) => {
  if (wasNever && !never) loadFilterOptions()
})

watch(searchKey, () => search(filters.value, sort.value), { immediate: true })

// The router restores the scroll offset on back navigation once told the rows are there.
watch(loading, (isLoading) => setListRendered(!isLoading), { immediate: true, flush: 'post' })
onBeforeUnmount(() => setListRendered(false))

onMounted(loadFilterOptions)
</script>

<template>
  <section>
    <FilterBar
      :filters="filters"
      :sort="sort"
      :appellations="appellations"
      :meals="meals"
      :empty-filters="emptySearchFilters"
      :sort-axes="sortAxes"
      :axis-label="axisLabel"
      :default-sort="defaultWineSort"
      @update:filters="updateFilters"
      @update:sort="updateSort"
    >
      <template #extra="{ filters: edited, update, testidSuffix, inline }">
        <ReadyNowFilter
          :model-value="edited.readyNow"
          :testid-suffix="testidSuffix"
          :inline="inline"
          @update:model-value="(readyNow) => update({ readyNow })"
        />
        <IncludeEmptyFilter
          :model-value="edited.includeEmpty"
          :testid-suffix="testidSuffix"
          :inline="inline"
          @update:model-value="(includeEmpty) => update({ includeEmpty })"
        />
      </template>
    </FilterBar>

    <div class="mx-auto max-w-2xl px-6 py-6 sm:px-8 sm:py-10">
      <PageHeader :title="listTitle">
        <template #actions>
          <AppButton :to="{ name: 'wine-new' }" data-testid="add-wine-link">{{ t('cellar.list.add') }}</AppButton>
        </template>
      </PageHeader>

      <StatusLine v-if="loading" class="mt-6">{{ t('cellar.list.loading') }}</StatusLine>
      <StatusLine v-else-if="needsConnectedVisit" class="mt-6" data-testid="cellar-first-visit">
        {{ t('cellar.firstVisit.message') }}
        <RouterLink :to="{ name: 'sync-status' }" data-testid="cellar-first-visit-sync-link" class="underline">
          {{ t('cellar.firstVisit.link') }}
        </RouterLink>
      </StatusLine>
      <StatusLine v-else-if="hasError" tone="error" class="mt-6">
        {{ t('cellar.list.loadError', { error }) }}
        <template #retry>
          <AppButton variant="ghost" data-testid="cellar-retry" @click="retry">{{ t('actions.retry') }}</AppButton>
        </template>
      </StatusLine>
      <StatusLine v-else-if="results.length === 0" class="mt-6">
        {{ t('cellar.list.empty') }}
      </StatusLine>
      <template v-else>
        <div
          class="border-line mt-8 hidden grid-cols-[5px_1fr_78px_60px_118px] gap-5 border-b px-[22px] pb-2.5 sm:grid"
        >
          <div></div>
          <div class="flex items-center gap-3">
            <button
              type="button"
              data-testid="sort-header-producer"
              class="text-label flex cursor-pointer items-center gap-1 text-xs font-medium"
              @click="sortByColumn('producer')"
            >
              {{ t('vocabulary.producer') }} <span aria-hidden="true">{{ sortIndicator('producer') }}</span>
            </button>
            <button
              type="button"
              data-testid="sort-header-appellation"
              class="text-label flex cursor-pointer items-center gap-1 text-xs font-medium"
              @click="sortByColumn('appellation')"
            >
              {{ t('vocabulary.appellation') }} <span aria-hidden="true">{{ sortIndicator('appellation') }}</span>
            </button>
          </div>
          <button
            type="button"
            data-testid="sort-header-millesime"
            class="text-label flex cursor-pointer items-center justify-end gap-1 text-right text-xs font-medium"
            @click="sortByColumn('millesime')"
          >
            {{ t('vocabulary.millesime') }} <span aria-hidden="true">{{ sortIndicator('millesime') }}</span>
          </button>
          <div class="text-label text-right text-xs font-medium">{{ t('cellar.list.columns.quantity') }}</div>
          <button
            type="button"
            data-testid="sort-header-status"
            class="text-label flex cursor-pointer items-center justify-end gap-1 text-right text-xs font-medium"
            @click="sortByColumn('status')"
          >
            {{ t('cellar.list.columns.status') }} <span aria-hidden="true">{{ sortIndicator('status') }}</span>
          </button>
        </div>
        <ul data-testid="wine-list" class="mt-2 flex flex-col sm:mt-0">
          <li v-for="wine in pageData.items" :key="wine.id" data-testid="wine-item" class="border-line border-b">
            <RouterLink
              :to="{ name: 'wine-detail', params: { id: wine.id } }"
              data-testid="wine-link"
              class="hover:bg-parchment-raised grid grid-cols-[5px_1fr] items-center gap-4 px-[22px] py-4 transition-colors sm:grid-cols-[5px_1fr_78px_60px_118px] sm:gap-5"
            >
              <ColorSwatch :color="wine.color" variant="rail" />
              <div class="min-w-0">
                <div class="font-display text-ink text-[19px] leading-[1.25] font-semibold">
                  {{ wine.producer.name }}
                </div>
                <div class="text-muted mt-0.5 text-[13.5px]">
                  {{ t(`color.${wine.color}`) }} · {{ appellationName(wine.appellation_id) }}
                </div>
                <div class="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1.5 sm:hidden">
                  <span class="text-ink-soft text-[14px] tabular-nums">{{ millesimeText(wine.millesime) }}</span>
                  <span class="text-ink-soft text-[14px] tabular-nums">×{{ wine.quantity }}</span>
                  <GardeStatusBadge :status="wine.garde_status" />
                </div>
              </div>
              <div class="text-ink-soft hidden text-right text-[15px] tabular-nums sm:block">
                {{ millesimeText(wine.millesime) }}
              </div>
              <div class="text-ink-soft hidden text-right text-[15px] tabular-nums sm:block">×{{ wine.quantity }}</div>
              <div class="hidden text-right sm:block"><GardeStatusBadge :status="wine.garde_status" /></div>
            </RouterLink>
          </li>
        </ul>
        <nav
          v-if="pageData.pageCount > 1"
          data-testid="pagination"
          :aria-label="t('cellar.pagination.label')"
          class="mt-6 flex items-center justify-between gap-4"
        >
          <AppButton
            variant="secondary"
            data-testid="pagination-previous"
            :disabled="pageData.page <= 1"
            @click="goToPage(pageData.page - 1)"
          >
            {{ t('cellar.pagination.previous') }}
          </AppButton>
          <span data-testid="pagination-status" class="text-muted text-sm tabular-nums">
            {{ t('cellar.pagination.status', { page: pageData.page, pageCount: pageData.pageCount }) }}
          </span>
          <AppButton
            variant="secondary"
            data-testid="pagination-next"
            :disabled="pageData.page >= pageData.pageCount"
            @click="goToPage(pageData.page + 1)"
          >
            {{ t('cellar.pagination.next') }}
          </AppButton>
        </nav>
      </template>
    </div>
  </section>
</template>
