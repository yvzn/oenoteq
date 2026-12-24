package handlers

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/younited/wine-cellar-tracker/internal/db"
	"github.com/younited/wine-cellar-tracker/internal/test"
)

func createSearchTestWine(t *testing.T, harness *test.Harness, appellationID int, color string, gardeDebut, gardeFin, quantity int) db.Wine {
	t.Helper()

	producerID := createTestProducer(t, harness, uniqueTestProducerName("Test Producer"))

	resp := harness.Do("POST", "/wines", map[string]interface{}{
		"appellation_id":   appellationID,
		"producer_id":      producerID,
		"color":            color,
		"garde_debut":      gardeDebut,
		"garde_fin":        gardeFin,
		"initial_quantity": 1,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status %d creating wine, got %d", http.StatusCreated, resp.StatusCode)
	}

	var wine db.Wine
	harness.JSONResponse(resp, &wine)
	if delta := quantity - 1; delta != 0 {
		wine = applyQuantityAdjustment(t, harness, wine.ID, delta)
	}
	return wine
}

func createSearchTestWineWithOptionalGarde(t *testing.T, harness *test.Harness, appellationID int, color string, gardeDebut, gardeFin *int, quantity int) db.Wine {
	t.Helper()

	producerID := createTestProducer(t, harness, uniqueTestProducerName("Test Producer"))

	body := map[string]interface{}{
		"appellation_id":   appellationID,
		"producer_id":      producerID,
		"color":            color,
		"initial_quantity": 1,
	}
	if gardeDebut != nil {
		body["garde_debut"] = *gardeDebut
	}
	if gardeFin != nil {
		body["garde_fin"] = *gardeFin
	}

	resp := harness.Do("POST", "/wines", body)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status %d creating wine, got %d", http.StatusCreated, resp.StatusCode)
	}

	var wine db.Wine
	harness.JSONResponse(resp, &wine)
	if delta := quantity - 1; delta != 0 {
		wine = applyQuantityAdjustment(t, harness, wine.ID, delta)
	}
	return wine
}

func doSearch(t *testing.T, harness *test.Harness, query string) []db.WineSearchResult {
	t.Helper()

	resp := harness.Do("GET", "/search"+query, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status %d searching %q, got %d", http.StatusOK, query, resp.StatusCode)
	}

	var results []db.WineSearchResult
	harness.JSONResponse(resp, &results)
	return results
}

func containsWineID(results []db.WineSearchResult, id int) bool {
	for _, r := range results {
		if r.ID == id {
			return true
		}
	}
	return false
}

func TestSearchByAppellationAlone(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)
	year := time.Now().Year()
	appellationA := createTestAppellation(t, harness, "Chablis")
	appellationB := createTestAppellation(t, harness, "Sancerre")

	wineA := createSearchTestWine(t, harness, appellationA, "blanc", year-2, year+2, 3)
	createSearchTestWine(t, harness, appellationB, "blanc", year-2, year+2, 3)

	results := doSearch(t, harness, "?appellation_id="+itoa(appellationA))

	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}
	if !containsWineID(results, wineA.ID) {
		t.Errorf("Expected result to include wine from appellation A")
	}
}

func TestSearchByMealFiltersToPairedAppellationColor(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)
	year := time.Now().Year()
	appellation := createTestAppellation(t, harness, "Chablis")
	otherAppellation := createTestAppellation(t, harness, "Pommard")
	meal := createTestMeal(t, harness, "Oysters")

	harness.Do("POST", "/meal-pairings", map[string]interface{}{
		"appellation_id": appellation,
		"color":          "blanc",
		"meal_id":        meal,
	})

	paired := createSearchTestWine(t, harness, appellation, "blanc", year-2, year+2, 3)
	createSearchTestWine(t, harness, appellation, "rouge", year-2, year+2, 3)
	createSearchTestWine(t, harness, otherAppellation, "blanc", year-2, year+2, 3)

	results := doSearch(t, harness, "?meal_id="+itoa(meal))

	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}
	if !containsWineID(results, paired.ID) {
		t.Errorf("Expected result to include wine paired via appellation+color")
	}
}

