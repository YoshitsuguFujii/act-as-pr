# タスクリスト

## Phase一覧

PR の境界: 1 本のブランチ `commit-rail-followups`（base は main）。PR 1 本。Phase は同じ PR の中の順番で、前の Phase のコミットの上に積む。

- Phase 1: ブラウザテストを browser-use から Playwright CLI へ移す（shim なし）
- Phase 2: 0.5 秒の固定待機を条件待ちに置き換える
- Phase 3: 入力の種類の判定を 1 か所にし、閉じ方を呼ぶ順番に頼らない形にする
- Phase 4: レールを隠すときにマウスとキーボードの状態の変数を戻す

## Phaseごとの実装タスク

### Phase 1

- [x] steering（requirements / design / tasklist）を作る
- [x] 作業ブランチ `commit-rail-followups` を main から切る
- [x] 移行前に、browser-use 版の 4 本を 1 回実行した。`file:` を開けず 4 本とも `result: None` で落ち、基準にならなかった（shim が要る状態そのまま）。基準の代わりに assert の突き合わせで確かめる (AC-1)
- [x] `browser_session_test.go` に、skip 条件・HTTP 配信・設定ファイル・コマンド呼び出し・クリーンアップの補助を足す (AC-1)
- [x] `browser_session_test.go` に、キー（`press`）・マウス・タップ・画面幅・動きの減らし方・スクリーンショットの補助を足す (AC-1)
- [x] `TestCommitDetailRailNavigatesAndFollowsHistory` を補助へ移す。タッチの有無が切り替わる箇所はセッションの開き直しにする (AC-1)
- [x] `TestInlineChangesRemainVisibleWithSourceHighlighting` を移す (AC-1)
- [x] `TestFileHeadingFollowsVisibleDiff` を移す (AC-1)
- [x] `TestLongFilePathKeepsViewedOnTheHeaderRow` を移す (AC-1)
- [x] browser-use への参照（`exec.LookPath("browser-use")`、`browser-use` の呼び出し、`python` サブコマンドの CDP 呼び出し）が `viewer_browser_test.go` に残っていないことを `grep` で確かめる (AC-1)

### Phase 2

- [x] 条件待ちの補助（`page.waitForFunction`、時間切れ付き。文字列の式はページの CSP で再評価できないので、関数で渡す）を足す (AC-4)
- [x] 閉じる猶予の後に開き直す箇所の `wait 0.5` を条件待ちにする (AC-4)
- [x] `closesAfter` の `wait 0.5` を条件待ちにする (AC-4)
- [x] `startOutsideRail` 前の `leave, wait 0.5` を条件待ちにする (AC-4)
- [x] 固定待機（`wait 0.5` と `time.Sleep(500`）が残っていないことを `grep` で確かめる（`time.Sleep(2100` はスコープ外）(AC-4)

### Phase 3

- [x] `inputKind(event)` を足し、行の click と `pointerenter` / `pointerleave` の判定をそれに置き換える（構造だけの変更・別コミット）(AC-2)
- [x] `closeRail({ restoreFocus })` を足し、Escape と行の選択をそれに置き換える（別コミット）(AC-2)
- [x] `event.detail === 0` と `pointerType` の判定が `inputKind` の中だけにあることを `grep` で確かめる (AC-2)

### Phase 4

- [x] 隠すときに状態が残ることを再現するブラウザテストを足し、失敗を確かめる。ブラウザは隠れたレールにも離脱を届けるので、届かなかった状態は合成の `pointerenter` で作った。キーボード側は Chrome が隠れた要素のフォーカスを外して自然に戻るので、失敗するテストは作れなかった (AC-3)
- [x] `showCommit` でレールを隠すとき `pointerInRail` / `keyboardInRail` を戻す (AC-3)

## Phaseごとのテストタスク

### Phase 1

