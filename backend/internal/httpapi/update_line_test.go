package httpapi

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	appdb "lrc-translate/backend/internal/db"
)

func TestUpdateLineConfirmsReviewWithoutChangingMethod(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gdb, err := appdb.Open("sqlite", filepath.Join(t.TempDir(), "test.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := gdb.DB()
	t.Cleanup(func() { sqlDB.Close() }) // Windows cannot remove an open file
	track := appdb.Track{ID: "t1", Lines: []appdb.Line{{
		Translation: "hello", Method: appdb.MethodMT, NeedsReview: true,
	}}}
	if err := gdb.Create(&track).Error; err != nil {
		t.Fatal(err)
	}

	router := NewRouter(NewServer(gdb, nil, nil, "", false, "", nil), "", "")
	req := httptest.NewRequest(http.MethodPut, "/api/tracks/t1/lines/1", strings.NewReader(`{"needs_review":false}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}

	var line appdb.Line
	gdb.First(&line, 1)
	if line.NeedsReview || line.Method != appdb.MethodMT || line.Translation != "hello" {
		t.Fatalf("got needs_review=%v method=%q translation=%q", line.NeedsReview, line.Method, line.Translation)
	}
}
