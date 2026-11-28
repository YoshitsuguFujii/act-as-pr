package main

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCommitDetailRailNavigatesAndFollowsHistory(t *testing.T) {
	if os.Getenv("ACT_AS_PR_BROWSER_TEST") != "1" {
		t.Skip("browser test is opt in")
	}
	if _, err := exec.LookPath("browser-use"); err != nil {
		t.Skip("browser-use is unavailable")
	}
	args := []string{"--session", "act-as-pr-commit-rail-test"}
	runBrowser := func(t *testing.T, command, value string) string {
		t.Helper()
		output, err := exec.Command("browser-use", append(args, command, value)...).CombinedOutput()
		if err != nil {
			t.Fatalf("browser-use %s: %v: %s", command, err, output)
		}
		return strings.TrimSpace(string(output))
	}
	defer exec.Command("browser-use", append(args, "close")...).Run()
	openPreview := func(t *testing.T, app App) {
		t.Helper()
		page, err := renderApp(app)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "preview.html")
		if err := os.WriteFile(path, page, 0600); err != nil {
			t.Fatal(err)
		}
		runBrowser(t, "open", (&url.URL{Scheme: "file", Path: path}).String())
	}
	diff := View{Files: []File{{Path: "parser.go", Status: "modified"}}}
	finishView(&diff, "commit-1")
	openPreview(t, App{
		Repository: "example",
		Commits: []Commit{
			{SHA: "abc1234567", ShortSHA: "abc1234", Subject: "Update parser", Diff: diff},
			{SHA: "def7654321", ShortSHA: "def7654", Subject: "Rename fixtures"},
		},
		Uncommitted: &View{},
	})
	check := func(t *testing.T, script string) {
		t.Helper()
		if result := runBrowser(t, "eval", script); !strings.Contains(result, "PASS") || strings.Contains(result, "FAIL:") {
			t.Fatalf("commit detail navigation: %s", result)
		}
	}
	check(t, `(() => {
		const visible = el => Boolean(el?.getClientRects().length);
		const rail = document.querySelector('nav[aria-label="Commit navigation"]');
		const click = selector => document.querySelector(selector).click();
		if (visible(rail)) return 'FAIL: rail visible on Files changed';
		click('[data-tab="commits"]');
		if (visible(rail)) return 'FAIL: rail visible on commit list';
		click('.commit-item');
		if (!visible(rail)) return 'FAIL: rail missing from commit detail';
		const body = document.querySelector('.commit-detail:not([hidden]) .workspace');
		const viewed = body.querySelector('.viewed-toggle');
		window.railTestLayout = JSON.stringify([body.clientWidth, viewed.getBoundingClientRect().x]);
		document.querySelector('[data-set-mode="split"]').focus();
		return 'PASS';
	})()`)
	runBrowser(t, "keys", "Tab")
	check(t, `(() => {
		const rail = document.querySelector('nav[aria-label="Commit navigation"]');
		const rows = [...rail.querySelectorAll('[data-commit-target]')];
		const current = () => rail.querySelector('[aria-current="true"]');
		const heading = () => document.querySelector('.commit-detail:not([hidden]) h2')?.textContent;
		if (rows.length !== 3 || current() !== rows[0]) return 'FAIL: missing marker or incorrect current commit';
		const markers = [...rail.querySelectorAll('button[aria-controls] span')];
		const lineWidths = markers.map(marker => parseFloat(getComputedStyle(marker, '::before').width));
		if (lineWidths.length !== 3 || !lineWidths.slice(1).every(width => lineWidths[0] > width)) {
			return 'FAIL: the current commit line is not highlighted';
		}
		const body = document.querySelector('.commit-detail:not([hidden]) .workspace');
		const viewed = body.querySelector('.viewed-toggle');
		const layout = () => JSON.stringify([body.clientWidth, viewed.getBoundingClientRect().x]);
		const trigger = rail.querySelector('button[aria-controls]');
		if (layout() !== window.railTestLayout) return 'FAIL: opening the rail moved the diff or Viewed button';
		const panel = document.getElementById(trigger?.getAttribute('aria-controls'));
		if (!panel || getComputedStyle(panel).visibility !== 'visible') return 'FAIL: keyboard focus did not open the floating panel';
		if (panel.querySelector('h3')?.textContent !== '2 commits') return 'FAIL: missing commit count above the list';
		if (panel.getBoundingClientRect().height >= innerHeight / 2) return 'FAIL: a short list did not fit to its content';
		const style = getComputedStyle(panel);
		if (!style.transitionProperty.includes('opacity') || !style.transitionProperty.includes('transform') ||
			!style.transitionDuration.split(',').some(value => parseFloat(value) > 0)) return 'FAIL: panel does not fade and slide';
		trigger.blur();
		const closing = getComputedStyle(panel);
		if (closing.visibility !== 'visible' || !closing.transitionDelay.split(',').some(value => parseFloat(value) > 0)) {
			return 'FAIL: the panel did not stay open briefly after focus left';
		}
		trigger.focus();
		const labels = rows.map(row => [row.querySelector('span').textContent, row.querySelector('code').textContent]);
		if (JSON.stringify(labels) !== JSON.stringify([
			['Update parser', 'abc1234'], ['Rename fixtures', 'def7654'], ['Uncommitted changes', 'HEAD → worktree']
		])) return 'FAIL: incorrect commit labels ' + JSON.stringify(labels);
		rows[1].click();
		if (heading() !== 'Rename fixtures' || current() !== rows[1]) return 'FAIL: commit navigation did not update detail and marker';
		rows[2].click();
		if (!heading()?.startsWith('Uncommitted changes') || current() !== rows[2]) return 'FAIL: working changes did not open';
		return 'PASS';
	})()`)
	for _, step := range []struct{ direction, title string }{
		{"back", "Rename fixtures"},
		{"forward", "Uncommitted changes"},
	} {
		runBrowser(t, "eval", "history."+step.direction+"()")
		check(t, fmt.Sprintf(`(() => {
			const heading = document.querySelector('.commit-detail:not([hidden]) h2')?.textContent;
			const current = document.querySelector('nav[aria-label="Commit navigation"] [data-commit-target][aria-current="true"] span')?.textContent;
			return heading?.startsWith(%q) && current === %q ? 'PASS' : 'FAIL: history did not restore detail and marker';
		})()`, step.title, step.title))
	}
	check(t, `(() => {
		const visible = el => Boolean(el?.getClientRects().length);
		const rail = document.querySelector('nav[aria-label="Commit navigation"]');
		const click = selector => document.querySelector(selector).click();
		click('.commit-detail:not([hidden]) [data-back-commits]');
		if (visible(rail)) return 'FAIL: rail still visible after returning to list';
		click('.commit-item');
		click('[data-tab="all"]');
		if (visible(rail)) return 'FAIL: rail still visible on All changes';
		return 'PASS';
	})()`)
	t.Run("tap markers to open and close without shifting the diff", func(t *testing.T) {
		runBrowser(t, "python", `
async def enable_touch():
    session = await browser._session.get_or_create_cdp_session()
    await session.cdp_client.send.Emulation.setTouchEmulationEnabled(
        params={'enabled': True}, session_id=session.session_id)
    await session.cdp_client.send.Emulation.setEmulatedMedia(
        params={'features': [{'name': 'prefers-reduced-motion', 'value': 'reduce'}]},
        session_id=session.session_id)
    await browser._session._cdp_set_viewport(360, 732, mobile=True)
browser._run(enable_touch())
`)
		check(t, `(() => {
			if (!matchMedia('(hover: none)').matches) return 'FAIL: touch emulation did not start';
			document.querySelector('[data-tab="commits"]').click();
			document.querySelector('.commit-item').click();
			const rail = document.querySelector('nav[aria-label="Commit navigation"]');
			const trigger = rail.querySelector('button[aria-controls]');
			const panel = document.getElementById(trigger.getAttribute('aria-controls'));
			const next = rail.querySelector('button[aria-label="Rename fixtures (def7654)"]');
			const open = () => getComputedStyle(panel).visibility === 'visible';
			const heading = () => document.querySelector('.commit-detail:not([hidden]) h2')?.textContent;
			const body = document.querySelector('.commit-detail:not([hidden]) .workspace');
			const viewed = body.querySelector('.viewed-toggle');
			const layout = () => JSON.stringify([body.clientWidth, viewed.getBoundingClientRect().x]);
			const closedLayout = layout();
			if (viewed.getBoundingClientRect().right > trigger.getBoundingClientRect().left) return 'FAIL: markers overlap Viewed';
			trigger.click();
			if (!open() || trigger.getAttribute('aria-expanded') !== 'true' || heading() !== 'Update parser') {
				return 'FAIL: tapping the closed rail did not open it in place';
			}
			if (layout() !== closedLayout) return 'FAIL: opening the rail moved the diff or Viewed button on touch';
			if (getComputedStyle(panel).transitionDuration !== '0s') return 'FAIL: the panel moves with reduced motion enabled';
			trigger.click();
			if (open() || trigger.getAttribute('aria-expanded') !== 'false' || heading() !== 'Update parser') {
				return 'FAIL: tapping a marker did not close the rail in place';
			}
			trigger.click();
			next.click();
			if (open() || heading() !== 'Rename fixtures') return 'FAIL: selecting an item did not close the rail and open the commit';
			return 'PASS';
		})()`)
	})
	t.Run("long history", func(t *testing.T) {
		commits := make([]Commit, 44)
		for i := range commits {
			sha := fmt.Sprintf("%08x", i+1)
			commits[i] = Commit{SHA: sha + "abcd", ShortSHA: sha, Subject: fmt.Sprintf("Add parser fixture %02d", i+1)}
		}
		openPreview(t, App{Repository: "example", Commits: commits})
		runBrowser(t, "python", `
async def use_tall_desktop():
    session = await browser._session.get_or_create_cdp_session()
    await session.cdp_client.send.Emulation.setTouchEmulationEnabled(
        params={'enabled': False}, session_id=session.session_id)
    await session.cdp_client.send.Emulation.setEmulatedMedia(
        params={'features': [{'name': 'prefers-reduced-motion', 'value': 'reduce'}]},
        session_id=session.session_id)
    await browser._session._cdp_set_viewport(1200, 1240)
browser._run(use_tall_desktop())
`)
		check(t, `(() => {
			if (innerHeight !== 1240 || !matchMedia('(hover: hover)').matches) return 'FAIL: tall desktop emulation did not start';
			document.querySelector('[data-tab="commits"]').click();
			document.querySelector('.commit-item').click();
			document.querySelector('[data-set-mode="split"]').focus();
			return 'PASS';
		})()`)
		runBrowser(t, "keys", "Tab")
		t.Run("card uses nearly all available height", func(t *testing.T) {
			check(t, `(() => {
				const trigger = document.querySelector('nav[aria-label="Commit navigation"] button[aria-controls]');
				const panel = document.getElementById(trigger.getAttribute('aria-controls'));
				if (getComputedStyle(panel).visibility !== 'visible') return 'FAIL: the card did not open';
				const bounds = panel.getBoundingClientRect();
				if (bounds.top <= 0 || bounds.bottom >= innerHeight || bounds.height < innerHeight * 0.9) {
					return 'FAIL: the card does not use nearly all available height: ' + bounds.height;
				}
				return 'PASS';
			})()`)
		})
		t.Run("reopening reveals the current row after scrolling", func(t *testing.T) {
			check(t, `(() => {
				const trigger = document.querySelector('nav[aria-label="Commit navigation"] button[aria-controls]');
				const panel = document.getElementById(trigger.getAttribute('aria-controls'));
				const list = panel.querySelector('.commit-rail-list');
				const current = panel.querySelector('[aria-current="true"]');
				if (current?.querySelector('span').textContent !== 'Add parser fixture 01') return 'FAIL: fixtures did not select the first commit';
				list.scrollTop = list.scrollHeight;
				if (current.getBoundingClientRect().bottom >= list.getBoundingClientRect().top) return 'FAIL: scrolling did not hide the current row';
				document.querySelector('[data-set-mode="split"]').focus();
				if (getComputedStyle(panel).visibility !== 'hidden') return 'FAIL: the card did not close';
				return 'PASS';
			})()`)
			runBrowser(t, "keys", "Tab")
			check(t, `(() => {
				const trigger = document.querySelector('nav[aria-label="Commit navigation"] button[aria-controls]');
				const panel = document.getElementById(trigger.getAttribute('aria-controls'));
				const list = panel.querySelector('.commit-rail-list').getBoundingClientRect();
				const current = panel.querySelector('[aria-current="true"]').getBoundingClientRect();
				if (getComputedStyle(panel).visibility !== 'visible' || current.top < list.top || current.bottom > list.bottom) {
					return 'FAIL: reopening did not reveal the current row';
				}
				return 'PASS';
			})()`)
		})
		t.Run("opening reveals a current row below the visible rows", func(t *testing.T) {
			check(t, `(() => {
				const trigger = document.querySelector('nav[aria-label="Commit navigation"] button[aria-controls]');
				const panel = document.getElementById(trigger.getAttribute('aria-controls'));
				const list = panel.querySelector('.commit-rail-list');
				panel.querySelector('button[aria-label="Add parser fixture 40 (00000028)"]').click();
				const current = panel.querySelector('[aria-current="true"]');
				if (current?.querySelector('span').textContent !== 'Add parser fixture 40') return 'FAIL: selecting a later commit did not update the current row';
				list.scrollTop = 0;
				if (current.getBoundingClientRect().top <= list.getBoundingClientRect().bottom) return 'FAIL: the current row is not below the visible rows';
				document.querySelector('[data-set-mode="split"]').focus();
				return 'PASS';
			})()`)
			runBrowser(t, "keys", "Tab")
			check(t, `(() => {
				const trigger = document.querySelector('nav[aria-label="Commit navigation"] button[aria-controls]');
				const panel = document.getElementById(trigger.getAttribute('aria-controls'));
				const list = panel.querySelector('.commit-rail-list').getBoundingClientRect();
				const current = panel.querySelector('[aria-current="true"]').getBoundingClientRect();
				if (getComputedStyle(panel).visibility !== 'visible' || current.top < list.top || current.bottom > list.bottom) {
					return 'FAIL: opening did not reveal the current row below the visible rows';
				}
				return 'PASS';
			})()`)
		})
		t.Run("closed markers scroll to the current marker", func(t *testing.T) {
			check(t, `(() => {
				const trigger = document.querySelector('nav[aria-label="Commit navigation"] button[aria-controls]');
				const panel = document.getElementById(trigger.getAttribute('aria-controls'));
				panel.querySelector('button[aria-label="Add parser fixture 44 (0000002c)"]').click();
				document.querySelector('[data-set-mode="split"]').focus();
				if (trigger.scrollHeight <= trigger.clientHeight) return 'FAIL: the markers do not overflow';
				const markers = trigger.getBoundingClientRect();
				const current = trigger.querySelector('[data-current]')?.getBoundingClientRect();
				if (!current || current.top < markers.top || current.bottom > markers.bottom) {
					return 'FAIL: the closed markers do not show the current marker';
				}
				return 'PASS';
			})()`)
		})
		t.Run("keyboard skips the rows, moves with arrows, and closes with Escape", func(t *testing.T) {
			state := func(t *testing.T, want string) {
				t.Helper()
				check(t, fmt.Sprintf(`(() => {
					const trigger = document.querySelector('nav[aria-label="Commit navigation"] button[aria-controls]');
					const panel = document.getElementById(trigger.getAttribute('aria-controls'));
					const focused = document.activeElement;
					const name = focused === trigger ? 'trigger' : focused.matches('.commit-detail:not([hidden]) [data-back-commits]') ? 'back' :
						panel.contains(focused) ? focused.querySelector('span').textContent : focused.outerHTML.slice(0, 60);
					const actual = [getComputedStyle(panel).visibility === 'visible' ? 'open' : 'closed', name,
						document.querySelector('.commit-detail:not([hidden]) h2')?.textContent].join(' / ');
					return actual === %q ? 'PASS' : 'FAIL: ' + actual;
				})()`, want))
			}
			runBrowser(t, "keys", "Tab")
			state(t, "open / trigger / Add parser fixture 44")
			runBrowser(t, "keys", "Tab")
			state(t, "closed / back / Add parser fixture 44")
			runBrowser(t, "keys", "Shift+Tab")
			runBrowser(t, "keys", "ArrowDown")
			state(t, "open / Add parser fixture 44 / Add parser fixture 44")
			runBrowser(t, "keys", "ArrowUp")
			state(t, "open / Add parser fixture 43 / Add parser fixture 44")
			runBrowser(t, "keys", "Escape")
			state(t, "closed / trigger / Add parser fixture 44")
			runBrowser(t, "keys", "ArrowDown")
			runBrowser(t, "keys", "ArrowUp")
			runBrowser(t, "keys", "Enter")
			state(t, "closed / trigger / Add parser fixture 43")
		})
		t.Run("clicking the markers toggles the card on desktop", func(t *testing.T) {
			check(t, `(() => {
				const trigger = document.querySelector('nav[aria-label="Commit navigation"] button[aria-controls]');
				const panel = document.getElementById(trigger.getAttribute('aria-controls'));
				const open = () => getComputedStyle(panel).visibility === 'visible';
				trigger.click();
				if (!open()) return 'FAIL: clicking the closed markers did not open the card';
				trigger.click();
				if (open()) return 'FAIL: clicking the open markers did not close the card';
				return 'PASS';
			})()`)
		})
	})
}