func TestSearchByReadyNowAlone(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)
	year := time.Now().Year()
	appellation := createTestAppellation(t, harness, "Chinon")

	ready := createSearchTestWine(t, harness, appellation, "rouge", year-2, year+2, 3)
	tooYoung := createSearchTestWine(t, harness, appellation, "rouge", year+5, year+10, 3)
	pastPeak := createSearchTestWine(t, harness, appellation, "rouge", year-10, year-1, 3)

	results := doSearch(t, harness, "?ready_now=true")

	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}
	if !containsWineID(results, ready.ID) {
		t.Errorf("Expected ready wine to be included")
	}
	if containsWineID(results, tooYoung.ID) || containsWineID(results, pastPeak.ID) {
		t.Errorf("Expected too_young/past_peak wines to be excluded when ready_now is set")
	}
}

func TestSearchWithoutReadyNowIncludesFlaggedResults(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)
	year := time.Now().Year()
	appellation := createTestAppellation(t, harness, "Chinon")

	ready := createSearchTestWine(t, harness, appellation, "rouge", year-2, year+2, 3)
	tooYoung := createSearchTestWine(t, harness, appellation, "rouge", year+5, year+10, 3)
	pastPeak := createSearchTestWine(t, harness, appellation, "rouge", year-10, year-1, 3)

	results := doSearch(t, harness, "?appellation_id="+itoa(appellation))

	if len(results) != 3 {
		t.Fatalf("Expected 3 results, got %d", len(results))
	}

	statuses := map[int]string{}
	for _, r := range results {
		statuses[r.ID] = r.GardeStatus
	}
	if statuses[ready.ID] != "ready" {
		t.Errorf("Expected ready status, got %q", statuses[ready.ID])
	}
	if statuses[tooYoung.ID] != "too_young" {
		t.Errorf("Expected too_young status, got %q", statuses[tooYoung.ID])
	}
	if statuses[pastPeak.ID] != "past_peak" {
		t.Errorf("Expected past_peak status, got %q", statuses[pastPeak.ID])
	}
}

func TestSearchGardeStatusWithPartialOrMissingBounds(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)
	year := time.Now().Year()
	appellation := createTestAppellation(t, harness, "Bandol")

	past := year - 1
	future := year + 1

	unassessed := createSearchTestWineWithOptionalGarde(t, harness, appellation, "rouge", nil, nil, 3)
	startOnlyTooYoung := createSearchTestWineWithOptionalGarde(t, harness, appellation, "rouge", &future, nil, 3)
	startOnlyReady := createSearchTestWineWithOptionalGarde(t, harness, appellation, "rouge", &past, nil, 3)
	endOnlyReady := createSearchTestWineWithOptionalGarde(t, harness, appellation, "rouge", nil, &future, 3)
	endOnlyPastPeak := createSearchTestWineWithOptionalGarde(t, harness, appellation, "rouge", nil, &past, 3)

	results := doSearch(t, harness, "?appellation_id="+itoa(appellation))

	statuses := map[int]string{}
	for _, r := range results {
		statuses[r.ID] = r.GardeStatus
	}
	if statuses[unassessed.ID] != "unassessed" {
		t.Errorf("Expected unassessed status for wine with no garde bounds, got %q", statuses[unassessed.ID])
	}
	if statuses[startOnlyTooYoung.ID] != "too_young" {
		t.Errorf("Expected too_young for future start bound with no end, got %q", statuses[startOnlyTooYoung.ID])
	}
	if statuses[startOnlyReady.ID] != "ready" {
		t.Errorf("Expected ready for past start bound with no end, got %q", statuses[startOnlyReady.ID])
	}
	if statuses[endOnlyReady.ID] != "ready" {
		t.Errorf("Expected ready for future end bound with no start, got %q", statuses[endOnlyReady.ID])
	}
	if statuses[endOnlyPastPeak.ID] != "past_peak" {
		t.Errorf("Expected past_peak for past end bound with no start, got %q", statuses[endOnlyPastPeak.ID])
	}
}

