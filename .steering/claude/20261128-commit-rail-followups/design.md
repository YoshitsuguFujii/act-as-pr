# 設計

## Plan昇格情報

新規作成（Planなし）

## 既存実装の調査

- `viewer.js`（360 行）のレール関連
  - 状態: `pointerInRail`（マウスのポインターがレール内か）、`keyboardInRail`（レール内のフォーカスがキーボード由来か）
  - 入力の種類の判定が 2 系統ある
    - クリック: 行ボタンの click で `event.detail === 0` ならキーボード操作とみなし、`railTrigger.focus()` でフォーカスをマーカー列へ戻す
    - ポインター: `pointerenter` / `pointerleave` で `event.pointerType !== 'mouse'` なら無視する
    - フォーカス由来は `:focus-visible`（`railTrigger` の focus と `focusin`）。focus のイベントは入力の情報を持たないので、ブラウザの判定に任せる
  - 閉じ方が 2 経路ある。Escape（`document` の keydown）と行の選択（click）。どちらも「フォーカスを `railTrigger` へ戻す → `setRailOpen(false)`」の順に呼ぶ。`railTrigger` の focus ハンドラは `:focus-visible` なら `setRailOpen(true)` を呼ぶので、順番を逆にするとフォーカスを戻した時点でカードが開き直る
  - レールを隠す経路は `showCommit(id)` の 1 つだけ（`commitRail.hidden = !target`）。コミット一覧・他タブ・空の履歴・戻る進むはすべて `navigateTo` → `showCommit` を通る。ここで `pointerInRail` / `keyboardInRail` を戻していない
  - レールは `position: fixed`（`viewer.css`）。フォーカスの移動でページはスクロールしないので、Escape の `focus()` と行の選択の `focus({ preventScroll: true })` に差はない
- `viewer_browser_test.go`（764 行）
  - 4 つのテスト関数が、それぞれ browser-use の CLI を `exec` で呼ぶ。`--session` でセッションを分け、`open` / `eval` / `keys` / `python` / `screenshot` / `close` を使う
  - タッチ・マウスの入力と、タッチ・動きの減らし方・画面幅の切り替えは、`python` サブコマンドで browser-use 内部の CDP セッションを直接叩いている（`Input.dispatchMouseEvent` / `dispatchTouchEvent`、`Emulation.setTouchEmulationEnabled` / `setEmulatedMedia`、`_cdp_set_viewport`）
  - `file:` の URL で開く（`TempDir` に書いたプレビュー HTML）
  - 0.5 秒の固定待機は 3 か所。いずれも `pointer` ヘルパーの `wait 0.5`: 閉じる猶予の後に開き直す（`returning during the close delay`）、猶予が過ぎたことの確認（`closesAfter`）、`startOutsideRail` 前の離脱
  - 検査は `eval` で IIFE を実行し、文字列に `PASS` が含まれ `FAIL:` が含まれないことで判定する
- `playwright-cli` 0.1.22（スクラッチで確認した事実）
  - `file:` を拒否する。`http://127.0.0.1:<port>/` なら開ける
  - `-s=<name> open --config=<json> <url>`。設定の `browser.contextOptions` に Playwright のコンテキストオプション（`viewport`、`hasTouch`、`isMobile`、`reducedMotion` など）を書ける
  - `--raw eval '<式>'` で式の結果を JSON 文字列で得る。`mousemove x y` / `mousedown` / `mouseup`、`press <key>`、`resize w h`、`set-reduced-motion <値>`、`run-code '<async page => {...}>'` がある
  - `hasTouch: true` かつ `isMobile: true` のコンテキストでは `(hover: none)` が真。タップは `run-code` で `page.touchscreen.tap(x, y)`（`hasTouch` が要る）。タップでは `pointerType: touch` の `pointerenter` / `pointerdown` と、`detail: 1` の click が届く
  - 設定しないデスクトップでは `(hover: hover)` が真。マウスの移動・押下は `pointerType: mouse`
- 既存の steering `.steering/codex/20261128-commit-detail-rail/`（参照のみ）。開閉の分岐 11 個を守るテストの考え方（キーボードのフォーカスとクリックのフォーカスを区別する）を引き継ぐ
- ADR / RFC・README・docs に browser-use の記述は無い（`grep` で `viewer_browser_test.go` 以外に無いことを確認）