func TestInlineChangesRemainVisibleWithSourceHighlighting(t *testing.T) {
	if os.Getenv("ACT_AS_PR_BROWSER_TEST") != "1" {
		t.Skip("browser test is opt in")
	}
	if _, err := exec.LookPath("browser-use"); err != nil {
		t.Skip("browser-use is unavailable")
	}
	file := File{Path: "sample.go", Status: "modified"}
	parsePatch(&file, "@@ -1,2 +1,2 @@\n-const message = \"old\"\n-abcde\n+const message = \"new\"\n+abccd\n")
	file.Split = splitRows(file.Hunks)
	view := View{Repository: "example", Files: []File{file}}
	page, err := render(view)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "preview.html")
	if err := os.WriteFile(path, page, 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"--session", "act-as-pr-inline-test"}
	runBrowser := func(command, value string) string {
		t.Helper()
		output, err := exec.Command("browser-use", append(args, command, value)...).CombinedOutput()
		if err != nil {
			t.Fatalf("browser-use %s: %v: %s", command, err, output)
		}
		return strings.TrimSpace(string(output))
	}
	defer exec.Command("browser-use", append(args, "close")...).Run()
	runBrowser("open", (&url.URL{Scheme: "file", Path: path}).String())
	for _, mode := range []string{"unified", "split"} {
		if mode == "split" {
			runBrowser("eval", `document.querySelector('[data-set-mode="split"]').click()`)
		}
		result := runBrowser("eval", fmt.Sprintf(`(() => {
			const view = document.querySelector('[data-view="files"] .%s-view');
			const changed = [...view.querySelectorAll('.inline-change')].map(el => el.textContent);
			const syntax = view.querySelector('.token-keyword');
			const strings = [...view.querySelectorAll('.token-string')].map(el => el.textContent);
			return JSON.stringify({changed, syntax: syntax && syntax.textContent, stringColors: strings.includes('old') && strings.includes('new')});
		})()`, mode))
		if !strings.Contains(result, `old`) || !strings.Contains(result, `new`) || !strings.Contains(result, `e`) || !strings.Contains(result, `c`) || !strings.Contains(result, `const`) || !strings.Contains(result, `"stringColors":true`) {
			t.Errorf("%s should keep character and source highlighting: %s", mode, result)
		}
	}
	if dir := os.Getenv("ACT_AS_PR_SCREENSHOT_DIR"); dir != "" {
		runBrowser("eval", `document.body.style.zoom = '2.25'`)
		path := filepath.Join(dir, "inline-diff-split.png")
		if output, err := exec.Command("browser-use", append(args, "screenshot", path)...).CombinedOutput(); err != nil {
			t.Errorf("save inline diff screenshot: %v: %s", err, output)
		}
	}
}

