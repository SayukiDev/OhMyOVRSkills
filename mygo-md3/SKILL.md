---
name: mygo-md3
description: MyGo (github.com/egoist/mygo) のネイティブ UI (`mygo/ui`) と Mayu (github.com/harukizmoe/mayu, Material Design 3) でデスクトップアプリを作るときの設計と UI スタイル。アプリの構成、ウィンドウ・トレイ・単一インスタンス、テーマ (seed color / ダーク / Compact)、サイドバー付き設定ウィンドウのレイアウト、共通部品モジュール github.com/SayukiDev/mygo-md3kit (`md3kit`: カード・バナー・設定行・スイッチ・テキストフィールドなどのウィジェットとキャッシュ付きテーマ)、モーション、非同期処理、ui.Tester でのテスト、mygo build での配布。mygo / mayu を import する Go プロジェクトで GUI を追加・変更するとき、「mygo」「mayu」「MD3」「Material You」の UI を作るときに使う。
---

# mygo-md3: MyGo + Mayu (Material Design 3) のアプリ設計と UI スタイル

OVR-ChatInput で固めた作り方。新しいアプリでも同じ見た目と構成にするためのもの。

共通部品はモジュール `github.com/SayukiDev/mygo-md3kit` (package `md3kit`、AGPL-3.0) にある。
コピーせず import して使う。部品を作り直さない。

```go
import md3kit "github.com/SayukiDev/mygo-md3kit"
```

| ファイル | 中身 |
| --- | --- |
| `widgets.go` | 文字サイズ (`SizeBody` ほか)、サイドバーの寸法、モーション、`Banner` / `Card` / `Meta` / `SettingRow` / `NavItem` |
| `controls.go` | `FilledButton` ほかボタン、`Lively`、`Toggle`、`TextField`、`NumberField`、`Segmented`、`SelectField` |
| `icons.go` | 線画アイコンを作る `Stroke` と、バナーの `IconInfo` / `IconWarning` / `IconCheck` |
| `theme.go` | `SetSeed` / `Seed` / `SetDark` / `Dark` と、スキームをキャッシュする `UseTheme` |

- 依存は mygo と mayu だけ。VR や OpenVR のことは知らない (それは `mygo-ovrkit`。mygo-openvr スキル)。
  この境界は `kit_test.go` が import を調べて守っている。コンポーネントに VR のロジックを混ぜない。
- 足りない部品や直したい挙動は、アプリにコピーして変えるのではなく `mygo-md3kit` を直して版を上げる。
  そのアプリでしか使わない部品は `internal/gui/` に置く。
- `templates/icons.go` — アプリ固有の線画アイコンの例 (`md3kit.Stroke` で作る)。`internal/gui/` に置いて足し引きする。
- 中身を確かめるときは `go list -m -f '{{.Dir}}' github.com/SayukiDev/mygo-md3kit`。

## スタック

| 役割 | モジュール | 備考 |
| --- | --- | --- |
| アプリ・ウィンドウ・トレイ・ダイアログ | `github.com/egoist/mygo` (v0.10.0) | cgo なし。`CGO_ENABLED=0` でビルドできること |
| 即時モード UI | `github.com/egoist/mygo/ui` | `ui.Row` / `ui.Column` / `ui.Box` / `ui.Text` / `ui.Icon` / `ui.Scroll` と `*Base` 要素 |
| MD3 コンポーネントとテーマ | `github.com/harukizmoe/mayu` (v0.1.1) | `mayu` (facade)、`mayu/theme`、`mayu/components`、`mayu/symbols` |
| 共通の MD3 部品 | `github.com/SayukiDev/mygo-md3kit` | package `md3kit`。mygo と mayu の版はこれに合わせる |

API に迷ったら記憶で書かず、モジュールキャッシュの文書を読む。

```sh
go list -m -f '{{.Dir}}' github.com/egoist/mygo      # docs/ui/*.md (layout, motion, transitions, testing, windows ...)
go list -m -f '{{.Dir}}' github.com/harukizmoe/mayu  # README.md (コンポーネント一覧), AGENTS.md, mayu.go, examples/gallery
```

