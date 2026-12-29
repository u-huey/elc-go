package presentation

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/u-huey/elc-go/internal/news/domain"
)

func TestUnlabelledNewsKeepsItsOldSnapshotShape(t *testing.T) {
	data, err := json.Marshal(toNewsResponse(&domain.News{}))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "topic_labels") {
		t.Fatalf("yêu cầu chờ duyệt mở trước đó sẽ bị báo nội dung đã đổi: %s", data)
	}
}