// Run with ACT_AS_PR_BROWSER_TEST=1 go test -run TestFileHeadingFollowsVisibleDiff.
func TestFileHeadingFollowsVisibleDiff(t *testing.T) {
	if os.Getenv("ACT_AS_PR_BROWSER_TEST") != "1" {
		t.Skip("browser test is opt in")
	}
	if _, err := exec.LookPath("browser-use"); err != nil {
		t.Skip("browser-use is unavailable")
	}
	lines := make([]Line, 100)
	for i := range lines {
		lines[i] = Line{Kind: "add", Text: fmt.Sprintf("line %d", i+1), New: i + 1}
	}
	view := View{Repository: "example", Files: []File{
		{Path: "src/first.go", Status: "modified", Hunks: []Hunk{{Header: "@@ -0,0 +1,100 @@", Lines: lines}}},
		{Path: "src/second.go", Status: "modified", Hunks: []Hunk{{Header: "@@ -0,0 +1,100 @@", Lines: lines}}},
	}}
	files := view
	files.Files = append([]File(nil), view.Files...)
	finishView(&files, "files")
	all := view
	all.Files = append([]File(nil), view.Files...)
	finishView(&all, "all")
	commit := view
	commit.Files = append([]File(nil), view.Files...)
	finishView(&commit, "commit-1")
	page, err := renderApp(App{Repository: "example", FilesChanged: files, AllChanges: all, Commits: []Commit{{SHA: "abc123", Subject: "change files", Diff: commit}}})
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "preview.html")
	if err := os.WriteFile(file, page, 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"--session", "act-as-pr-sticky-test"}
	runBrowser := func(command, value string) string {
		t.Helper()
		cmd := exec.Command("browser-use", append(args, command, value)...)
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("browser-use %s: %v: %s", command, err, output)
		}
		return strings.TrimSpace(string(output))
	}
	defer exec.Command("browser-use", append(args, "close")...).Run()
	runBrowser("open", (&url.URL{Scheme: "file", Path: file}).String())
	for _, pane := range []string{"files", "all", "commits"} {
		js := fmt.Sprintf(`(() => {
			document.querySelector('[data-tab="%s"]').click();
			if ('%s' === 'commits') document.querySelector('[data-commit-target="abc123"]').click();
			const scope = '%s' === 'commits' ? document.querySelector('[data-commit-detail="abc123"]') : document.querySelector('[data-view="%s"]');
			const cards = [...scope.querySelectorAll('.file-card')];
			const y = el => el.getBoundingClientRect().top + scrollY;
			const first = cards[0].querySelector('.file-header');
			const second = cards[1].querySelector('.file-header');
			window.scrollTo({top:y(cards[0]) + 150, behavior:'instant'});
			if (Math.abs(first.getBoundingClientRect().top) > 2) return 'FAIL: first path did not stay at top ' + JSON.stringify({top:first.getBoundingClientRect().top, scrollY, card:y(cards[0]), height:innerHeight, scrollHeight:document.documentElement.scrollHeight, position:getComputedStyle(first).position, overflow:getComputedStyle(cards[0]).overflow});
			if (first.querySelector('.file-path').textContent !== 'src/first.go' || !first.querySelector('.copy-path')) return 'FAIL: first path or copy control is missing';
			first.querySelector('.copy-path').click();
			if (!cards[0].open) return 'FAIL: copying collapsed the file';
			first.querySelector('.viewed-toggle').click();
			if (cards[0].open) return 'FAIL: Viewed did not collapse the file';
			first.querySelector('.viewed-toggle').click();
			if (!cards[0].open) return 'FAIL: unmarking Viewed did not reopen the file';
			window.scrollTo({top:y(cards[0]) + 150, behavior:'instant'});
			window.scrollTo({top:y(cards[1]) + 150, behavior:'instant'});
			if (Math.abs(second.getBoundingClientRect().top) > 2) return 'FAIL: second path did not replace first';
			if (first.getBoundingClientRect().bottom > 2) return 'FAIL: previous path remains visible';
			return 'PASS';
		})()`, pane, pane, pane, pane)
		if output := runBrowser("eval", js); !strings.Contains(output, "PASS") || strings.Contains(output, "FAIL:") {
			t.Errorf("%s heading behavior: %s", pane, output)
		}
		if dir := os.Getenv("ACT_AS_PR_SCREENSHOT_DIR"); dir != "" {
			time.Sleep(2100 * time.Millisecond)
			path := filepath.Join(dir, pane+"-sticky-header.png")
			cmd := exec.Command("browser-use", append(args, "screenshot", path)...)
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("save %s screenshot: %v: %s", pane, err, output)
			}
		}
	}
	runBrowser("python", "browser._run(browser._session._cdp_set_viewport(390, 844))")
	if output := runBrowser("eval", `(() => {
		const card = document.querySelector('[data-commit-detail="abc123"] .file-card');
		const header = card.querySelector('.file-header');
		window.scrollTo({top:card.getBoundingClientRect().top + scrollY + 150, behavior:'instant'});
		if (Math.abs(header.getBoundingClientRect().top) > 2) return 'FAIL: narrow viewport heading did not stay at top';
		if (document.documentElement.scrollWidth > document.documentElement.clientWidth + 1) return 'FAIL: narrow viewport page overflows horizontally';
		if (header.querySelector('.copy-path').getBoundingClientRect().right > innerWidth) return 'FAIL: copy button is outside the viewport';
		return 'PASS';
	})()`); !strings.Contains(output, "PASS") || strings.Contains(output, "FAIL:") {
		t.Errorf("narrow viewport heading behavior: %s", output)
	}
	if dir := os.Getenv("ACT_AS_PR_SCREENSHOT_DIR"); dir != "" {
		path := filepath.Join(dir, "narrow-sticky-header.png")
		cmd := exec.Command("browser-use", append(args, "screenshot", path)...)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("save narrow screenshot: %v: %s", err, output)
		}
	}
}
