package gate

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Miklakapi/onepeek/internal/config"
)

func newGate() *Gate {
	return New([]config.AppConfig{
		{Name: "affine", OpenFor: time.Minute, MaxOpen: 150 * time.Second},
		{Name: "blog", OpenFor: time.Hour, MaxOpen: time.Hour},
	})
}

// In a synctest bubble the clock moves only when the test sleeps.
func TestClosedUntilOpened(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gate := newGate()
		if gate.Pass("affine") {
			t.Error("passed before the click")
		}

		gate.Open("affine")
		if !gate.Pass("affine") {
			t.Error("did not pass after the click")
		}
		if gate.Pass("blog") {
			t.Error("the click opened another app")
		}
	})
}

func TestClosesWithoutRequests(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gate := newGate()
		gate.Open("affine")

		time.Sleep(time.Minute)
		if gate.Pass("affine") {
			t.Error("passed after open_for")
		}
	})
}

func TestRequestsKeepItOpenUpToMaxOpen(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gate := newGate()
		gate.Open("affine")

		for passed := 50 * time.Second; passed < 150*time.Second; passed += 50 * time.Second {
			time.Sleep(50 * time.Second)
			if !gate.Pass("affine") {
				t.Fatalf("closed after %s", passed)
			}
		}

		time.Sleep(50 * time.Second)
		if gate.Pass("affine") {
			t.Error("passed after max_open")
		}
	})
}

func TestClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gate := newGate()
		gate.Open("affine")
		gate.Close("affine")

		if gate.Pass("affine") {
			t.Error("passed after closing")
		}
	})
}

func TestStatuses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gate := newGate()
		gate.Open("blog")
		time.Sleep(time.Minute)

		want := []Status{{Name: "affine"}, {Name: "blog", Left: 59 * time.Minute}}
		got := gate.Statuses()
		if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
			t.Errorf("Statuses() = %+v", got)
		}
	})
}

func TestUnknownApp(t *testing.T) {
	gate := newGate()
	if !errors.Is(gate.Open("nope"), ErrUnknownApp) || !errors.Is(gate.Close("nope"), ErrUnknownApp) || gate.Pass("nope") {
		t.Error("an unknown app was accepted")
	}
}