## 実装アプローチ

作業は 4 つの Phase に分け、1 本のブランチで順にコミットする。Phase ごとに、構造だけの変更と振る舞いの変更を別のコミットにする。

### Phase 1: ブラウザテストを Playwright CLI へ移す（AC-1）

テスト用の補助コードを新しい `browser_session_test.go` に置く（テストの本体は `viewer_browser_test.go` のまま）。

- セッションの開始
  - `ACT_AS_PR_BROWSER_TEST` が `1` でなければ skip。`playwright-cli` が `PATH` に無ければ skip
  - ページの HTML を `httptest.NewServer` で配信する（`/` が HTML）。URL は `http://127.0.0.1:<port>/`
  - セッション名は一意にする（テスト名とプロセスごとの値）。設定ファイルは `t.TempDir()` に書く。内容は `browser.browserName: chromium`、`isolated: true`、`launchOptions.headless: true`、`contextOptions`（呼び出し側が渡す）、`outputDir: <TempDir>`、`outputMode: file`
  - `t.Cleanup` で `close` を呼ぶ。セッション名にプロセスごとの値を含めて一意にするので、開く前に同名のセッションを閉じる処理は持たない
- コマンドの呼び出し: `playwright-cli -s=<name> --raw <command> <args>` を実行し、非 0 または出力に `### Error` を含むときは `t.Fatalf`。`eval` の結果は従来どおり `PASS` / `FAIL:` で判定する
- 入力の置き換え
  - キー: `keys "Tab"` → `press Tab`（キー名は Playwright 形式。`Shift+Tab`、`ArrowDown`、`Escape`、`Enter`）
  - マウス・タッチの `pointer` ヘルパー: 要素の中心を `eval` で求め、`mousemove` / `mousedown` / `mouseup`（クリック）、`run-code` の CDP `Input.dispatchTouchEvent`（タップ）で送る。`leave` は `mousemove 8 8`。複数のステップは 1 回の `run-code` にまとめる（下の理由を参照）
  - 画面幅: `resize <w> <h>`。タッチの有無・モバイル表示: 新しいセッションを開き直す（コンテキストのオプションは開いた後で変えられないため）。動きの減らし方: `set-reduced-motion reduce` / `no-preference`、または開き直すときの `contextOptions.reducedMotion`
  - スクリーンショット: `screenshot --filename=<絶対パス>`
- `TestCommitDetailRailNavigatesAndFollowsHistory` の中でタッチの有無が切り替わる箇所（デスクトップ → タッチ → 背の高いデスクトップ）は、各所で `openPreview` が新しいコンテキストのセッションを開き直す形にする。関数の分割はしない（スコープ外）。`openPreview` は、コンテキストのオプションを受け取って開き直す
- 「タッチ兼用端末でタップする」テスト: `hasTouch: true` のデスクトップは `(hover: none)` になる（実測）ので使わない。タッチなしのコンテキストのまま、`run-code` で CDP の `Input.dispatchTouchEvent`（touchStart / touchEnd）を送る。`pointerType: touch` が届き、`(hover: hover)` は真のまま。入力は実際のブラウザ入力なので検査は弱まらない
- `pointer` の手順は 1 回の `run-code` にまとめて実行する。1 ステップずつ CLI を起動すると、1 コマンドごとの遅れが閉じる猶予（160ms + 150ms）を超え、猶予の間に戻るテストが成立しない（実測で失敗した）

移行前の browser-use 版は `file:` を開けず 4 本とも落ちたので、基準にならなかった。検査の中身を弱めていないことは、移行前後の assert の一覧の突き合わせで確かめた（tasklist の Phase 1）。

### Phase 2: 固定待機を条件待ちに置き換える（AC-4）

`pointer` ヘルパーの `wait <秒>` ステップをやめ、`waitForCard <open|closed>` に相当する補助を足す。

