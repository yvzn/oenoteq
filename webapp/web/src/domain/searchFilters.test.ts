import { describe, expect, it } from 'vitest'
import {
  commonFiltersToQueryParams,
  emptyCommonFilters,
  emptySearchFilters,
  filtersToQueryParams,
  queryParamsToCommonFilters,
  queryParamsToFilters,
} from './searchFilters'

describe('filtersToQueryParams', () => {
  it('omits params for an empty filter set', () => {
    expect(filtersToQueryParams(emptySearchFilters)).toEqual({})
  })

  it('combines meal, appellation, color and ready_now params together (AND semantics)', () => {
    expect(
      filtersToQueryParams({ mealId: 1, appellationId: 2, color: 'rouge', readyNow: true, includeEmpty: true }),
    ).toEqual({
      meal_id: '1',
      appellation_id: '2',
      color: 'rouge',
      ready_now: 'true',
      include_empty: 'true',
    })
  })

  it('omits ready_now when false', () => {
    expect(
      filtersToQueryParams({ mealId: null, appellationId: null, color: null, readyNow: false, includeEmpty: false }),
    ).toEqual({})
  })
})

describe('queryParamsToFilters', () => {
  it('parses an empty query into empty filters', () => {
    expect(queryParamsToFilters({})).toEqual(emptySearchFilters)
  })

  it('parses all filters combined from a query object', () => {
    expect(
      queryParamsToFilters({
        meal_id: '1',
        appellation_id: '2',
        color: 'blanc',
        ready_now: 'true',
        include_empty: 'true',
      }),
    ).toEqual({ mealId: 1, appellationId: 2, color: 'blanc', readyNow: true, includeEmpty: true })
  })

  it('ignores a non-numeric id', () => {
    expect(queryParamsToFilters({ meal_id: 'abc' }).mealId).toBeNull()
  })

  it('ignores an invalid color', () => {
    expect(queryParamsToFilters({ color: 'purple' }).color).toBeNull()
  })

  it('treats ready_now as false unless exactly "true"', () => {
    expect(queryParamsToFilters({ ready_now: 'yes' }).readyNow).toBe(false)
  })

  it('round-trips filters through query params without loss', () => {
    const filters = { mealId: 3, appellationId: 4, color: 'rose' as const, readyNow: true, includeEmpty: true }
    expect(queryParamsToFilters(filtersToQueryParams(filters))).toEqual(filters)
  })
})

describe('common filters query params', () => {
  it('omits params for empty common filters', () => {
    expect(commonFiltersToQueryParams(emptyCommonFilters)).toEqual({})
  })

  it('maps meal, appellation and color with the same names as the search filters', () => {
    expect(commonFiltersToQueryParams({ mealId: 1, appellationId: 2, color: 'rouge' })).toEqual({
      meal_id: '1',
      appellation_id: '2',
      color: 'rouge',
    })
  })

  it('ignores ready_now when parsing common filters', () => {
    expect(queryParamsToCommonFilters({ meal_id: '1', color: 'blanc', ready_now: 'true' })).toEqual({
      mealId: 1,
      appellationId: null,
      color: 'blanc',
    })
  })

  it('round-trips common filters through query params without loss', () => {
    const filters = { mealId: 3, appellationId: 4, color: 'rose' as const }
    expect(queryParamsToCommonFilters(commonFiltersToQueryParams(filters))).toEqual(filters)
  })
})
