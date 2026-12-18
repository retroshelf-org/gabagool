package gabagool

import (
	"testing"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
)

// refreshing is a Refresh that reports next once, then nothing.
func refreshing(next ListUpdate) func() (ListUpdate, bool) {
	sent := false
	return func() (ListUpdate, bool) {
		if sent {
			return ListUpdate{}, false
		}
		sent = true
		return next, true
	}
}

func TestRefreshKeepsTheCursorOnTheSameItemByMetadata(t *testing.T) {
	opts := testOptions(0)
	opts.Items = []MenuItem{{Text: "A", Metadata: 1}, {Text: "B", Metadata: 2}, {Text: "C", Metadata: 3}}
	opts.SelectedIndex = 1
	opts.Refresh = refreshing(ListUpdate{
		Items:           []MenuItem{{Text: "New", Metadata: 0}, {Text: "A", Metadata: 1}, {Text: "B renamed", Metadata: 2}},
		FooterHelpItems: []FooterHelpItem{{ButtonName: "A", HelpText: "Refreshed"}},
	})
	s := newTestScreen(t, opts)
	if got := s.List.State.Selected; got != 2 {
		t.Fatalf("cursor on %d, want 2 (the same item)", got)
	}
	if got := s.Footer.Items; len(got) != 1 || got[0].HelpText != "Refreshed" {
		t.Fatalf("footer %+v, want the update's", got)
	}
	if o := pressButton(s, constants.VirtualButtonA); !o.Done {
		t.Fatal("A did not choose")
	}
	res, err := s.Result()
	if err != nil {
		t.Fatal(err)
	}
	if res.Items[res.Selected[0]].Text != "B renamed" {
		t.Fatalf("chose %q from %+v", res.Items[res.Selected[0]].Text, res.Items)
	}
}

func TestRefreshMatchesItemsWithoutMetadataByText(t *testing.T) {
	opts := testOptions(3)
	opts.SelectedIndex = 2
	opts.Refresh = refreshing(ListUpdate{Items: []MenuItem{{Text: "Item 2"}, {Text: "Item 0"}}})
	s := newTestScreen(t, opts)
	if got := s.List.State.Selected; got != 0 {
		t.Fatalf("cursor on %d, want 0 (Item 2)", got)
	}
}

func TestRefreshKeepsTheCursorInRangeWhenItsItemIsGone(t *testing.T) {
	opts := testOptions(5)
	opts.SelectedIndex = 4
	opts.Refresh = refreshing(ListUpdate{Items: testItems(2)[:1]})
	s := newTestScreen(t, opts)
	if got := s.List.State.Selected; got != 0 {
		t.Fatalf("cursor on %d, want the last item left", got)
	}
}

func TestRefreshWithoutAChangeLeavesTheList(t *testing.T) {
	opts := testOptions(3)
	calls := 0
	opts.Refresh = func() (ListUpdate, bool) {
		calls++
		return ListUpdate{}, false
	}
	s := newTestScreen(t, opts)
	layoutFrame(s, 640, 480)
	if calls < 2 || len(s.List.State.Items) != 3 {
		t.Fatalf("calls %d, items %d", calls, len(s.List.State.Items))
	}
}
