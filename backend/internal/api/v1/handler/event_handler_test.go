package handler

import (
	"net/http"
	"testing"
	"time"

	"github.com/davidhoo/relive/internal/model"
	"github.com/davidhoo/relive/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestEventHandlerListEvents_WithFiltersAndSort(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Event{}))

	repo := repository.NewEventRepository(db)
	h := NewEventHandler(nil, repo, db)

	coverID := uint(1)
	base := time.Date(2025, 10, 1, 9, 0, 0, 0, time.UTC)
	require.NoError(t, repo.Create(&model.Event{
		StartTime:       base,
		EndTime:         base.Add(time.Hour),
		PhotoCount:      10,
		Location:        "威海",
		PrimaryCategory: "人物",
		PrimaryTag:      "钓鱼",
		EventScore:      120.5,
		CoverPhotoID:    &coverID,
	}))
	require.NoError(t, repo.Create(&model.Event{
		StartTime:       base.Add(24 * time.Hour),
		EndTime:         base.Add(25 * time.Hour),
		PhotoCount:      3,
		Location:        "北京",
		PrimaryCategory: "日常",
		PrimaryTag:      "随手拍",
		EventScore:      0,
		CoverPhotoID:    &coverID,
	}))

	recorder := performJSONRequest(t, http.MethodGet, "/api/v1/events?page=1&page_size=20&scored_only=true&sort_by=event_score&search=威海", nil, nil, h.ListEvents)
	require.Equal(t, http.StatusOK, recorder.Code)

	resp := decodeAPIResponse(t, recorder)
	require.True(t, resp.Success)

	paged := decodeResponseData[model.PagedResponse](t, resp)
	assert.Equal(t, int64(1), paged.Total)
}
