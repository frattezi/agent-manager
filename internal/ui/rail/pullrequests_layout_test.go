package rail

import (
	"strings"
	"testing"

	"github.com/YoanWai/agent-manager/internal/ui/theme"
	"github.com/charmbracelet/x/ansi"
)

func TestPullRequestTitleKeepsWidthBeforeAuthor(t *testing.T) {
	titles := map[string]string{"latin": "Fix the flaky retry logic in the poller", "cjk": "修复轮询器中不稳定的重试逻辑并补充测试用例"}
	for name, title := range titles {
		for _, width := range []int{36, 100, 120, 150} {
			pr := PullRequest{Number: 5460, Title: title, Author: "Sindhuja", Age: "11h"}
			r := renderer{model: Model{}, ctx: RenderContext{Width: width}, palette: newPalette(theme.Palettes[0]), frame: Frame{Handles: map[string]int{}}}
			got := ansi.Strip(r.renderPullRequest(treeRow{pr: pr}, false, width, "", "", "").text)
			if w := ansi.StringWidth(got); w != width {
				t.Errorf("%s@%d width = %d", name, width, w)
			}
			if !strings.Contains(got, "#5460") {
				t.Errorf("%s@%d lost the number: %q", name, width, got)
			}
			if width == 36 && (strings.Contains(got, "Sindhuja") || !strings.Contains(got, string([]rune(title)[:2]))) {
				t.Errorf("%s@%d should keep title, drop author: %q", name, width, got)
			}
			if width >= 100 && !strings.Contains(got, "Sindhuja") {
				t.Errorf("%s@%d dropped author though the title fits: %q", name, width, got)
			}
		}
	}
}