- 実装は `eval` ではなく `run-code` の `page.waitForFunction`（時間切れ付き）。条件は、`getComputedStyle(panel).visibility` が期待の値になること
- 3 か所の置き換え
  - 猶予の後に開き直す: `leave` のあと、カードが `hidden` になるのを待ってから `move`
  - `closesAfter`: 「閉じ始めた」ことの検査のあと、カードが `hidden` になるのを待ち、`expectCard(closed)` で確かめる
  - `startOutsideRail` の前の `leave, wait 0.5`: カードが `hidden` になるのを待つ
- 待つ条件が満たされなければ、時間切れ（数秒）で失敗する。失敗メッセージに待っていた条件を含める

### Phase 3: 入力の種類の判定を 1 か所にし、閉じ方を順番に頼らない形にする（AC-2）

- 入力の種類を表す関数を `viewer.js` に 1 つ置く: `inputKind(event)` が `'keyboard'` / `'mouse'` / `'other'` を返す。クリックのイベントで `detail === 0` なら `'keyboard'`。ポインターのイベントで `pointerType === 'mouse'` なら `'mouse'`。それ以外は `'other'`（タッチ・ペン・種類が分からないもの）
  - 行の click: `inputKind(event) === 'keyboard'` のときだけフォーカスを戻す
  - `pointerenter` / `pointerleave`: `inputKind(event) !== 'mouse'` なら無視
  - `:focus-visible`（focus のイベント）は入力の情報を持たないので、この関数には入れない。ブラウザの判定をそのまま使う
- 閉じる処理を 1 つにまとめる: `closeRail({ restoreFocus })`
  - `restoreFocus` のときは、`railTrigger` へフォーカスを戻す間だけ、focus ハンドラが開き直さないようにする（呼び出しの間だけ立てる `restoringFocus` フラグ）。そのあとカードを閉じる
  - Escape は、フォーカスがレール内にあるときだけ `restoreFocus` を付ける。行の選択は、`inputKind(event) === 'keyboard'` のときだけ付ける
  - 呼び出し側は「フォーカス → 閉じる」の順番を意識しない。閉じる処理の中で順番が決まる
- 構造だけの変更（判定の一元化）と、閉じる処理の統合を、別のコミットにする。どちらも既存のテストが通ることで挙動が変わらないことを確かめる（特に開閉の分岐 11 個とキーボードのテスト）

### Phase 4: レールを隠すときに状態を戻す（AC-3）

- 失敗するブラウザテストを先に足す。シナリオ: コミット詳細を開く → マウスをレールへ移す（`pointerInRail` が真になる）→ 一覧へ戻って（`[data-back-commits]` の `click()`）レールを隠す → マウスを画面の端へ移す（レールは隠れているので離脱は届かない）→ 同じコミットをもう一度開く → キーボード（Tab）でマーカー列にフォーカスしてカードを開く → もう一度 Tab で外へ出る → カードが閉じていることを確かめる。今の実装では `pointerInRail` が真のままなので開いたままになり、失敗する
- 失敗を確かめてから、`showCommit` でレールを隠すとき（`!target`）に `pointerInRail = false` と `keyboardInRail = false` にする
- 上のシナリオは、ブラウザがレールが隠れたときに離脱のイベントを送るかどうかに依存する。送られて `pointerInRail` が自然に戻る場合は、失敗しない。その場合は、イベントが届かない状態を `eval` で作る（`commitRail.hidden = true` のあと状態を確かめる）などでテストを組み直す。テストが落ちることを必ず確かめてから直す

## 採用理由

- HTTP 配信: `playwright-cli` が `file:` を拒否するので、これが shim なしで開く唯一の方法。標準ライブラリだけで済み、依存が増えない
- 設定ファイルでコンテキストを決める: タッチ・画面幅・動きの減らし方は、開いた後のコマンドで足りるものと、開き直しが要るものがある。開き直しは Playwright の標準の使い方で、CDP の内部 API に依存しない
- `closeRail` のフラグ方式: `focus()` が focus イベントを同期で発火するので、呼び出しの間だけ立てるフラグで確実に抑えられる。`setRailOpen` の中に条件を足すと、開く側の経路（Tab での開き）にも影響する

## 代替案と不採用理由