func TestSearchReadyNowExcludesUnassessed(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)
	appellation := createTestAppellation(t, harness, "Cahors")

	unassessed := createSearchTestWineWithOptionalGarde(t, harness, appellation, "rouge", nil, nil, 3)

	results := doSearch(t, harness, "?ready_now=true")

	if containsWineID(results, unassessed.ID) {
		t.Errorf("Expected unassessed wine to be excluded from ready_now results")
	}
}

func TestSearchCombinesFiltersWithAND(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)
	year := time.Now().Year()
	appellationA := createTestAppellation(t, harness, "Chablis")
	appellationB := createTestAppellation(t, harness, "Sancerre")

	matching := createSearchTestWine(t, harness, appellationA, "blanc", year-2, year+2, 3)
	createSearchTestWine(t, harness, appellationA, "blanc", year+5, year+10, 3)
	createSearchTestWine(t, harness, appellationB, "blanc", year-2, year+2, 3)

	results := doSearch(t, harness, "?appellation_id="+itoa(appellationA)+"&ready_now=true")

	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}
	if !containsWineID(results, matching.ID) {
		t.Errorf("Expected only the appellation+ready_now match to be returned")
	}
}

func TestSearchCombinesMealWithReadyNowAndColor(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)
	year := time.Now().Year()
	appellation := createTestAppellation(t, harness, "Chablis")
	meal := createTestMeal(t, harness, "Oysters")

	harness.Do("POST", "/meal-pairings", map[string]interface{}{
		"appellation_id": appellation,
		"color":          "blanc",
		"meal_id":        meal,
	})

	matching := createSearchTestWine(t, harness, appellation, "blanc", year-2, year+2, 3)
	pairedButTooYoung := createSearchTestWine(t, harness, appellation, "blanc", year+5, year+10, 3)
	readyButNotPaired := createSearchTestWine(t, harness, appellation, "rouge", year-2, year+2, 3)

	results := doSearch(t, harness, "?meal_id="+itoa(meal)+"&color=blanc&ready_now=true")

	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}
	if !containsWineID(results, matching.ID) {
		t.Errorf("Expected only the meal+color+ready_now match to be returned")
	}
	if containsWineID(results, pairedButTooYoung.ID) {
		t.Errorf("Expected too_young paired wine to be excluded when ready_now is set")
	}
	if containsWineID(results, readyButNotPaired.ID) {
		t.Errorf("Expected wine with unpaired color to be excluded despite being ready")
	}
}

func TestSearchExcludesZeroQuantityByDefault(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)
	year := time.Now().Year()
	appellation := createTestAppellation(t, harness, "Volnay")

	inStock := createSearchTestWine(t, harness, appellation, "rouge", year-2, year+2, 3)
	outOfStock := createSearchTestWine(t, harness, appellation, "rouge", year-2, year+2, 0)

	results := doSearch(t, harness, "?appellation_id="+itoa(appellation))

	if !containsWineID(results, inStock.ID) {
		t.Errorf("Expected in-stock wine to be included")
	}
	if containsWineID(results, outOfStock.ID) {
		t.Errorf("Expected zero-quantity wine to be excluded")
	}
}

func TestSearchByColorAlone(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)
	year := time.Now().Year()
	appellation := createTestAppellation(t, harness, "Anjou")

	rouge := createSearchTestWine(t, harness, appellation, "rouge", year-2, year+2, 3)
	blanc := createSearchTestWine(t, harness, appellation, "blanc", year-2, year+2, 3)

	results := doSearch(t, harness, "?color=rouge")

	if !containsWineID(results, rouge.ID) {
		t.Errorf("Expected rouge wine to be included")
	}
	if containsWineID(results, blanc.ID) {
		t.Errorf("Expected blanc wine to be excluded")
	}
}

func TestSearchRejectsInvalidColor(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)

	resp := harness.Do("GET", "/search?color=orange", nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}
	if code := harness.ErrorCode(resp); code != "invalid_color" {
		t.Errorf("Expected error code 'invalid_color', got %q", code)
	}
}

func resultIDs(results []db.WineSearchResult) []int {
	ids := make([]int, len(results))
	for i, r := range results {
		ids[i] = r.ID
	}
	return ids
}

