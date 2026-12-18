package gabagool

import (
	"errors"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

// ListOptions configures the behavior and appearance of a List component.
type ListOptions struct {
	Title             string     // Header text displayed at the top
	Items             []MenuItem // Items to display in the list
	SelectedIndex     int        // Initially selected item index
	VisibleStartIndex int        // First visible item index (for scroll position restoration)
	MaxVisibleItems   int        // Maximum items visible at once (auto-calculated if 0)

	ShowImages bool // Display item images on the right side

	BackgroundColor sdl.Color // Screen background when neither the focused item nor the theme draws one

	InitialMultiSelectMode bool // Start in multi-select mode
	DisableBackButton      bool // Prevent B button from closing the list

	HelpTitle    string   // Title for the help overlay
	HelpText     []string // Lines of help text
	HelpExitText string   // Text shown at bottom of help overlay

	Margins         internal.Padding    // Screen edge margins
	ItemSpacing     int32               // Vertical spacing between items
	UseSmallTitle   bool                // Use smaller font for title
	TitleAlign      constants.TextAlign // Title text alignment
	TitleSpacing    int32               // Space between title and list items
	FooterText      string              // Deprecated: use FooterHelpItems
	FooterColor     sdl.Color           // Footer text color
	FooterHelpItems []FooterHelpItem    // Button hints shown in footer
	StatusBar       StatusBarOptions    // Status icons in top-right corner

	ScrollSpeed     float32 // Pixels per frame for text scrolling
	ScrollPauseTime int     // Milliseconds to pause at scroll boundaries

	InputDelay               time.Duration           // Debounce delay between inputs
	MultiSelectButton        constants.VirtualButton // Button to toggle multi-select mode
	MultiSelectConfirmButton constants.VirtualButton // Button to confirm multi-select (default: Start)
	ReorderButton            constants.VirtualButton // Button to enter reorder mode
	ActionButton             constants.VirtualButton // Primary action button (triggers ListActionTriggered)
	SecondaryActionButton    constants.VirtualButton // Secondary action (triggers ListActionSecondaryTriggered)
	TertiaryActionButton     constants.VirtualButton // Tertiary action (triggers ListActionTertiaryTriggered)
	HelpButton               constants.VirtualButton // Button to show help overlay
	SelectAllButton          constants.VirtualButton // Button to select all items
	DeselectAllButton        constants.VirtualButton // Button to deselect all items

	EmptyMessage      string    // Message shown when Items is empty
	EmptyMessageColor sdl.Color // Color for empty message

	// Header, when set, is a status block between the title and the items.
	Header *ListHeader

	// Refresh, when set, is called once a frame on the UI goroutine. When it
	// reports a change, its items, footer and header replace the list's, keeping
	// the cursor on the same item (matched by Metadata, else by Text).
	// Publish from another goroutine through something like an
	// atomic.Value and load it here.
	Refresh func() (ListUpdate, bool)

	// Tabs, when set, draw as a strip between the header and the items.
	// L1/R1 and left/right move between them (instead of paging) when
	// OnTabChange is set, which gives the tab's items, footer and header;
	// the list shows them in place. SelectedTab is the tab shown.
	Tabs        []ListTab
	SelectedTab int
	OnTabChange func(tab int) ListUpdate

	OnSelect  func(index int, item *MenuItem) // Called when selection changes
	OnReorder func(from, to int)              // Called when items are reordered
	OnL1      func(selectedIndex int) int     // Custom handler for L1 button
	OnR1      func(selectedIndex int) int     // Custom handler for R1 button
}

// ListUpdate is what a list shows after a Refresh.
type ListUpdate struct {
	Items           []MenuItem
	FooterHelpItems []FooterHelpItem
	Header          *ListHeader
	// Tabs and SelectedTab replace the list's when Tabs is set.
	Tabs        []ListTab
	SelectedTab int
}

// DefaultListOptions returns a ListOptions with sensible defaults for the given title and items.
func DefaultListOptions(title string, items []MenuItem) ListOptions {
	return ListOptions{
		Title:                    title,
		Items:                    items,
		SelectedIndex:            0,
		MaxVisibleItems:          9,
		TitleAlign:               constants.TextAlignLeft,
		FooterColor:              sdl.Color{R: 180, G: 180, B: 180, A: 255},
		ScrollSpeed:              4.0,
		ScrollPauseTime:          1250,
		InputDelay:               constants.DefaultInputDelay,
		MultiSelectButton:        constants.VirtualButtonUnassigned,
		MultiSelectConfirmButton: constants.VirtualButtonStart,
		ReorderButton:            constants.VirtualButtonUnassigned,
		ActionButton:             constants.VirtualButtonUnassigned,
		SecondaryActionButton:    constants.VirtualButtonUnassigned,
		TertiaryActionButton:     constants.VirtualButtonUnassigned,
		HelpButton:               constants.VirtualButtonUnassigned,
		SelectAllButton:          constants.VirtualButtonUnassigned,
		DeselectAllButton:        constants.VirtualButtonUnassigned,
		EmptyMessage:             "No items available",
		EmptyMessageColor:        sdl.Color{R: 255, G: 255, B: 255, A: 255},
		StatusBar:                DefaultStatusBarOptions(),
	}
}

// List displays a scrollable, selectable list of items with optional multi-select and reorder modes.
// Returns the selected items and the action that was taken. Returns ErrCancelled if the user backs out.
func List(options ListOptions) (*ListResult, error) {
	s := NewListScreen(options)
	if err := Run(s); err != nil && !errors.Is(err, ErrQuit) {
		return nil, err
	}
	return s.Result()
}