## パッケージ構成

```
main.go                 フラグを読んで app.Run(cfg) を呼ぶだけ。アイコンは //go:embed
mygo.json               名前・identifier・version・アイコン・Linux の依存 (mygo build が読む)
internal/app/           組み立て: 設定、ログ、サービス、ウィンドウ、トレイ、ショートカット
internal/gui/           ウィンドウの中身 (View)。mygo.Window は Attach で受け取るだけ
internal/state/         サービスが書き、GUI が読む共有状態 (Store.Get / Update / Subscribe)
options/                設定 (JSON)。Load / Save / Apply / Updated / AddHook
pkg/...                 アプリに依存しない部品
```

- `gui` は `mygo` のウィンドウを自分で作らない。`app` が `mygo.NewWindow` して `gui.App.Attach(win)` する。
  ホストの機能 (`SystemDark`, `ThemeChanged`, `OpenInput`, `Pick`) は `gui.App` の関数フィールドで渡す。
  こうすると `gui` はウィンドウなしでテストできる。
- OS ごとの差は `xxx_windows.go` / `xxx_linux.go` / `xxx_other.go` (`//go:build !windows`) に分ける。

## アプリのライフサイクル (`internal/app`)

```go
func Run(cfg Config) {
	mygo.App.SetName(Name)                      // 最初に。ロックもウィンドウ位置もこの名前で決まる
	if !mygo.App.RequestSingleInstanceLock() {  // 2 つ目の起動はここで終わる
		return
	}
	// 設定とログを読む → サービスと gui.App を作る
	mygo.App.WhenReady(a.ready)   // メインスレッド。ウィンドウを開き、裏の goroutine を始める
	mygo.App.OnQuit(a.shutdown)   // ctx を cancel し、サービスを閉じる
	mygo.App.Run()
}
```

- 起動に時間がかかるもの (エンジンの起動など) は `ready` の中で goroutine に出し、ウィンドウを先に出す。
  進み具合は `state` に書く。
- トレイ常駐: `mygo.NewTray` が成功したら `mygo.App.OnWindowAllClosed(func() {})` で終了を止める。
  失敗したら何もせず、最後のウィンドウを閉じると終了する動きに任せる。
  `OnBeforeQuit` で `quitting` を立て、`OnSecondInstance(args, _)` で `-quit` なら `mygo.App.Quit()`、
  それ以外は `showMain()`。
- ウィンドウを閉じたら `OnClosed` で `Detach` して参照を捨て、次に開くときは作り直す (GPU の資源も戻る)。
- メインスレッド以外から UI に触るときは `mygo.RunOnMain(func() { ... })`。
- フレームのテーマは `mygo.Theme.SetSource(mygo.ThemeLight / ThemeDark / ThemeSystem)`、
  デスクトップの配色が変わったら `mygo.Theme.OnUpdated(a.ui.Invalidate)`。

### ウィンドウ

```go
const windowBackground = "#111318"            // 最初の描画までの色
var frameless = runtime.GOOS == "linux"       // KWin は隠したタイトルバーの上に自前のを出すため

win := mygo.NewWindow(mygo.WindowOptions{
	Title: "App", Width: 900, Height: 660, MinWidth: 640, MinHeight: 440,
	StateKey:        "main",                    // 位置と大きさを覚える
	TitleBarStyle:   mygo.TitleBarHidden,       // タイトルバーは View が描く。Windows では影とスナップが残る
	Frameless:       frameless,
	BackgroundColor: windowBackground,
	Content:         ui.View(a.ui.View),
})
```

- Linux (frameless) ではシステムがウィンドウボタンを描かないので、`gui.App.WindowButtons = frameless` にして
  タイトルバーに最小化・最大化・閉じるを自分で描く (幅 44、閉じるはホバーで `Error` / `OnError`)。
- 高さ固定の細いウィンドウ (`MinHeight == MaxHeight`) を frameless にするときは `DisableShadow: true`。
  GTK が影を高さに数えて数ピクセル高くなる。ボタンなしは `HideWindowButtons: true`、最前面は `AlwaysOnTop`。
