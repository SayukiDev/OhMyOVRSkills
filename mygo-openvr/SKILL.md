---
name: mygo-openvr
description: Go で SteamVR (OpenVR) のオーバーレイアプリを作るときの知識と部品。共通モジュール github.com/SayukiDev/mygo-ovrkit (`openvr` = openvr-go のラッパー、`surface` = MyGo のビューをオーバーレイに出す)、SteamVR のライブラリ探索、起動待ちと再接続、スレッドの制約、MyGo の UI (`mygo/ui`) をオフスクリーンで描いてオーバーレイに出す方法、共有テクスチャ (Windows は D3D11、Linux は GLX の OpenGL)、コントローラーのレーザーポインター・トリガー・グリップでの移動・ボタンのコード・振動、行列と座標系。OpenVR / SteamVR / VR オーバーレイ / openvr-go を扱う Go コードを書く・直すときに使う。
---

# mygo-openvr: Go + MyGo UI で作る SteamVR オーバーレイ

OVR-ChatInput の VR キーボードで動いている作り。UI の見た目は mygo-md3 スキルに従う。

共通部品はモジュール `github.com/SayukiDev/mygo-ovrkit` (AGPL-3.0) にある。コピーせず import して使う。

```go
import (
	"github.com/SayukiDev/mygo-ovrkit/openvr"
	"github.com/SayukiDev/mygo-ovrkit/surface"
)
```

| パッケージ | 中身 | import してよいもの |
| --- | --- | --- |
| `openvr` | SteamVR のロジック。`Session` / `Overlay`、イベント、コントローラー、姿勢、`Matrix34`、共有テクスチャ、ライブラリ探索、ダッシュボードのタブ、マニフェスト登録、アクション入力、プレイスペース、描画設定、vrserver の監視 | `openvr-go`、`purego`、`x/sys` だけ。mygo / mayu は不可 |
| `surface` | MyGo のビュー (`ui.Tester`) をオーバーレイに出すつなぎ。上書き描画、変化したときだけ送る判定、共有テクスチャと raw へのフォールバック | `mygo/ui` と上の `openvr` だけ。コンポーネントは不可 |

- **ロジックとコンポーネントを混ぜない**。`openvr` は UI ツールキットを知らず、MD3 のコンポーネントは別モジュール
  `mygo-md3kit` (mygo-md3 スキル) にあって VR を知らない。両方に触れるのは `surface` だけ。
  この境界は各モジュールの `kit_test.go` が import を調べて守っている。足すときもこの分け方を崩さない。
- 足りない呼び出しや直したい挙動は、アプリにコピーして変えるのではなく `mygo-ovrkit` を直して版を上げる。
- `openvr` の主なファイル: `openvr.go` (セッション、オーバーレイ、コントローラー、姿勢)、
  `paths_{windows,linux}.go`、`texture_{windows,linux,other}.go`、`dashboard.go` (`CreateDashboardOverlay`、
  `SetMouseInput`、`PollPointer`、`Visible`、`RegisterManifest`、`SetAutoLaunch`)、`server_*.go` (`FindServer` / `Alive`)、
  `input.go` (`InitInput` / `Buttons` / `Eyes` / `Haptic`)、`space.go` (`MoveSpace`)、`render.go` (`RenderSettings`、`AppThrottle`、`Gaze`)。
- `templates/overlay/` — アプリ側に置く部品 (package `overlay`)。アプリごとに変わるのでコピーして使う
  - `geometry.go` — `invert` / `pointAt` (レーザーの当たり判定) / `push` (スティックで前後) / `flatten` / 既定の位置
  - `pointer.go` — レーザーの線の絵と向き (`beamImage` / `beamAt`)、画像に描くポインターの輪 (`drawPointer`)
  - `corners.go` — 角丸とカードの外を透明にするマスク

依存: `github.com/SayukiDev/openvr-go` (AGPL-3.0-only。アプリのライセンスに注意)、`github.com/ebitengine/purego`。
どちらも cgo なし。対応は windows/amd64 と linux/amd64。

バインディングは C API と 1:1 (`vr.VROverlay().SetOverlayAlpha(...)`)。ラッパーにない呼び出しが要るときは
`openvr-go` の `README.md` (C との対応表) と `openvr/zz_*.go` を読んでから `mygo-ovrkit` の `openvr` パッケージに足す。

