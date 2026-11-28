# コミット詳細レールの後回し 4 件

## 正本の役割分担

- `requirements.md`: 要求、スコープ、受け入れ条件、実行ルール（このファイル）
- `design.md`: 実装設計
- `tasklist.md`: 実装タスク、進捗、完了状態
- 元Plan: なし（新規Steering作成）
- 参照のみ（変更しない）: `.steering/codex/20261128-commit-detail-rail/`。この作業はその完了時に後回しにした 4 件を扱う

## 作業の所在

- branches: commit-rail-followups
- PR: 未作成

## 背景

コミット詳細レールの作り直し（`.steering/codex/20261128-commit-detail-rail/`）で、次の点を後回しにした（依頼では 4 件にまとめている）。

- ブラウザテスト（`viewer_browser_test.go`）が browser-use に依存している。ブラウザ側の都合で、開いた後に別の仕組みで開き直す回避策（shim）が要る状態だった。Playwright CLI（`playwright-cli`）は `file:` プロトコルを拒否するため、そのまま移すと開けない
- 入力の種類の判定が `viewer.js` の 2 か所（クリックの `event.detail === 0` と、ポインターのイベントの `pointerType`）に分かれている
- Escape と行の選択が、「フォーカスを戻してから閉じる」という呼ぶ順番に頼っている。順番を入れ替えると、フォーカスを戻した時点でカードが開き直る
- レールを隠すときに、マウスとキーボードの状態の変数（`pointerInRail` / `keyboardInRail`）を戻していない
- テストの 0.5 秒の固定待機が 3 か所ある

## 目的

後回しにした 4 件を直し、ブラウザテストを Playwright CLI で shim なしに回せる状態にする。

## ユーザーストーリー

- 開発者として、`ACT_AS_PR_BROWSER_TEST=1 go test` を、ブラウザ側の回避策なしで回したい。テストの結果が環境の癖に左右されないようにするため
- 開発者として、入力の種類の判定と閉じ方を 1 か所ずつ読めば全体が分かる状態にしたい。次の変更で入力の種類の扱いが食い違わないようにするため

## 機能要件

1. ブラウザテスト 4 本を Playwright CLI へ移す
2. 入力の種類の判定を 1 か所にまとめ、Escape と行の選択の閉じ方を、呼ぶ順番に頼らない形にする
3. レールを隠すときに、マウスとキーボードの状態の変数を戻す
4. テストの固定待機を、要素の状態・属性の変化を待つ形にする

## 非機能要件

- 見た目（色・余白・アニメーション）を変えない。`viewer.css` と `viewer.html` は変えない
- 振る舞いを変える修正は、AC-2 の閉じ方の整理と AC-3 のみ。そのほかの開閉・キーボード・スクロール位置の振る舞いは移行の前後で同じにする

## 受け入れ条件

- AC-1: ブラウザテスト 4 本が Playwright CLI だけで通り、browser-use と shim に依存しない
  - [ ] 対象は `TestCommitDetailRailNavigatesAndFollowsHistory` / `TestInlineChangesRemainVisibleWithSourceHighlighting` / `TestFileHeadingFollowsVisibleDiff` / `TestLongFilePathKeepsViewedOnTheHeaderRow`
  - [ ] `ACT_AS_PR_BROWSER_TEST=1` のときだけ動く。未設定なら skip する
  - [ ] `playwright-cli` が無いときは skip する（browser-use が無いときの skip と同じ扱い）
  - [ ] 移行の前後で検査（assert）の内容を弱めない。タッチ・マウス・キーボードの入力は、ブラウザに実際の入力として送る（DOM の `click()` で代用しない）
  - [ ] `ACT_AS_PR_SCREENSHOT_DIR` を指定したときのスクリーンショット保存を保つ
  - [ ] タッチの有無・画面幅・動きの減らし方の切り替えは、Playwright の設定（セッションの設定とコマンド）で行う