- 中身の大きさでウィンドウを決めるときは `UseContentSize: true` (+ `DisableResize`)。

## View の形

```go
func (a *App) View(c *ui.Context) {
	t := mayu.Use(c, mayu.ThemeOptions{SeedColor: a.seed, Dark: a.Dark(), Density: mayu.DensityCompact})
	snap := a.st.Get()                                  // フレームごとに共有状態の写しを 1 回取る
	mayu.ToastHostWith(c, mayu.ToastHostOptions{Placement: mayu.ToastBottomEnd})

	ui.Column(c).Fill().Background(t.Scheme.SurfaceContainerLow).Children(func() {
		a.titleBar(c, t)
		ui.Row(c).FillWidth().Grow(1).MinHeight(0).Children(func() {
			a.sidebar(c, t)
			ui.Box(c).Grow(1).FillHeight().Background(t.Scheme.Surface).
				Border(1, t.Scheme.OutlineVariant).Radius(theme.CornerMedium, 0, 0, 0).Children(func() {
				ui.Scroll(c).Fill().Key(int(a.page)).Transition(md3kit.PageMotion).Children(func() {
					ui.Column(c).FillWidth().Padding(20, 24, 24, 28).Gap(12).Children(func() {
						// switch a.page { ... a.xxxPage(c, t, snap) }
					})
				})
			})
		})
	})
}
```

- 即時モード。毎フレーム全部を組み立てる。操作の結果は戻り値で受ける
  (`if md3kit.Toggle(c, t, &o.X) { a.apply(c) }`、`b.Clicked()`、`field.Changed()` / `Submitted()`)。
- 子は状態が決まってから作る。`Children(func(){...})` はその場で実行される。
- 要素ごとの状態は名前付きで持つ: `e.AnimateTo("p", target, ui.Snappy)`、`e.AnimateColor("bg", color, md3kit.MotionColor)`。
- 同じ場所に別の中身を出すときは `Key` を変える (`ui.Scroll(c).Key(int(a.page))`, `c.Key("check")`)。
- 時間で変わるものは `c.After(d)` で次の描画を頼む。別 goroutine からは `win.Invalidate()`。
- タイトルバーは `c.TitleBar()` の `Height` / `Left` / `Right` を空け、ドラッグ領域に `.DragWindow()`。
- ショートカットは `c.Shortcut(0, ui.KeyEscape)`、押しっぱなしの判定は `c.KeyDown(ui.KeyDelete)`
  (IME 変換中は `field.Composing()` で外す)。

### テーマ

- 色は必ず `t.Scheme.*` (MD3 のロール) から取る。色コードを直接書かない。
  - 地: ウィンドウ `SurfaceContainerLow`、ページ `Surface`、カード `SurfaceContainerLow`、ポップアップ `SurfaceContainerHigh`
  - 文字: 本文 `OnSurface`、補足 `OnSurfaceVariant`
  - 選択中 (ナビ、セグメント、リストの項目): `SecondaryContainer` / `OnSecondaryContainer`
  - 主アクション: `Primary` / `OnPrimary`。注意: `TertiaryContainer`。エラー: `ErrorContainer` / `Error`
  - 枠: `Outline` (操作できるもの)、`OutlineVariant` (区切り)
- seed color: 動的カラーがオンでデスクトップのアクセントカラー (A != 0) があればそれ、なければアプリの既定色
  (`ui.Hex("#8AB4F8")`)。View の中で毎フレーム `c.Preferences().Accent` を読んで決めない。
  `internal/app` が起動時 (`ready`) と設定変更時 (`opt.AddHook`) に
  `mygo.Theme.Preferences().Accent` (メインスレッド専用) から決めて渡し、View はその値を使うだけにする。
  View で決めると、ウィンドウを開いていない間 (トレイ常駐、SteamVR からの起動) は誰も色を設定せず、
  同じ seed を使う別の画面 (VR オーバーレイなど) が既定色のままになる。