- file: を許可する起動オプションで開く: `playwright-cli` に該当のオプションが無く、セキュリティ上も勧められない。不採用
- shim（CDP の `Page.navigate` で開き直す）: 今回なくしたいもの。不採用
- `inputKind` を使わず `pointerType` のみで統一: クリックのイベントは `pointerType` が空になるブラウザがあり、キーボード由来を見分けられない。不採用
- focus ハンドラ側で「プログラムによるフォーカス」を見分ける（`:focus-visible` を使わない）: Tab のフォーカスもプログラムのフォーカスも `:focus-visible` で見分けているので、開く条件が変わってしまう。不採用

## 変更コンポーネント

- `viewer_browser_test.go`: 4 つのテストを Playwright 用の補助に差し替える。待機を条件待ちにする。AC-3 のテストを足す
- `browser_session_test.go`（新規）: セッションの開始・コマンド呼び出し・入力の補助（テスト専用）
- `viewer.js`: `inputKind` / `closeRail` の追加、`showCommit` での状態の復帰

## 恒久か一回きりか

- `browser_session_test.go`: 恒久（ブラウザテストの共通の補助）。名前・コメントは今回の用途に限らない言葉で書く
- `inputKind` / `closeRail`: 恒久
- 一回きりのものは無い（データの移行・リリース後の手順は無し）

## データ構造

- `inputKind(event)` の戻り値: `'keyboard'`（`detail === 0` のクリック）/ `'mouse'`（`pointerType === 'mouse'`）/ `'other'`
- `closeRail(options)`: `options.restoreFocus`（真偽。省略時は偽）。マウスの離脱で閉じるときに猶予を付ける `afterPointerLeft` は、既存の `setRailOpen(open, afterPointerLeft)` の引数のまま。`closeRail` は猶予を付けない閉じ方（Escape・行の選択・フォーカスの離脱）を担当し、猶予を付ける離脱だけは `setRailOpen(false, true)` を直接呼ぶ
- ブラウザテストの補助が受け取るコンテキストのオプション: `viewport`（幅・高さ）、`hasTouch`、`isMobile`、`reducedMotion`

## 外部連携

- `playwright-cli`（外部コマンド）。呼び出しの失敗は `t.Fatalf` で報告する

## 状態遷移

- `pointerInRail`: マウスの `pointerenter` で真、`pointerleave` で偽、レールを隠すとき偽（AC-3）
- `keyboardInRail`: レール内の `focusin` で `:focus-visible` の結果、レール内の `pointerdown` と、レール外へのフォーカスの離脱で偽、レールを隠すとき偽（AC-3）
- `restoringFocus`: `closeRail` の `focus()` の呼び出しの間だけ真

## エラー処理

- `playwright-cli` の失敗（終了コード非 0、出力に `### Error`）: `t.Fatalf` でコマンドと出力を報告する
- 条件待ちの時間切れ: 待っていた条件を含めて失敗にする
- HTTP サーバーの起動は `t.Cleanup` で必ず止める

## 安全性

- 配信は `127.0.0.1` のみ。テストごとに別のポート。HTML は `renderApp` が生成したもの
- 設定ファイル・スクリーンショット以外のファイルを作業ディレクトリに作らない（`outputDir` は `TempDir`）
- ブラウザは `isolated: true`（プロファイルをメモリに置く）。利用者の Chrome にもログイン状態にも触れない

## 移行・互換性

- ブラウザテストの実行条件は変わらない（`ACT_AS_PR_BROWSER_TEST=1`）。必要な外部コマンドが browser-use から `playwright-cli` へ変わる
- `viewer.js` の公開の振る舞いは、AC-3 の修正（隠すときの状態の復帰）以外は変わらない

## テスト戦略

