package workbench

import (
	"testing"

	"github.com/1lck/Lithe-IDEA/desktop/internal/i18n"
	"github.com/vivaui/viva/gfx"
)

// The tab strip and the sidebar overview also show the title. Only the
// button in the editor header, to the left of the sidebar, is a switcher.
func switcherAnchors(t *testing.T, h *harness, tab, sidebar string) (gfx.Point, gfx.Point) {
	t.Helper()
	right := h.pageHit(sidebar).Bounds
	for _, hit := range h.driver.Snapshot().Hits {
		if hit.Role == gfx.RoleButton && hit.Label == tab && !hit.IsLabel && hit.Bounds.Width > 0 && hit.Bounds.Height > 0 && hit.Bounds.X < right.X {
			return center(hit.Bounds), center(right)
		}
	}
	t.Fatalf("no editor switcher named %q", tab)
	return gfx.Point{}, gfx.Point{}
}

func visibleSwitcherSearches(h *harness) []gfx.Rect {
	label := i18n.Shared(h.app.language(), "desktop.agents.switcher.search")
	var searches []gfx.Rect
	for _, hit := range h.driver.Snapshot().Hits {
		if hit.Label == label && !hit.IsLabel && hit.Bounds.Width > 0 && hit.Bounds.Height > 0 && hit.Role == gfx.RoleTextField {
			searches = append(searches, hit.Bounds)
		}
	}
	return searches
}

func TestAgentSwitcherOnlyOpensAtClickedHeader(t *testing.T) {
	for _, placement := range []string{"all-in-editor", "both-occupied"} {
		t.Run(placement, func(t *testing.T) {
			tab := sampleAgentConversation()
			tab.title = "Review changes"
			h, _ := showAgentConversationWith(t, tab)
			a := h.app
			v := &a.agentsView
			sidebar := i18n.SharedFormat(a.language(), "desktop.agents.allInEditorPill", map[string]string{"count": "1"})
			if placement == "both-occupied" {
				side := sampleAgentConversation()
				side.transcript.Session = "agent-2"
				side.title = "Inspect tests"
				v.conversations = append(v.conversations, side)
				sidebar = side.title
			}
			a.openAgentTab(a.project, tab)
			h.redraw()
			h.settleChain()
			editor, side := switcherAnchors(t, h, tab.title, sidebar)
			open := func(point gfx.Point) {
				t.Helper()
				h.click(point)
				boxes := visibleSwitcherSearches(h)
				if len(boxes) != 1 {
					t.Fatalf("click at %v: want one search, got %d at %v", point, len(boxes), boxes)
				}
				inEditor := center(boxes[0]).X < (editor.X+side.X)/2
				if inEditor != (point == editor) {
					t.Fatalf("click at %v: expected a single search under that header, got %v (editor %v, sidebar %v)", point, boxes, editor, side)
				}
			}
			closed := func() {
				t.Helper()
				if boxes := visibleSwitcherSearches(h); len(boxes) != 0 || v.menu != agentsMenuNone || v.menuFor != nil {
					t.Fatalf("switcher not dismissed: menu=%v, searches=%v", v.menu, boxes)
				}
			}
			open(editor)
			h.click(center(visibleSwitcherSearches(h)[0]))
			if err := h.driver.Type("review"); err != nil {
				t.Fatal(err)
			}
			h.settleChain()
			if v.switcherQuery != "review" {
				t.Fatal("switcher did not accept the query")
			}
			open(side)
			if v.switcherQuery != "" {
				t.Fatal("the next header inherited a search")
			}
			open(editor)
			h.click(editor)
			closed()
			open(side)
			h.key(gfx.KeyEscape)
			h.settleChain()
			closed()
			open(editor)
			h.click(gfx.Point{X: editor.X, Y: editor.Y + 360})
			closed()
			open(side)
			h.click(side)
			closed()

			// Removing the owner can also happen without an outside click.
			open(editor)
			a.closeAgentTab(a.project, tab)
			h.redraw()
			h.settleChain()
			closed()
		})
	}
}