- ダーク: 設定が system / light / dark の 3 択 (`md3kit.Segmented`)。system は `mygo.Theme.IsDark`。分からなければダーク。
- 密度は `mayu.DensityCompact`。角丸は `theme.CornerExtraSmall` (フィールド) / `CornerSmall` (セレクト) /
  `CornerMedium` (カード、バナー、ページの角) / `CornerExtraLarge` (ピル型の入力欄)。
- ホバー・フォーカス・押下は `components.ApplyStateLayer(bg, fg, hovered, focused, pressed)` で重ねる。
  無効は `OnSurface.Alpha(components.DisabledContainerAlpha / DisabledContentAlpha)`。
- `mayu.Use` は seed からスキームを作るのに数十 ms かかる。高頻度で描くオフスクリーンの View では
  `md3kit.UseTheme(c)` を使う。seed とダーク / ライトの組ごとに一度だけ作ってキャッシュする。
  アプリは `md3kit.SetSeed` / `md3kit.SetDark` で渡し、ウィンドウの View は `md3kit.Seed()` を `mayu.Use` に入れる。

### 寸法と文字

| 名前 | 値 | 用途 |
| --- | --- | --- |
| `md3kit.SizePageTitle` | 24 (weight 500) | ページの見出し |
| `md3kit.SizeTitle` | 15 (weight 600) | カード・バナーの題 |
| `md3kit.SizeBody` | 13 | 本文、設定の名前、ボタン |
| `md3kit.SizeSmall` | 12 | 補足 (`md3kit.Meta`)、設定の説明 |
| サイドバー | 幅 200 / たたむと 60、padding 10、項目の高さ 40・radius 20、アイコン 18 | |
| ページ | padding `20, 24, 24, 28`、gap 12 | |
| カード | padding `16, 18`、gap 14、アイコン 20 | |
| フィールド | 高さ 48 (テキスト) / 56 (セレクト)、セグメント 34、スイッチ 44×26 | |

Material の既定より一段小さい。設定ウィンドウは近くで読み、項目が多いため。

### モーション

- 色: `md3kit.MotionColor` = 150ms `EaseOut`。押下: `md3kit.PressPose` で Scale 0.97、`ui.Snappy`。
- ページ切り替え: `md3kit.PageMotion` = 260ms、下から 14 上がる、退場なし (`ExitDuration: -1`)。
- カード・バナーの出入り: `md3kit.BlockMotion` = 220ms `EaseInOut`、`Position` / `Colors` / `Collapse`。
- スイッチのつまみとサイドバーの開閉はばね (`ui.Snappy` / `ui.Smooth`)。
- mayu のボタンは状態を即座に切り替えるので、`md3kit.Lively(b.Element)` を通した `md3kit.FilledButton` などを使う。

### ページの組み立て

```go
func (a *App) somePage(c *ui.Context, t *theme.Theme, snap state.Snapshot) {
	a.header(c, t, func() {                       // 見出しと、右側のアクション
		md3kit.OutlinedButton(c, "再取得").Icon(iconRefresh).Disabled(a.busy).OnClick(a.load)
	})
	md3kit.Banner(c, t, md3kit.BannerInfo, "題", "いまの状態と、どうすればよいか")   // ページの先頭に 1 つ
	md3kit.Card(c, t, iconVoice, "題", "説明", func() {
		md3kit.Meta(c, t, "状態: …")
		md3kit.SettingRow(c, t, "設定の名前", "何が起きるか", func() {
			if md3kit.Toggle(c, t, &o.Enabled) {
				a.apply(c)
			}
		})
	})
}
```

- 順番は header → `md3kit.Banner` (状態 1 つ: error > 警告 > info/success) → `md3kit.Card` の並び。
- ボタンの強さ: 主アクション `md3kit.FilledButton` / `md3kit.TonalButton`、その他 `md3kit.OutlinedButton`、弱いもの `md3kit.TextButton`。
- 選択肢が 2〜3 個なら `md3kit.Segmented`、多ければ `md3kit.SelectField` (`[]mayu.SelectOption[T]`)。
  保存済みの値が一覧にないときは「(保存済みの…)」として足し、選択が消えないようにする。
- スライダーは `mayu.LabeledSlider(c, &v, lo, hi, mayu.LabeledSliderOptions{Label, FormatValue})`。
  表示する単位 (cm, %) の下書きを持ち、動いたら設定に写す。