```sh
go list -m -f '{{.Dir}}' github.com/SayukiDev/openvr-go
go list -m -f '{{.Dir}}' github.com/SayukiDev/mygo-ovrkit
```

## 接続

```go
vr, err := openvr.Init()          // errors.Is(err, openvr.ErrNotRunning) なら SteamVR がまだない
defer vr.Close()
ov, err := vr.CreateOverlay("vendor.app.name", "表示名")   // key はシステム全体で一意
defer ov.Destroy()
```

- **スレッド**: OpenVR はスレッドセーフではない。`Init` が `runtime.LockOSThread()` するので、
  `Session` / `Overlay` / `Texture` は全部 `Init` を呼んだ goroutine から使う。1 セッション = 1 goroutine で、
  終わったらその goroutine ごと捨てる (`go func() { done <- h.session(ctx) }()`)。
- **SteamVR を勝手に起動しない**: `VRApplicationOverlay` で Init すると SteamVR が立ち上がってしまう。
  先に `VRApplicationBackground` で Init して起動しているか確かめ、`Shutdown` してから Overlay で Init し直す。
  `Shutdown` の直後に同じプロセスからつなぎ直すと、vrserver が古い接続の強制切断 ("Old connection found
  for pid ...") に新しい接続のオーバーレイを巻き込み、直後の呼び出しが `VROverlayError_InvalidHandle` に
  なることがある。`Init` は間に 2 秒 (`probeSettle`) 待つ。
- **待ちと再接続**: `ErrNotRunning` (ライブラリがない / `InitInstallationNotFound` / `InitHmdNotFound` /
  `InitNoServerForBackgroundApp` / `InitPathRegistryNotFound` / 無線 HMD が未接続の `DriverWirelessHmdNotConnected` /
  `InitHmdNotFoundPresenceFailed` / `InitShuttingDown`) は失敗ではない。3 秒おきに試す。システムイベントの `EventQuit` を見たら
  セッションを抜けて、また待つ。状態 (無効 / 探している / 接続済み / エラー) は共有状態に書いて GUI に出す。
- **つないですぐ切らない・失敗はバックオフ**: 接続から数十 ms で `VR_Shutdown` すると、起動直後の
  vrcompositor が SIGBUS で落ちた例がある (SteamVR 2.19.6、Linux)。死んだコンポジターは次の Overlay の
  `VR_Init` で再起動され、それが失敗すると vrserver ごと落ちる。だから (1) `SetOverlayInputMethod` や
  `SetOverlayFlag` のような個別の呼び出しの失敗ではセッションを抜けない (警告だけ。本当に壊れていれば
  次の画像の送信が失敗する)、(2) `ErrNotRunning` 以外の失敗が続くあいだは 10 秒 → 30 秒と間隔を延ばし、
  1 分以上続いたセッションのあとは数え直す。
- **ライブラリの場所**: フルパスだけを試す (名前だけだと別の `openvr_api` を拾う)。実行ファイルの隣 →
  `openvrpaths.vrpath` の `runtime[]` (`%LOCALAPPDATA%\openvr`、`~/.config/openvr`、Flatpak の
  `~/.var/app/com.valvesoftware.Steam/.config/openvr`) の `bin/win64|linux64` → Steam の既定の場所。
  見つかるまで毎回探し直す (動作中に SteamVR を入れることがある)。

## ループ

```go
const (
	frameInterval  = 11 * time.Millisecond   // 表示中 (約 90Hz)
	hiddenInterval = 100 * time.Millisecond  // 隠れているあいだ
)
for {
	turn := time.Now()
	// 1. 設定の変化を取り込む (版数を atomic で比べる): 幅、不透明度、置き場所
	// 2. vr.PollEvent() を空にする。EventQuit なら return nil
	// 3. コントローラーのボタンで表示・非表示、位置の戻し
	// 4. 置く (place)、グリップでつかんで動かす
	// 5. ov.PollEvent() を空にする
	// 6. レーザーの当たり判定 → UI にポインターとして渡す
	// 7. 描いて surf.Present(tt) (変わっていなければ送られない)
	if !sleep(ctx, wait-time.Since(turn)) { return nil }   // 周期は回の頭から数える
}
```

周期を「描いたあと 11ms 待つ」にすると、描画にかかった分だけポインターが遅れていく。

## MyGo の UI をオーバーレイに出す

ウィンドウなしで View を描くのに `ui.Tester` を使う (テスト用の名前だが、オフスクリーン描画そのもの)。

```go
tt := ui.NewTesterWith(kb.View, CanvasWidth, Height, ui.TesterOptions{Dark: true})
tt.SetScale(1.5)                       // DIP あたりのピクセル。ヘッドセットで読める解像度に
// 毎回:
tt.Advance(now.Sub(lastFrame))         // View の時計を実時間に合わせる (アニメーションの速さ)
if redraw || tt.FramePending() { tt.Frame() }
img := tt.Image()                      // *image.RGBA。Pix / Stride / Bounds
```

- ポインターは `tt.Move(x, y)` / `tt.Press(x, y)` / `tt.Release(x, y)` / `tt.CancelPress()`。座標は DIP。
  外れたら `tt.Move(-1, -1)`。
- オーバーレイに出すのは `surface` に任せる。`upload` を自分で書かない。

  ```go
  surf := surface.New(ov)
  surf.Fallback = func(err error) { log.Warn("テクスチャを使用できません。画像を直接送信します", err) }
  defer surf.Release()
  // 毎回、tt.Frame() のあと:
  surf.Paint = func(pix []byte, stride, w, h int) { /* ポインターの輪、角丸、マスク */ }
  if _, err := surf.Present(tt); err != nil { return err }   // 送信の失敗はセッションを抜ける
  ```

  - `Present` は `tt.Image()` を自分のバッファに写し、`Paint` で上書きし、前回送ったものと同じバイト列なら送らない。
    `tt` は毎回別のもの・別の大きさでもよい (大きさが変わればテクスチャを作り直す)。
  - `Paint` は写しに描く。ポインターの輪を描き、カードの外を透明にする (`roundCorners` / `cardMask` + `applyMask`)。
    View は画像いっぱいに背景を塗り、角は後からアルファで落とす。
  - 同じ絵でも送り直したいとき (隠して出し直したあとなど) は `surf.Invalidate()`。
  - `Fallback` は raw に落ちた理由を一度だけ受ける。共有テクスチャがそもそもない環境 (`ErrNoTexture`) では呼ばれない。
- 再描画が要るとき: 共有状態の変化 (`st.Subscribe` で `dirty` を立てる)、seed color の変化、
  ポインターの移動、View が `c.After` で頼んだ時刻、アプリ側のタイマー。
- テーマはデスクトップのウィンドウと同じ seed を `md3kit.SetSeed` / `md3kit.Seed` で共有する
  (`github.com/SayukiDev/mygo-md3kit`。アプリの `overlay` パッケージが import する。`mygo-ovrkit` には入れない)。ダーク / ライトも固定せず、
  ウィンドウと同じもの (設定が system なら `mygo.Theme.IsDark()`) を `md3kit.SetDark` / `md3kit.Dark` で渡す。
  `md3kit.UseTheme` のキャッシュは seed とダークの両方をキーにしている。`mygo.Theme.OnUpdated` でも設定し直す。
  `SetSeed` はウィンドウの View からではなく、`internal/app` が起動時と設定変更時 (`opt.AddHook`) に呼ぶ
  (`mygo.Theme.Preferences().Accent`、メインスレッド)。ウィンドウの View は `Seed()` を読むだけ。
  View から呼ぶと、SteamVR から起動してウィンドウを開いていないとき、動的カラーがオーバーレイに効かない。
  `mayu.Use` は毎フレーム呼ぶには重いので `md3kit.UseTheme` (キャッシュ) を使い、mayu のコンポーネントは使わず
  `t.Scheme` の色で `ui.ButtonBase` などを直接描く。
- デスクトップで確かめるために、同じ View を普通のウィンドウでも出せるようにしておく
  (`-overlay-preview`: `mygo.NewWindow{UseContentSize: true, DisableResize: true, Content: ui.View(kb.View)}`)。

### VR 向けの見た目

- 既定の大きさ: 920×472 DIP、Scale 1.5、幅 0.15〜1.5m (`SetWidthInMeters`)、不透明度 0.2〜1 (`SetAlpha`)。
  高さは画像の縦横比で決まる。
- キーは高さ 56、文字 22 (複数文字のラベルは 16)。キー同士の隙間も当たり判定に含め、押せない場所を作らない。
- ポインターの下のキーは隣と色相が違う色にする (`PrimaryContainer` + `Primary` の輪)。
  一段明るいだけではレーザーの先で見分けがつかない。40ms で点き、160ms で戻る。押すと Scale 0.93、乗ると 1.04。
- View のポインターは 1 つだが手は 2 つ。もう片方の手の位置は別に渡し (`Also []Point`)、
  `b.Hovered()` に加えて `b.LayoutBounds().Contains(x, y)` で光らせる。
- 押したキーは「トリガーを引いた場所」で離す。引く動作でコントローラーが動くので、離した場所で判定しない。
  トリガーを引いたままオーバーレイに入ってきた手は押したことにしない。
- キーを押したら 35ms 振動させる。レガシーは `HapticPulse` が 1 フレーム最大約 4ms なので毎フレーム 3ms 送る。
  アクションは `Haptic(hand, 35*time.Millisecond)` を 1 回。

## 画像の渡し方

MyGo のビューなら上の `surface` がここまでを全部やる。以下は `surface` の中身と、ビュー以外の絵
(レーザーの線、ダッシュボードのサムネイル) を渡すときの話。

```go
tex, err := openvr.NewTexture(w, h)    // errors.Is(err, openvr.ErrNoTexture) なら SetRaw だけ
tex.Update(pix, stride)                 // RGBA
ov.SetTexture(tex)                      // Update のたびに渡し直す
// だめなら
ov.SetRaw(pix, w, h)
```

- `SetOverlayRaw` は送るたびに SteamVR がテクスチャを作り直すので**ちらつく**。動く UI は共有テクスチャにし、
  作れない・使えないときだけ `SetRaw` に落とす (一度落ちたらそのセッションは raw のまま)。
  変わらない小さな絵 (レーザーの線) は `SetRaw` でよい。
- Windows: D3D11 のテクスチャを `D3D11_RESOURCE_MISC_SHARED` で作り、`UpdateSubresource` のあと必ず `Flush`
  (SteamVR は別プロセスから読む)。`TextureTypeDirectX`。COM は vtable の番号で直接呼んでいる。
- Linux: SteamVR のクライアントは「渡した瞬間に current な GLX コンテキスト」からテクスチャを読む。
  EGL は不可。1×1 の pbuffer で専用の GLX コンテキストを作り、`SetOverlayTexture` の前に current にする。
  X サーバーが要る (Wayland なら XWayland)。OpenGL は下の行が先頭なので行を上下反転して送る。
  `TextureTypeOpenGL`、ハンドルはテクスチャ名をポインターに入れたもの。
- 大きさが変わったら `Release` して作り直す。

## 座標と行列

- `Matrix34` は `HmdMatrix34_t`: 行優先 3×4。左 3×3 が回転、最後の列が位置 (メートル)。
  `a.Mul(b)` は「b を掛けてから a」。剛体変換の逆は `invert`。
- 軸: +X 右、+Y 上、**-Z が前**。コントローラーの指す向きは `column(pose, 2).scale(-1)`。
  オーバーレイは +Z 側 (表) からしか見えず、当たり判定も表からだけ取る。
- 追跡空間は `TrackingUniverseStanding`。`DevicePose(dev)` が今、`DevicePoseAt(dev, ahead)` が予測。
- 置き方は 2 つ:
  - 手に固定: `ov.SetTransformRelative(device, local)`。SteamVR が毎フレーム追従させる。
  - 部屋に固定: `ov.SetTransformAbsolute(head.Mul(local))`。表示した瞬間の頭の位置から決めて、そのまま置く。
- 既定の位置 (`geometry.go`): 頭の前は `translate(0, -0.25*d, -d) · rotateX(-20°)`、
  手の上は `translate(0, 0.06, -dist) · rotateX(-55°)` (タブレットを持つ角度)。
- ユーザーが動かした位置は「固定先からの相対行列」を `[12]float32` (`flatten`) で設定に保存し、
  どの固定先のものかも一緒に持つ (固定先を変えたら既定に戻る)。
- 部屋に固定したものを隠すときは「頭からの相対位置」を覚え、次に出すとき今の頭から同じ位置に出す。
- コントローラーの電源が後から入ることがある。置けなかったら 1 秒おきに置き直す。

## コントローラー

### 入力の読み方は 2 通り

コントローラーの読み方は、レガシーの状態 (`GetControllerState`) と IVRInput のアクションの 2 つがあり、
`openvr` パッケージは両方を持っている。どちらが上ということはなく、アプリの要件で選ぶ。
**1 つのセッションではどちらか片方にする**: アクションマニフェストを渡したアプリに、SteamVR は
レガシーの状態を返さなくなる。

| | レガシー (`ControllerState`) | アクション (`InitInput`) |
| --- | --- | --- |
| 準備 | なし。つないだらすぐ読める | 起動時に `InitInput(dir)`。マニフェストとバインディングを `dir` に書く |
| ボタンの割り当て | コードで固定。機種の差は自分で吸収する (Index の A など) | SteamVR のバインディング画面でユーザーが変えられる |
| 取れるもの | ボタン、スティック / トラックパッドの軸 | ボタン (bool)、アイトラッキング (まぶたの開き具合を含む) |
| 取れないもの | まぶたの開き具合などアクション専用のデータ | スティックの軸の値 (いまの `Buttons` はクリックだけ) |
| 手の指定 | デバイス番号 (`ControllerIndex(role)`) | 手の番号 (0 = 左、1 = 右) |
| 振動 | `HapticPulse(dev, d)`。1 回最大約 4ms、毎フレーム送る | `Haptic(hand, d)`。長さをそのまま渡せる |
| 向いているアプリ | レーザーで触るオーバーレイ、スティックで動かすもの (OVR-ChatInput) | 視線やまぶたを使うもの、割り当てをユーザーに任せたいもの (OVR-Utils) |

レガシー:

```go
dev := vr.ControllerIndex(openvr.RoleRightHand)      // なければ openvr.InvalidDevice
cs, ok := vr.ControllerState(dev)
trigger := ok && cs.Down(openvr.ButtonTrigger)
lower := ok && vr.LowerButton(dev, cs)               // Index の A を含めて読む
x, y, ok := vr.Stick(dev)                            // -1〜1。なければトラックパッド
vr.HapticPulse(dev, 3*time.Millisecond)              // 続けるなら毎フレーム
```

アクション:

```go
if err := vr.InitInput(filepath.Join(dataDir, "input")); err != nil { /* 入力なしで続ける */ }
// 毎回、読む前に一度:
vr.UpdateInput()
b := vr.Buttons(1)                                   // 右手。b.Trigger / Grip / Upper / Lower / Touchpad
eyes := vr.Eyes()                                    // eyes.Active / Tracked / OpenValid / Open[2]
vr.Haptic(1, 35*time.Millisecond)
```

- `InitInput` は、入っているドライバーの入力プロファイル (`<driver>/resources/input/*.json`) を読んで、
  見つかったコントローラーの種類ごとに既定のバインディングを作る。HMD の種類にはアイトラッキングを割り当てる。
  アクションは `/actions/main` の `in/trigger`、`in/grip`、`in/upper`、`in/lower`、`in/touchpad`、`in/eyes`、`out/haptic`。
- アクションセットはオーバーレイの優先度ではなく通常のアプリの優先度で有効にしている。オーバーレイの優先度だと、
  読んだボタンがゲームに届かなくなる。
- `InitInput` を呼ぶ前、または失敗したあとは、`Buttons` は全部 false、`Eyes` は `Active == false` を返す。
- マニフェストに書くアプリ名はいま `"OVR-Utils"` に固定されている。別のアプリで使うなら `mygo-ovrkit` を直して
  名前を渡せるようにする。
- 上の表の「取れないもの」が要るときは、片方に寄せたうえで `mygo-ovrkit` の `openvr` に足す
  (アクションにスティックの軸を足す、など)。2 つを同じセッションで混ぜて補わない。

SteamVR 自身のポインターを受けるダッシュボードのタブは、どちらとも別に `SetMouseInput(w, h)` + `PollPointer()` で読む
(Y は下が 0。`EventMouseMove` / `EventMouseButtonDown` / `EventMouseButtonUp` / `EventScrollSmooth` / `EventFocusLeave`)。

### レーザーとボタン

以下は自前のレーザーで触るオーバーレイの作り。ボタンの読み方はレガシーとアクションの両方を並べる。

- **SteamVR のポインターは使わない**: `ov.SetNoInput()` (`VROverlayInputMethodNone`) にし、
  `FlagMakeOverlaysInteractiveIfVisible` は false。オーバーレイが入力を受けると、表示中ゲームから
  コントローラーが取り上げられる。レーザーは自分で計算する。`FlagSortWithNonSceneOverlays` は true。
- **レーザーの起点**: コントローラーの姿勢そのものは握りの軸を向いていて、手の感覚よりかなり上を指す。
  レンダーモデルの `"tip"` コンポーネント (`vr.TipPose(dev)`、SteamVR 自身のレーザーと同じ) を使い、
  なければ姿勢そのまま。デバイスごとに一度だけ聞いて覚える。ユーザー設定の角度 (±80°) を `rotateX` で足す。
- **当たり判定**: `pointAt(pose·aim, abs, widthMeters, height/width)` → `u, v` (左上から 0〜1) と距離。
  DIP にするには `u*viewW, v*viewH`。
- **レーザーの線**: 手ごとに別のオーバーレイ (6×960 の縦長の絵、`SetRaw`)。`SetTransformRelative(dev, aim·beamAt(dist, eye))`
  で、長さを距離に合わせ (`SetWidthInMeters(dist/160)`)、軸まわりに回して頭のほうを向かせる。当たっている間だけ `Show`。
- **予測**: 画像に描くポインターは数フレーム遅れて表示されるが、線は SteamVR が表示フレームの位置に置く。
  ずれないように、当たり判定の姿勢は `min(2*frame + vsyncToPhotons, 50ms)` 先を `DevicePoseAt` で取る
  (`vr.FrameTiming()`)。50ms を超える予測は揺れる。
- **ボタン**:

  | 操作 | レガシー (`cs.Down(openvr.ButtonXxx)`) | アクション (`vr.Buttons(hand)`) |
  | --- | --- | --- |
  | トリガー | `ButtonTrigger` | `.Trigger` |
  | グリップ | `ButtonGrip` | `.Grip` |
  | 下のボタン (X / A) | `vr.LowerButton(dev, cs)`。普通は `ButtonA`。**Index は A が `ButtonGrip` として届き**、握りと区別できない | `.Lower`。Index でも握りと区別できる |
  | 上のボタン (Y / B) | `ButtonApplicationMenu` | `.Upper`。ボタンが 1 つの機種ではメニューボタン |
  | スティック | `vr.Stick(dev)`。軸の番号は機種で違うので `PropAxis0TypeInt32 + i` で種類を調べる。なければトラックパッド | `.Touchpad` はクリックだけ。軸の値は取れない |

  Index かどうかは `PropControllerTypeString == "knuckles"` (`vr.IsIndex`)。レガシーで読むときだけ要る。
- **コード (同時押し)**: 押した順で区別する。トリガーを引いたまま下ボタン = 表示切り替え。
  下ボタンを先に押したままトリガーを 500ms 以内に 2 回 = 正面に戻す。トリガー + 上ボタンでも戻す。
  コードのためのトリガーではキーを押さない。レガシーで読む場合、Index ではトリガーを引きながらのグリップは「つかむ」にしない
  (A とグリップが区別できないため。アクションなら区別できる)。
- **つかんで動かす**: レーザーが当たっている手のグリップを握った瞬間に
  `grabLocal = invert(hand)·abs` を覚えて `SetTransformRelative(grabDev, grabLocal)`。握っている間は
  スティックの前後で `push` (距離に比例した速さ、0.08〜10m、デッドゾーン 0.25)。離したら
  `abs = hand·grabLocal` を固定先からの相対に直して保存する。オーバーレイを固定している手ではつかめない。

## SteamVR の設定 (IVRSettings) と描画の負荷

`openvr` パッケージの `RenderSettings` / `SetRenderSettings`、`AppThrottle` / `SetAppThrottle`、`SceneApp`、
`DisplayHz`、`SupportsThrottling`、`Gaze` がこれを包んでいる。中では
`vr.VRSettings()` の `GetInt32` / `SetInt32` などでセクションとキーを読み書きする。書いた値は
`steamvr.vrsettings` に残るので、一時的に変えるものは「元の値」を自分の設定ファイルにも控え、
解除時・終了時・次回起動時 (クラッシュ後) に戻す。値のないキーは `VRSettingsError_UnsetSettingHasNoDefault`
になるので、元がそうだったキーは `RemoveKeyInSection` で消して戻す。
以下は SteamVR 2.19.6 / Linux / Steam Link (vrlink) で実測したもの。

- **アプリの FPS を下げる (固定スロットリング)**: キーは `framesToThrottle` (int)。描画は
  リフレッシュレート / (1 + n) になり、間のフレームは再投影される (72Hz で n=2 → 24fps)。
  - **書く先はアプリ別のセクション**。セクション名はアプリのキーそのもの (VRChat なら `steam.app.438100`)。
    実行中でも即座に効き、キーを消すと戻る。SteamVR の UI と同じく `additionalFramesToPredict` も同じ値で書く。
  - `steamvr` セクションの同名キーは、**実行中のアプリには効かない** (書けるが、コンポジターは全フレームのまま)。
  - 今のシーンアプリのキーは `VRApplications().GetCurrentSceneProcessId()` →
    `GetApplicationKeyByProcessId(pid)`。アプリは後から起動・交代するので、数秒おきに見直して付け替える。
  - 対応の申告は HMD の `PropHmdSupportsAppThrottlingBool`。
- **描画解像度**: `steamvr` セクションの `supersampleScale` (float、1.0 = UI の 100%) と
  `supersampleManualOverride` (bool)。スケールを先に書いてから override を立てる。
- **効いたかを測る**: `VRCompositor().GetFrameTiming` (`Size` に `CompositorFrameTimingSize` を入れる) を
  数 ms おきに読み、`FrameIndex` の進みを数える。`ReprojectionFlags` の `0xF00` がスロットルのフレーム数。
  背景アプリ (`VRApplicationBackground`) からでも読める。
- SteamVR のローカル Web API (127.0.0.1:27062、UI が使う `/app/setsettings` など) は認証つき。使わない。
- **視線が取れているか**: `VRSystem().GetEyeTrackedFoveationCenter(&l, &r)` はアクションマニフェストなしで呼べ、
  アイトラッキングのある HMD (vrlink の Galaxy XR で確認) では true と NDC の座標を返す。
  まぶたの開き具合 (`VREyeTrackingData.EyeOpenness`、SDK 2.18.4〜) は `IVRInput` のアクション経由でしか取れない。

## バインディングを SDK 2.18.4 版に上げるとき

`openvr-go` の `e714e98` 以降。`IVROverlay_029` / `IVRChaperoneSetup_007` / `IVRInput_012` になる。
`mygo-ovrkit` はこの版を使っている (アプリの `go.mod` では `openvr-go` は indirect になる)。

- `vr.VREventFocusLeave` / `FocusEnter` は `vr.VREventMouseLeave` / `MouseEnter` に改名 (値は同じ)。
- `IVRChaperoneSetup.CommitWorkingCopy(file, saveSetupStandingUsingStanding bool)` と引数が増えた。
  プレイスペースを一時的に動かすだけなら `false` (ルームセットアップの基準点を上書きしない)。

## アプリとのつなぎ

- 設定は `opt.AddHook` で受けてミューテックスの中に写し、`atomic.Int64` の版数を上げる。ループは版数で気づく。
- ループから外へはコールバック (`Moved`, `Summon`)。呼ばれるのはオーバーレイの goroutine なので、
  受ける側が `mygo.RunOnMain` でメインスレッドに移る。
- 表示・非表示は共有状態 (`OverlayVisible`) に置き、GUI のスイッチとコントローラーの両方が同じ値を書く。
- ログは `logs.Named("vr")`。一度だけ聞くもの (tip の有無、予測時間) は聞いたときに記録する。

## テスト

SteamVR なしで試せるものに分けておく: 行列と当たり判定 (`pointAt`, `push`, `invert`)、マスク、
View (`ui.NewTester` でクリック)。セッションに触るコードはループの中に閉じ込め、判定は純粋な関数に出す。