- Phase 1: 4 本のブラウザテストを Playwright で通す。基準は移行前の browser-use 版が通ること。検査の中身を弱めていないことを、assert の一覧の突き合わせで確かめる
- Phase 2: 3 か所の待機を置き換えたあと、同じテストが通る。条件が満たされないときに時間切れで失敗することを、待つ条件をわざと外して 1 回確かめる
- Phase 3: 構造だけの変更なので、既存のテストが全部通ることが検査になる。分岐を壊す確認（`inputKind` を常に `'other'` にする、`closeRail` のフォーカスの抑制を外す）で、既存のテストが落ちることを確かめる（落ちなければテストを足す）
- Phase 4: 失敗するテストを先に足し、失敗を確かめてから直す
- すべての Phase の終わりに `gofmt` / `go vet` / `go test ./...`（ブラウザテストを除く）と、`ACT_AS_PR_BROWSER_TEST=1 go test` を通す
- 画面の動作は、Playwright で実際に操作して確かめる（`~/.claude/rules/frontend-change.md` の確認 ①〜③）

## クラッシュリカバリ

- 作業は小さなコミットで進める。途中で止まったら `tasklist.md` の未完了の Phase から再開する
- 残ったブラウザセッションは `playwright-cli list` で自分のセッション（名前に `act-as-pr` を含む）だけを `close` する。`close-all` / `kill-all` は使わない

## 影響範囲

- 変更するファイル: `viewer_browser_test.go`、`browser_session_test.go`（新規）、`viewer.js`
- 変更しないファイル: `viewer.css`、`viewer.html`、描画のコード、既存の steering
- 確認の対象: コミット詳細のレールの開閉（キーボード・マウス・タッチ・タッチ兼用端末）、一覧のスクロール位置

## 自己完結性チェック

- [x] requirements.md / design.md / tasklist.mdだけで実装を再開できる
- [x] 元Planを読まなくても詳細が分かる（元Planの退役状態に関わらず）
- [x] 元Planの内部構造への参照（旧セクション番号・見出し・章の相互参照）が3文書に残っていない
- [x] 抽象語だけで具体条件が省略されていない
- [x] 重要な設計判断が未決のまま残っていない
- [x] エラー時の挙動が定義されている
- [x] 管理対象と管理対象外の境界が定義されている
- [x] 全Phaseに具体的なテスト項目がある
- [x] 完了条件を客観的に判定できる

## Plan移行監査

該当なし（新規作成）

## トレーサビリティ監査

| AC | design節 | task | test |
|---|---|---|---|
| AC-1 | 実装アプローチ Phase 1 / 採用理由 / 外部連携 | Phase 1 | 4 本のブラウザテスト（Playwright）。skip の確認 |
| AC-2 | 実装アプローチ Phase 3 / データ構造 / 状態遷移 | Phase 3 | 既存の開閉テスト一式。分岐を壊す確認 |
| AC-3 | 実装アプローチ Phase 4 / 状態遷移 | Phase 4 | 失敗を先に確かめたブラウザテスト |
| AC-4 | 実装アプローチ Phase 2 | Phase 2 | 置き換え後のブラウザテスト。条件を外した時間切れの確認 |
| AC-5 | テスト戦略 | 各 Phase の確認 | Playwright での操作とスクリーンショット |

- [x] 全ACに1つ以上の実装タスクがある
- [x] 全ACに1つ以上のテスト/検証方法がある
- [x] requirements と design に矛盾がない
- [x] design と tasklist に矛盾がない
- [x] 決定済み事項が requirements の未確定に残っていない
- [x] requirements の横断制約（i18n・ハードコード禁止 等）が design/tasklist に一貫反映されている（該当する横断制約なし）
- [x] design 本文で言及した具体項目（フィールド一覧・契約・引数）が、具体仕様にも省略なく列挙されている
- [x] 各Phaseの前提成果物が同Phase以前で作られている（後続Phaseの成果物に依存するPhaseがない）

## 実装着手可否

- [x] requirements.md / design.md / tasklist.mdが存在する
- [x] 正本の役割が一致している
- [x] Plan移行監査が完了している、または新規作成のため該当しない
- [x] トレーサビリティ監査が完了している
- [x] 自己完結性チェックが完了している（元Planの内部構造参照が3文書に残っていない）
- [x] 横断制約（i18n・ハードコード禁止 等）が design/tasklist に一貫反映されている
- [x] 各Phaseが後続Phaseの成果物に依存していない（依存順序が正しい）
- [x] スコープ外・停止条件・安全不変条件が明記されている
- [x] 全Phaseにテストタスクがある
- [x] 完了条件が客観的に判定可能である

実装着手可否: 着手可