func TestSearchDefaultsToAppellationAscending(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)
	year := time.Now().Year()
	appellationB := createTestAppellation(t, harness, "Sancerre")
	appellationA := createTestAppellation(t, harness, "Chablis")

	wineB := createSearchTestWine(t, harness, appellationB, "blanc", year-2, year+2, 3)
	wineA := createSearchTestWine(t, harness, appellationA, "blanc", year-2, year+2, 3)

	results := doSearch(t, harness, "")

	if got, want := resultIDs(results), []int{wineA.ID, wineB.ID}; !slicesEqual(got, want) {
		t.Errorf("Expected order %v (Chablis before Sancerre), got %v", want, got)
	}
}

func TestSearchSortByProducerDescending(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)
	year := time.Now().Year()
	appellation := createTestAppellation(t, harness, "Chinon")

	producerZID := createTestProducer(t, harness, "Zin Domaine")
	producerAID := createTestProducer(t, harness, "Alpha Domaine")

	wineZ := createWineForProducer(t, harness, producerZID, appellation, year)
	wineA := createWineForProducer(t, harness, producerAID, appellation, year)

	results := doSearch(t, harness, "?sort_by=producer&sort_dir=desc")

	if got, want := resultIDs(results), []int{wineZ.ID, wineA.ID}; !slicesEqual(got, want) {
		t.Errorf("Expected order %v (Zin before Alpha, descending), got %v", want, got)
	}
}

func TestSearchSortByMillesimePutsNullsLastBothDirections(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)
	appellation := createTestAppellation(t, harness, "Chinon")

	nv := createSearchTestWineWithOptionalGarde(t, harness, appellation, "rouge", nil, nil, 3)
	vintage := createWineWithMillesime(t, harness, appellation, 2018)

	ascending := doSearch(t, harness, "?sort_by=millesime&sort_dir=asc")
	if got, want := resultIDs(ascending), []int{vintage.ID, nv.ID}; !slicesEqual(got, want) {
		t.Errorf("Expected NV last ascending, got order %v want %v", got, want)
	}

	descending := doSearch(t, harness, "?sort_by=millesime&sort_dir=desc")
	if got, want := resultIDs(descending), []int{vintage.ID, nv.ID}; !slicesEqual(got, want) {
		t.Errorf("Expected NV last descending too, got order %v want %v", got, want)
	}
}

func TestSearchSortByCreatedAt(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)
	appellation := createTestAppellation(t, harness, "Chinon")

	first := createWineWithMillesime(t, harness, appellation, 2018)
	second := createWineWithMillesime(t, harness, appellation, 2015)

	ascending := doSearch(t, harness, "?sort_by=created_at&sort_dir=asc")
	if got, want := resultIDs(ascending), []int{first.ID, second.ID}; !slicesEqual(got, want) {
		t.Errorf("Expected oldest first ascending, got %v want %v", got, want)
	}

	descending := doSearch(t, harness, "?sort_by=created_at&sort_dir=desc")
	if got, want := resultIDs(descending), []int{second.ID, first.ID}; !slicesEqual(got, want) {
		t.Errorf("Expected newest first descending, got %v want %v", got, want)
	}
}

func TestSearchSortByStatusFollowsGlossaryOrder(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)
	year := time.Now().Year()
	appellation := createTestAppellation(t, harness, "Bandol")

	tooYoung := createSearchTestWine(t, harness, appellation, "rouge", year+5, year+10, 3)
	ready := createSearchTestWine(t, harness, appellation, "rouge", year-2, year+2, 3)
	pastPeak := createSearchTestWine(t, harness, appellation, "rouge", year-10, year-1, 3)
	unassessed := createSearchTestWineWithOptionalGarde(t, harness, appellation, "rouge", nil, nil, 3)

	results := doSearch(t, harness, "?sort_by=status&sort_dir=asc")

	want := []int{tooYoung.ID, ready.ID, pastPeak.ID, unassessed.ID}
	if got := resultIDs(results); !slicesEqual(got, want) {
		t.Errorf("Expected too_young,ready,past_peak,unassessed order, got %v want %v", got, want)
	}
}