- パスは `md3kit.TextField` + 「参照…」ボタン (`mygo.Dialog.Open(mygo.OpenDialogOptions{Parent, Title, DefaultPath, Directory, Filters})`)。
  ダイアログは `async` で出し、ウィンドウを止めない。
- ツールチップ `mayu.Tooltip(c, btn.Element, "…")`、通知 `mayu.ShowToast(c, mayu.ToastOptions{Title, Description, Kind, Close})`。
- アイコンは `md3kit.Stroke(...)` (24×24, stroke 1.8, `currentColor`)。mayu にあるものは `symbols.Check` などを使う。

## 設定と非同期

- すぐ効かせる設定 (スイッチ、セグメント): 設定を書き換えて `a.apply(c)` (= `opt.Apply()`: 保存 + フック)。
- ドラッグ中のスライダー: `a.applySoon(c)` (= `opt.Updated()` でサービスだけ追従し、400ms 止まってから `opt.Save()`)。
  View の先頭で `saveAt` を見て、まだなら `c.After(wait)`。
- 打ちかけで効くと困るもの (ポート、URL、パス): `App` に下書きの文字列を持ち、「適用」ボタンで検証して写す。
- 失敗は `toastError(c, "…できませんでした", err)`。続く状態は `md3kit.Banner`。
- 時間のかかる処理:

```go
func (a *App) async(work func() func()) {
	if a.win == nil { work()(); return }   // テストではその場で両方
	win := a.win
	go func() { done := work(); win.Update(done) }()   // work は goroutine、done はメインスレッド
}
```

  `busy` フラグで二重実行を止め、ボタンを `Disabled(a.busy)` にする。
- サービス → GUI は `state.Store`。`Attach` で一度だけ `st.Subscribe(a.Invalidate)`。
  `Invalidate` は `atomic.Pointer[mygo.Window]` 経由で、どの goroutine からでも呼べるようにする。

## 文言とコメント

- UI の文言とログのメッセージは日本語。ボタンは短い動詞 (「再取得」「初期値に戻す」)、
  説明は「〜します」、失敗は「〜できませんでした」。
- コードのコメントは英語で、何をするかより「なぜそうなっているか」を書く。

## テスト

```go
a := New(srv, opt, st)
tt := ui.NewTesterWith(a.View, 1000, 760, ui.TesterOptions{Dark: true})
tt.Frame()                      // View が読む状態を変えたあと
tt.HasText("SteamVR を探しています")
tt.Click("設定")                // 表示している文字か Label(...) で探す
tt.Advance(time.Second)         // アニメーションを進める
png.Encode(f, tt.Image())       // 見た目の確認
```

- アイコンだけのボタンには必ず `.Label("…")` を付ける (テストとアクセシビリティの両方が使う)。
- テスターの高さに入らない要素は大きさ 0 になりクリックが効かない。全部が入る大きさにする。
- UI を変えたら PNG に出して `Read` で目で確かめる
  (このプロジェクトでは `GUI_SNAPSHOT_DIR=<dir> go test ./internal/gui/...`)。
- システムのダイアログのような外部は関数フィールド (`a.Pick`) で差し替える。

## ビルドと配布

```sh
go run .                          # 開発中はこれで足りる
mygo build -skip-installer        # dist/<os>-<arch>/ 。アイコン・マニフェスト・version は mygo.json から
go install github.com/egoist/mygo/cmd/mygo@v0.10.0   # CLI は go.mod と同じ版を入れる
```

- `mygo.json`: `name`, `identifier`, `version`, `license`, `icon`、`windows.displayName`、
  `linux.{maintainer, comment, categories, command, webview: false, depends: {arch, deb, rpm}}`。
- Linux は tar.gz / deb / rpm / PKGBUILD が出る。Arch のパッケージは `dist/linux-amd64` で `makepkg -f -d`。
- GitHub Actions: タグの push で `windows-latest` と `ubuntu-latest` それぞれ `mygo build -skip-installer` →
  `softprops/action-gh-release`。
