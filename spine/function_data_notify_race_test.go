package spine

import (
	"testing"

	"github.com/enbility/spine-go/model"
	"github.com/enbility/spine-go/util"
)

// The notify path stores the incoming payload as the function data and hands the
// same pointer to event handlers, which run in their own goroutines. A later
// partial notify writes into that same data, so a handler that reads the payload
// races with it. Run with -race.

func newNotifyRaceFixture(t *testing.T) (*FunctionData[model.LoadControlLimitListDataType], *model.LoadControlLimitListDataType) {
	t.Helper()
	fd := NewFunctionData[model.LoadControlLimitListDataType](model.FunctionTypeLoadControlLimitListData)
	full := &model.LoadControlLimitListDataType{
		LoadControlLimitData: []model.LoadControlLimitDataType{
			{
				LimitId:       util.Ptr(model.LoadControlLimitIdType(1)),
				IsLimitActive: util.Ptr(false),
			},
		},
	}
	// full notify, as processNotify does it: store the payload and keep the same pointer for the event
	if _, err := fd.UpdateData(false, true, full, nil, nil, nil); err != nil {
		t.Fatalf("full notify failed: %v", err)
	}
	return fd, full
}

func partialLimitPayload() *model.LoadControlLimitListDataType {
	return &model.LoadControlLimitListDataType{
		LoadControlLimitData: []model.LoadControlLimitDataType{
			{
				LimitId:       util.Ptr(model.LoadControlLimitIdType(1)),
				IsLimitActive: util.Ptr(true),
			},
		},
	}
}

// Expected to FAIL under -race on main: the handler reads the notified payload while
// the partial notify writes the same slice element, with no synchronisation between them.
func TestNotifyPayloadReadByHandlerRacesWithPartialNotify(t *testing.T) {
	fd, payload := newNotifyRaceFixture(t)

	done := make(chan bool)
	go func() { // async handler, as events.Publish runs handlers
		seen := *payload.LoadControlLimitData[0].IsLimitActive
		done <- seen
	}()

	if _, err := fd.UpdateData(false, true, partialLimitPayload(), model.NewFilterTypePartial(), nil, nil); err != nil {
		t.Fatalf("partial notify failed: %v", err)
	}
	<-done
}

// Refutation control: the handler reads and reports before the partial notify starts,
// so the channel gives a happens-before edge. Expected to PASS under -race on main.
func TestNotifyPayloadReadByHandlerBeforePartialNotifyIsSynchronised(t *testing.T) {
	fd, payload := newNotifyRaceFixture(t)

	done := make(chan bool)
	go func() {
		done <- *payload.LoadControlLimitData[0].IsLimitActive
	}()
	seen := <-done
	if seen {
		t.Fatalf("handler saw a value from after the notify it was given")
	}

	if _, err := fd.UpdateData(false, true, partialLimitPayload(), model.NewFilterTypePartial(), nil, nil); err != nil {
		t.Fatalf("partial notify failed: %v", err)
	}
}