func TestSearchSortByStatusOrdersWithinStatusByGardeDebut(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)
	year := time.Now().Year()
	appellation := createTestAppellation(t, harness, "Bandol")

	// Creation order differs from garde_debut order so the producer/id
	// fallback can't satisfy the assertions by accident.
	mid := createSearchTestWine(t, harness, appellation, "rouge", year-2, year+5, 3)
	earliest := createSearchTestWine(t, harness, appellation, "rouge", year-6, year+5, 3)
	fin := year + 5
	noDebut := createSearchTestWineWithOptionalGarde(t, harness, appellation, "rouge", nil, &fin, 3)
	latest := createSearchTestWine(t, harness, appellation, "rouge", year-1, year+5, 3)

	ascending := doSearch(t, harness, "?sort_by=status&sort_dir=asc")
	if got, want := resultIDs(ascending), []int{earliest.ID, mid.ID, latest.ID, noDebut.ID}; !slicesEqual(got, want) {
		t.Errorf("Expected ascending garde_debut with unset last, got %v want %v", got, want)
	}

	descending := doSearch(t, harness, "?sort_by=status&sort_dir=desc")
	if got, want := resultIDs(descending), []int{latest.ID, mid.ID, earliest.ID, noDebut.ID}; !slicesEqual(got, want) {
		t.Errorf("Expected descending garde_debut with unset last, got %v want %v", got, want)
	}
}

func TestSearchSortTieBreaksByProducerThenID(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)
	year := time.Now().Year()
	appellation := createTestAppellation(t, harness, "Chinon")

	producerBID := createTestProducer(t, harness, "Beta Domaine")
	producerAID := createTestProducer(t, harness, "Alpha Domaine")

	wineB := createWineForProducer(t, harness, producerBID, appellation, year)
	wineA := createWineForProducer(t, harness, producerAID, appellation, year)

	results := doSearch(t, harness, "?sort_by=appellation&sort_dir=asc")

	if got, want := resultIDs(results), []int{wineA.ID, wineB.ID}; !slicesEqual(got, want) {
		t.Errorf("Expected producer-name tie-break Alpha before Beta, got %v want %v", got, want)
	}
}

func TestSearchRejectsInvalidSortBy(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)

	resp := harness.Do("GET", "/search?sort_by=quantity", nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}
	if code := harness.ErrorCode(resp); code != "invalid_sort" {
		t.Errorf("Expected error code 'invalid_sort', got %q", code)
	}
}

func TestSearchRejectsInvalidSortDir(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)

	resp := harness.Do("GET", "/search?sort_dir=sideways", nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}
	if code := harness.ErrorCode(resp); code != "invalid_sort" {
		t.Errorf("Expected error code 'invalid_sort', got %q", code)
	}
}

func createWineWithMillesime(t *testing.T, harness *test.Harness, appellationID, millesime int) db.Wine {
	t.Helper()

	producerID := createTestProducer(t, harness, uniqueTestProducerName("Test Producer"))

	resp := harness.Do("POST", "/wines", map[string]interface{}{
		"millesime":        millesime,
		"appellation_id":   appellationID,
		"producer_id":      producerID,
		"color":            "rouge",
		"initial_quantity": 1,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status %d creating wine, got %d", http.StatusCreated, resp.StatusCode)
	}

	var wine db.Wine
	harness.JSONResponse(resp, &wine)
	return applyQuantityAdjustment(t, harness, wine.ID, 3)
}

func createWineForProducer(t *testing.T, harness *test.Harness, producerID, appellationID, year int) db.Wine {
	t.Helper()

	resp := harness.Do("POST", "/wines", map[string]interface{}{
		"appellation_id":   appellationID,
		"producer_id":      producerID,
		"color":            "rouge",
		"garde_debut":      year - 2,
		"garde_fin":        year + 2,
		"initial_quantity": 1,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status %d creating wine, got %d", http.StatusCreated, resp.StatusCode)
	}

	var wine db.Wine
	harness.JSONResponse(resp, &wine)
	return applyQuantityAdjustment(t, harness, wine.ID, 3)
}

func slicesEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func itoa(n int) string {
	return strconv.Itoa(n)
}
