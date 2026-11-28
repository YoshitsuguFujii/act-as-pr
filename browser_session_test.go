package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// browserOptions は、ページを開くブラウザのコンテキストを決める。
// コンテキストのオプションは開いた後で変えられないので、変えたいときは開き直す。
type browserOptions struct {
	Width, Height int
	Touch, Mobile bool
	ReducedMotion bool
}

// browserSession は playwright-cli のセッション 1 つと、ページを配信する HTTP サーバー。
// playwright-cli は file: のページを開けないので、ローカルの HTTP で配信する。
type browserSession struct {
	name   string
	dir    string
	server *httptest.Server
	mu     sync.Mutex
	page   []byte
	opened bool
}

func newBrowserSession(t *testing.T, name string) *browserSession {
	t.Helper()
	if os.Getenv("ACT_AS_PR_BROWSER_TEST") != "1" {
		t.Skip("browser test is opt in")
	}
	if _, err := exec.LookPath("playwright-cli"); err != nil {
		t.Skip("playwright-cli is unavailable")
	}
	s := &browserSession{name: fmt.Sprintf("act-as-pr-%s-%d", name, os.Getpid()), dir: t.TempDir()}
	s.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(s.page)
	}))
	t.Cleanup(func() {
		s.close()
		s.server.Close()
	})
	return s
}

// open は page を新しいコンテキストで開く。開いていたら閉じてから開き直す。
func (s *browserSession) open(t *testing.T, page []byte, options browserOptions) {
	t.Helper()
	s.close()
	s.mu.Lock()
	s.page = page
	s.mu.Unlock()
	if options.Width == 0 {
		options.Width, options.Height = 1280, 720
	}
	context := map[string]any{"viewport": map[string]int{"width": options.Width, "height": options.Height}}
	if options.Touch {
		context["hasTouch"] = true
	}
	if options.Mobile {
		context["isMobile"] = true
	}
	if options.ReducedMotion {
		context["reducedMotion"] = "reduce"
	}
	config, err := json.Marshal(map[string]any{
		"browser": map[string]any{
			"browserName":    "chromium",
			"isolated":       true,
			"launchOptions":  map[string]any{"headless": true},
			"contextOptions": context,
		},
		"outputDir":  s.dir,
		"outputMode": "file",
	})
	if err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(s.dir, "playwright-cli.json")
	if err := os.WriteFile(configPath, config, 0600); err != nil {
		t.Fatal(err)
	}
	s.opened = true
	s.command(t, "open", "--config="+configPath, s.server.URL+"/")
}

func (s *browserSession) close() {
	if s.opened {
		exec.Command("playwright-cli", "-s="+s.name, "close").Run()
		s.opened = false
	}
}

// command は playwright-cli を実行する。失敗したときはテストを止める。
func (s *browserSession) command(t *testing.T, args ...string) string {
	t.Helper()
	output, err := exec.Command("playwright-cli", append([]string{"-s=" + s.name, "--raw"}, args...)...).CombinedOutput()
	if err != nil || strings.Contains(string(output), "### Error") {
		t.Fatalf("playwright-cli %s: %v: %s", strings.Join(args, " "), err, output)
	}
	return strings.TrimSpace(string(output))
}

// eval は式を評価し、結果が文字列ならその文字列を返す。
func (s *browserSession) eval(t *testing.T, expression string) string {
	t.Helper()
	output := s.command(t, "eval", expression)
	var text string
	if json.Unmarshal([]byte(output), &text) == nil {
		return text
	}
	return output
}

func (s *browserSession) press(t *testing.T, key string) {
	t.Helper()
	s.command(t, "press", key)
}

func (s *browserSession) resize(t *testing.T, width, height int) {
	t.Helper()
	s.command(t, "resize", strconv.Itoa(width), strconv.Itoa(height))
}

func (s *browserSession) setReducedMotion(t *testing.T, reduce bool) {
	t.Helper()
	value := "no-preference"
	if reduce {
		value = "reduce"
	}
	s.command(t, "set-reduced-motion", value)
}

func (s *browserSession) screenshot(t *testing.T, path string) {
	t.Helper()
	absolute, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	s.command(t, "screenshot", "--filename="+absolute)
}

// waitFor は、predicate（引数 1 つを受ける JS の関数）が真を返すまで待つ。
// 文字列の式で待つと、ページの CSP が再評価を禁じるので、関数で渡す。
// 5 秒で満たされなければ、待っていた条件を示して失敗する。
func (s *browserSession) waitFor(t *testing.T, description, predicate string, arg any) {
	t.Helper()
	encoded, err := json.Marshal(arg)
	if err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command("playwright-cli", "-s="+s.name, "--raw", "run-code", fmt.Sprintf(
		"async page => { await page.waitForFunction(%s, %s, {timeout: 5000}); }", predicate, encoded)).CombinedOutput()
	if err != nil || strings.Contains(string(output), "### Error") {
		t.Fatalf("timed out waiting until %s: %v: %s", description, err, output)
	}
}

// pointer は、実際のマウスとタッチの入力をブラウザに送る。DOM の click() ではホバーもフォーカスも動かないため。
// 手順は "move|click|tap <selector>" / "leave"。
//   - 全手順を 1 回の呼び出しで実行する。コマンドを 1 つずつ起動すると、閉じる猶予より長い間が空く
//   - タッチは CDP で送る。hasTouch のコンテキストでは (hover: hover) が偽になり、ホバーできる端末のタップを再現できない
func (s *browserSession) pointer(t *testing.T, steps ...string) {
	t.Helper()
	encoded, err := json.Marshal(steps)
	if err != nil {
		t.Fatal(err)
	}
	s.command(t, "run-code", fmt.Sprintf(`async page => {
		const center = selector => page.evaluate(selector => {
			const element = document.querySelector(selector);
			if (!element) throw new Error('no element for ' + selector);
			const b = element.getBoundingClientRect();
			return [b.x + b.width / 2, b.y + b.height / 2];
		}, selector);
		const session = await page.context().newCDPSession(page);
		for (const step of %s) {
			const [action, ...rest] = step.split(' ');
			const target = rest.join(' ');
			if (action === 'leave') {
				await page.mouse.move(8, 8);
			} else if (action === 'tap') {
				const [x, y] = await center(target);
				await session.send('Input.dispatchTouchEvent', {type: 'touchStart', touchPoints: [{x, y}]});
				await session.send('Input.dispatchTouchEvent', {type: 'touchEnd', touchPoints: []});
			} else if (action === 'move' || action === 'click') {
				const [x, y] = await center(target);
				await page.mouse.move(x, y);
				if (action === 'click') {
					await page.mouse.down();
					await page.mouse.up();
				}
			} else {
				throw new Error('unknown pointer step ' + step);
			}
		}
		await session.detach();
	}`, encoded))
}