- AC-2: 入力の種類の判定が 1 か所にあり、Escape と行の選択の閉じ方が呼ぶ順番に頼らない
  - [ ] クリックが、キーボード操作で起きたものか、ポインターで起きたものかの判定と、ポインターのイベントがマウスのものかの判定が、同じ 1 つの関数を通る
  - [ ] Escape と行の選択が、同じ 1 つの閉じる処理を通り、フォーカスをマーカー列へ戻したときにカードが開き直らない
  - [ ] 既存の開閉の分岐（キーボード・マウス・タッチ・タッチ兼用端末・閉じる猶予）の挙動は変わらない
- AC-3: レールを隠すときに、マウスとキーボードの状態の変数を戻す
  - [ ] マウスのポインターがレール内にある状態でレールが隠れ、ポインターの離脱が届かなかった後に、再び表示してキーボードで開いて外へ出ると、カードが閉じる
- AC-4: テストの 0.5 秒の固定待機 3 か所が、要素の状態・属性の変化を待つ形になる
  - [ ] 閉じる猶予が過ぎたこと（カードの `visibility` が `hidden` になること）を待つ
  - [ ] 待つ条件が満たされないときは、時間切れで失敗する（待ち続けない）
- AC-5: 画面の動作を Playwright で自分で確かめて報告する
  - [ ] キーボード（Tab・矢印・Escape・Enter）、開閉、一覧のスクロール位置を、実際のブラウザで操作して確かめる
  - [ ] 修正範囲を最終状態でスクリーンショットに撮り、画像で崩れがないことを確かめる

## 安全不変条件

- `.steering/codex/20261128-commit-detail-rail/` は変更しない
- push しない
- `viewer.css` / `viewer.html` / 描画（`renderer.go` など）を変えない
- 直さないと決めたもの（カードの外をタップしたら閉じる、`display: flow-root` の理由の確認、tasklist の長い項目）には手を付けない

## スコープ外

- 540 行あるテスト関数の分割
- `viewer.js` の整理（AC-2・AC-3 に必要な箇所以外）
- カードの外をタップしたら閉じる挙動
- `display: flow-root` の理由の確認
- 既存 steering の tasklist の長い項目の整理
- `time.Sleep(2100 * time.Millisecond)`（`TestFileHeadingFollowsVisibleDiff` のスクリーンショット前の待機）。0.5 秒の固定待機ではないので今回は触らず、報告のみにする

## 前提

- `playwright-cli` 0.1.22 が入っている（`~/.local/share/mise/installs/npm-playwright-cli/0.1.22/`）。ブラウザは Playwright の Chromium
- `playwright-cli` は `file:` プロトコルを拒否する（`Access to "file:" protocol is blocked`）。テストはローカルの HTTP サーバー（Go の `net/http/httptest`）で配信して開く
- `hasTouch` と `isMobile` を設定したコンテキストでは `(hover: none)` が真になる。設定しないデスクトップでは `(hover: hover)` が真になる（スクラッチで確認済み）
- このリポジトリでは `.steering` は git 管理下の実ディレクトリで、既存の steering はここに置かれている（グローバルの「ストアへの symlink」の規約とは異なる。既存の流儀に従い、この steering も同じ場所に置く）

## 未確定事項

- なし

## 制約

- Go 1.23（`go.mod`）。テストは標準ライブラリだけで書く。新しい依存を足さない
- コメントとコミットメッセージは日本語
- ブラウザテストは `ACT_AS_PR_BROWSER_TEST=1` のときだけ動く（既存の仕様）

## 実行ルール

- `/impl`（自己実装モード・continuous）で進める。テストファースト。小さなコミット。構造的変更と振る舞いの変更を分けてコミットする
- Phase 1（Playwright への移行）を先に行う。Phase 2 以降のテストを shim なしで回すため
- 画面の動作はユーザーに頼まず、Playwright で自分で確かめる
- push はしない。PR も作らない（ユーザーの判断）

## 停止して確認する条件

- 既存ファイルの破壊 / 重要要件を満たせない / 公式仕様の制約による重要な設計変更 / 大きな依存追加 / ユーザーデータ・本番環境への操作 / 管理対象外の変更 / 秘密情報が必要
- タッチ・マウスの入力を Playwright で送れず、検査を弱める必要が出たとき
- AC-2 の整理で、既存の開閉の挙動が変わることが分かったとき