- [x] `ACT_AS_PR_BROWSER_TEST=1 go test` で 4 本が Playwright だけで通る (AC-1)
- [x] `ACT_AS_PR_BROWSER_TEST` を設定しないと 4 本とも skip になる (AC-1)
- [x] `playwright-cli` が `PATH` に無いと skip になる（`PATH` を絞って確かめる）(AC-1)
- [x] `ACT_AS_PR_SCREENSHOT_DIR` を指定するとスクリーンショットが保存される (AC-1)
- [x] 移行前後で assert の一覧を突き合わせ、弱まった検査が無いことを確かめる (AC-1)
- [x] `(hover: hover)` が真のデスクトップで、タップが `pointerType: touch` で届く（タッチ兼用端末のテスト）。`hasTouch` だと `(hover: none)` になるため、タッチなしのコンテキストで CDP の `Input.dispatchTouchEvent` を送る方式にした (AC-1)

### Phase 2

- [x] 置き換え後のブラウザテストが通る (AC-4)
- [x] 待つ条件をわざと外して、時間切れで失敗することを 1 回確かめ、元に戻す (AC-4)

### Phase 3

- [x] 既存のブラウザテスト一式が通る（開閉の分岐 11 個・キーボード・タッチ・猶予）(AC-2)
- [x] 分岐を壊す確認: `inputKind` を常に `'other'` にすると落ちる (AC-2)
- [x] 分岐を壊す確認: `closeRail` のフォーカスの抑制を外すと落ちる。Escape と行の選択のテストが落ちた（開き直さないことは既存テストが守っている）。テストの追加は不要 (AC-2)

### Phase 4

- [x] 足したテストが、修正前は失敗し、修正後は通る (AC-3)
- [x] 既存のブラウザテスト一式が通る (AC-3)

## ドキュメントタスク

- [x] この steering の tasklist を Phase ごとに更新する (AC-1)

## E2Eチェックリスト

- [x] キーボード: Tab でマーカー列にフォーカスしてカードが開き、矢印で行を移り、Escape で閉じてフォーカスがマーカー列へ戻る (AC-5)
- [x] キーボード: 行で Enter を押すとコミットが開き、カードが閉じてフォーカスがマーカー列へ戻る (AC-5)
- [x] マウス: マーカー列へ移すとカードが開き、離れると猶予のあとで閉じる (AC-5)
- [x] マウス: 行をクリックするとコミットが開き、カードが閉じ、フォーカスは動かない (AC-5)
- [x] タッチ: マーカー列のタップで開閉し、カード内のタップでは閉じず、行のタップで閉じる (AC-5)
- [x] 一覧のスクロール位置: 開くと現在の行が見える位置になり、閉じる猶予の間に戻っても動かない (AC-5)
- [x] レールを隠して再表示したあと、キーボードで開いて外へ出るとカードが閉じる (AC-3, AC-5)
- [x] 修正範囲を最終状態でスクリーンショットに撮り、画像で崩れがないことを確かめる (AC-5)

## 総合検証

- [x] format（`gofmt -l .` が空）
- [x] lint（`go vet ./...`）
- [x] typecheck（該当なし: Go は `go vet` / ビルドで検査する）
- [x] build（`go build ./...`）
- [x] unit test（`go test ./...`）
- [x] 関連integration/E2E（`ACT_AS_PR_BROWSER_TEST=1 go test`）
- [x] security/audit（該当なし: 認証・依存・外部入力に関わる変更なし）

## 完了条件

- [x] 全受け入れ条件を検証済み
- [x] tasklistの全必須項目が完了
- [x] format / lint / typecheck / build / testが成功
- [x] requirements.md / design.md / tasklist.md間に矛盾がない
- [x] 未対応項目を理由付きで記録している
- [x] 実行した検証コマンドと結果を報告できる

## 未対応項目の記録

- `time.Sleep(2100 * time.Millisecond)`（`TestFileHeadingFollowsVisibleDiff` のスクリーンショット前の待機）は固定待機として残す（理由: 0.5 秒の固定待機ではなく、依頼のスコープ外。報告のみ）

## Phase完了報告項目

各Phase完了時に次を報告する。

- 実装内容
- 実行したテストと結果
- 発見した制約
- 設計変更と理由
- tasklist更新内容
- 次Phase
