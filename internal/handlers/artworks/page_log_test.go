package artworks

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/logger"
)

func TestInvalidPageNumberIsNotLogged(t *testing.T) {
	app := newArtworkSearchApp(t)
	app.Settings().Logs.MaxDays = 1
	var logged []string
	app.OnModelCreate(core.LogsTableName).BindFunc(func(e *core.ModelEvent) error {
		if entry, ok := e.Model.(*core.Log); ok {
			data, err := json.Marshal(entry.Data)
			if err != nil {
				return err
			}
			logged = append(logged, entry.Message+string(data))
		}
		return e.Next()
	})

	event := &core.RequestEvent{App: app}
	event.Request = httptest.NewRequest(http.MethodGet, "/artworks?page=visitor-value", nil)
	event.Response = httptest.NewRecorder()
	_ = searchWithCheckpoint(app, event, nil)

	handler, ok := app.Logger().Handler().(*logger.BatchHandler)
	if !ok {
		t.Fatalf("logger handler = %T, want BatchHandler", app.Logger().Handler())
	}
	if err := handler.WriteAll(context.WithValue(context.Background(), logger.BlockKey, true)); err != nil {
		t.Fatalf("flush logs: %v", err)
	}
	all := strings.Join(logged, "\n")
	if !strings.Contains(all, "Invalid page number") {
		t.Fatalf("rejection was not logged: %s", all)
	}
	if strings.Contains(all, "visitor-value") {
		t.Errorf("log contains the query value: %s", all)
	}
}
