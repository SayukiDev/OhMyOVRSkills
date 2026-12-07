---
name: gpui-openvr
description: Rust で GPUI (gpui-pre / Longbridge GPUI Kit / gpui-kit-material) の UI を SteamVR (OpenVR) のオーバーレイに出すときの知識と部品。ディスプレイサーバーなしで GPUI を自前のループから回す Platform の実装、オフスクリーン描画と透過、gpui-pre-wgpu へのパッチ (透過 1 パス描画、DMA-buf の共有テクスチャへの直接描画) とその当て直し方、Vulkan 画像への渡し方と OpenVR への提出、レーザーポインターからの入力 (両手、ホバー、クリック、触覚、効果音)、内容に合わせたパネルの大きさ、View とアプリ状態のつなぎ、デスクトップのテーマ追従、ヘッドセットなしでの PNG 確認と計測。GPUI の UI を VR オーバーレイやウィンドウのないテクスチャに描くコード、`WgpuHeadlessRenderer` / `gpui_wgpu` / `VrPlatform` / `UiSurface` を扱うコードを書く・直すときに使う。
---

# gpui-openvr: GPUI の UI を SteamVR オーバーレイに出す

実際の Linux 向けオーバーレイアプリ (Rust、Vulkan で自前描画するホスト) で動いている作りを、どのアプリでも使えるようにまとめたもの。
UI の見た目と部品は gpui-md3 スキル、GPUI 自体は `gpui-*` スキルに従う。
接続・レーザー・座標・SteamVR の癖など、言語に依らない OpenVR の知識は mygo-openvr スキルと共通。

- `templates/ui/` — 動いているアプリの `src/ui/` そのまま (GPL-3.0-only のコード)。
  `platform.rs` 以外はホストの型 (`crate::state::AppState`、`crate::windowing`、`wgui::gfx` の Vulkan 層、
  `wlx_common` の設定など) を参照している。**自分のアプリの対応する型に置き換えて使う**
  - `platform.rs` — GPUI の `Platform` / `PlatformWindow` / ディスパッチャ。**ホストに依存しない**。そのままコピーできる
  - `mod.rs` — 起動 (`run`)、`with_app`、`pump`、`post` / `drain`、触覚と効果音の合図
  - `panel.rs` — `UiSurface` (窓 + テクスチャ + 入力) と `UiPanel` (オーバーレイのバックエンド)。**ホストの Vulkan 層に依存する**
  - `theme.rs` — 設定ポータルからデスクトップのダーク / ライトとアクセント色を読んで追従する
  - `snapshot.rs` — ヘッドセットなしで全パネルを PNG に出す・描き直し時間を測る
  - `kit.rs` — View 共通の小物 (`control` = ホバーで触覚 + ツールチップ、型スケールの適用)
- `templates/ui.frag` — フレームをオーバーレイ画像に描くフラグメントシェーダー
- `gpui-pre-wgpu-0.3.15.patch` と `patch.md` — レンダラへのパッチ。中身、当て方、更新のしかた、パッチなしの代替

API に迷ったら記憶で書かず、ソースを読む。`gpui-pre` は Zed の GPUI のスナップショットで、公開 API でも
ドキュメントにないものが多い (`Platform` トレイト一式がそう)。

```sh
ls ~/.cargo/registry/src/*/ | grep -E '^gpui-pre|^gpui-kit|^wgpu-(hal|core)?-?[0-9]'
```

実測と検証は 2026-12、gpui-pre 0.3.15 / gpui-kit 0.12.0 / gpui-kit-material 0.5.0 / wgpu 30.0.2 /
rustc 1.100、Linux、RTX 5090 (NVIDIA ドライバー)。**AMD / Intel では試していない**。

## 全体の形

```
main ─ ui::run(|| オーバーレイのループ)        GPUI はメインスレッド。ループは Platform::run の中で回る
         ループ 1 周: ui::pump()               メインスレッド待ちの GPUI タスクを流す
                      surface.tick(gfx)        GPUI に描かせる (汚れていなければ何もしない)
                      surface.draw(rdr, ..)    フレームをオーバーレイの画像に描く
                      SetOverlayTexture        OpenVR に渡す
```

GPUI には「ウィンドウなしで描く」正式な口がない。Linux のヘッドレスモード (`gpui_platform::headless()`) は
レイアウトだけして描画を捨て、スレッドも占有する。テスト用の `HeadlessAppContext` / `TestPlatform` は
時計が模擬で、フレームを外から回す API が公開されていない。そこで `Platform` を自前で実装する
(トレイトは公開されている)。描画だけは `gpui_wgpu::WgpuHeadlessRenderer` を借りる。

## 依存

```toml
# ワークスペースの Cargo.toml
[workspace]
exclude = ["vendor"]

[patch.crates-io]
gpui-pre-wgpu = { path = "vendor/gpui-pre-wgpu" }   # patch.md

# クレートの Cargo.toml
futures = "0.3"
gpui = { package = "gpui-pre", version = "0.3.15" }
gpui-kit = "0.12.0"
gpui-kit-material = "0.5"
gpui_wgpu = { package = "gpui-pre-wgpu", version = "0.3.15", features = ["test-support"] }
raw-window-handle = "0.6"
```

- **`test-support` は本番でも要る。** `WgpuHeadlessRenderer` はこの feature (か `bench-support`) がないと
  公開されない。`gpui/test-support` も一緒に有効になるが、本番の動作で困ったことは起きていない。
- `gpui` (`gpui-pre`) を直接依存に入れるのは、`Platform` まわりの型を `gpui_kit::*` 経由でなく名前で引くため。
  Kit と同じ版に揃える (`cargo tree -i gpui-pre` で 1 つだけになっていること)。
- 重くなる。移植した例では `Cargo.lock` のパッケージが 581 → 1058、リリースビルドのバイナリが strip 後で
  104MB になった (移植前の AppImage に入っていたバイナリは 30MB)。

## 起動とループ

`Application::run` はスレッドを返さない前提の API で、`self` を消費する。`VrPlatform` は
`Platform::run` の中で「GPUI の初期化 → ホストのループ」の順に呼ぶので、**ループが返るまでアプリが生きる**。

```rust
fn main() {
    ui::run(move || {
        overlay_loop();          // OpenVR のループ。中から ui::with_app / UiSurface を使う
    });
}

// ループの 1 周の頭で
ui::theme::sync(&config);        // 設定とデスクトップの変化を見る (比較 2 つと atomic 1 つ)
ui::pump();                      // GPUI のメインスレッド待ちタスク (タイマー、画像の読み込み完了など)
```

- `ui::run` の初期化は `gpui_kit::init` → `gpui_kit_material::init` → `theme::init` の順。
  アセットは `gpui_kit_material::icons::Assets::with(自前の AssetSource)` (rust-embed で埋め込んだもの)。
- GPUI のアプリは `AsyncApp` をスレッドローカルに持ち、`ui::with_app(|cx| ..)` で借りる。
  **View の中、`on_tick` / `on_notify` の中、GPUI のコールバックの中から呼ぶと二重借用で panic する。**
  パネルを開く・捨てる、`UiPanel::update` も同じ。そういう場所からは `ui::post` する。
- `UiSurface` の `Drop` は窓を閉じるために GPUI を借りる。`ui::run` を抜けたあとに落ちても平気なように
  `try_with_app` を使っているが、パネルを持つものはループの中で捨てるのが筋。

## Platform (`platform.rs`)

- **ディスパッチャ**: メインスレッド行きのタスクは mpsc のキューに溜め、`drain_main()` (1 回 4096 個まで) で流す。
  バックグラウンドは 2〜4 本のワーカースレッド、`dispatch_after` はタイマースレッド (ヒープ)。時計は実時間。
- **窓**: `VrWindow` は `PlatformWindow` を実装するだけの殻で、ホストは `WindowCtl` (同じ状態への別ハンドル) を使う。
  `cx.open_window` の直前に `set_next_window_scale(scale)`、直後に `window_ctl(handle)` で取る。
  窓ごとに `WgpuHeadlessRenderer` とアトラスを持つ (wgpu のデバイスはプロセスで 1 つを共有)。
- 窓は `is_active() = true`、`visibility() = Visible` を返す。GPUI はフレーム要求の処理で、アクティブでない窓の
  描画を間引く (`gpui-pre` の `window.rs`、`on_request_frame` に渡すクロージャ)。
  サブピクセル描画は切る (`is_subpixel_rendering_supported() = false`)。テクスチャは VR で拡大・回転される。
- 文字は `CosmicTextSystem::new("Noto Sans")` (システムのフォント + 代替)。gpui-kit-material は Roboto を
  要求し、入っていないと警告を出して代替フォントで描く。

| `WindowCtl` | すること |
| --- | --- |
| `tick() -> bool` | GPUI のフレーム要求コールバックを呼ぶ。汚れているか next-frame の予約があるときだけ描かれる。描いたら true |
| `serial()` | 描くたびに増える。前回と同じならアップロードしない |
| `input(PlatformInput) -> bool` | 入力を流す。**戻り値 (処理されたか) は当てにならない**: Material のボタンを押しても false が多い |
| `set_hovered(bool)` / `resize(size)` | ホバー状態、論理サイズの変更 (GPUI のコールバックを呼ぶ) |
| `with_frame(f)` / `alpha_at(pos)` | 読み戻したフレーム、ある位置の不透明度 |
| `can_share_with(vendor, device)` / `set_target(fd, ..)` / `clear_target()` / `frame_in_target()` | 共有テクスチャ (下) |
| `device_extent()` | 今描くとできるフレームの大きさ (デバイスピクセル) |

`pointer_over_control()`: GPUI が最後の描画で手の形のカーソルを要求したか。GPUI が「ポインターの下に
クリックできるものがある」ことを Platform に伝える唯一の経路で、効果音と触覚の判定に使う (下)。

## 窓を開く

```rust
cx.open_window(
    WindowOptions {
        window_bounds: Some(WindowBounds::Windowed(bounds)),
        window_background: WindowBackgroundAppearance::Transparent,
        titlebar: None,
        ..Default::default()
    },
    |window, cx| {
        let root = cx.new(|_| PanelRoot { content, sizing, measured });
        // Kit の Root はテーマの背景色で窓全体を塗る。透明で上書きしないと角の外まで不透明になる
        cx.new(|cx| gpui_kit::base::Root::new(root, window, cx).bg(gpui::transparent_black()))
    },
)
```

`gpui_kit::open_window` は Root を中で作るので、背景を渡せない。`cx.open_window` で Root を自分で作る。

### 大きさ (`Sizing`)

- **描画倍率**: 既定 1.5 (`DEFAULT_SCALE`)。View は Material の dp (`rem(px)`) で組み、1.5 倍で描く。
  論理 px とメートルの対応はアプリで決める (`kit::DP_TO_METERS`。テンプレートは移植前の UI の 1.25 px 相当)。
- **`Fixed([w, h])`**: View のルートが `size_full()` で埋める。ダッシュボード (1280×720)、重ね描きのパネル。
- **`Fit { max }`**: 内容の大きさに窓を合わせる。GPUI の窓は自動では縮まないので、
  1. 窓を 32×32 で開く (最初のフレームは測るためだけに描くので小さく)
  2. ルートに `absolute` で `max` の大きさの箱を置き、中身を `flex_none` で入れる (窓の大きさに引きずられない)
  3. 箱の `on_children_prepainted` で中身の右下端を記録する
  4. `tick` のあと、記録と窓の大きさが違えば `resize` → `refresh` → もう一度 `tick`
- ツールチップやメニューは窓の外に出られない (切れる)。内容の周りに余白を取る (`kit::TOOLTIP_MARGIN` = 24)。

## フレームを GPU に渡す

フレームは **RGBA8、sRGB エンコード、アルファ乗算済み、上の行が先頭**。経路は 2 つで、`UiSurface` が選ぶ。

| 経路 | 条件 | 描き直し 1 回 (1920×1080) |
| --- | --- | --- |
| 共有テクスチャ | パッチあり、両デバイスが同じ GPU、DMA-buf が使える | 0.7〜1.0 ms |
| 読み戻し + アップロード | パッチあり | 4.4〜4.8 ms |
| 2 パス + 読み戻し (パッチなし、`patch.md`) | 常に可 | 9 ms + アップロード |

小さいパネル: ウォッチ (576×426) 0.42 / 1.42 / 1.21 ms、キーボード (1680×567) 1.23 / 5.35 / 5.56 ms
(3 つ目はアップロードを含まない)。dev ビルド (`opt-level = 1`)、GPU の完了待ち込み。変化がない間はどれも 0。

### 共有テクスチャ

ホストの Vulkan デバイスが画像を DMA-buf として書き出し、GPUI のデバイス (wgpu) が取り込んで直接描く。
読み戻しもアップロードもない。`UiSurface::prepare_shared` / `share_image` の順序:

1. **同じ GPU か確かめる**: PCI の vendor / device ID が一致、GPUI のターゲット形式が `Rgba8Unorm`、
   wgpu のデバイスに `VULKAN_EXTERNAL_MEMORY_DMA_BUF` がある (`WindowCtl::can_share_with`)。
2. ホスト側で `R8G8B8A8_UNORM`、窓のデバイスピクセルと同じ大きさの画像を、DRM 修飾子つきで書き出す。
   修飾子はホストが取り込める `Abgr8888` のものから順に試す (8 個まで)。
3. **書き出した直後に一度だけ `ShaderReadOnly` へレイアウト遷移する。** あとで `UNDEFINED` から遷移すると、
   GPUI が描いた中身を捨ててよいことになる。
4. fd を複製して `WindowCtl::set_target` に渡す (wgpu-hal の `texture_from_dmabuf_fd`)。失敗したら次の修飾子。
5. 新しい画像を渡したら `refresh` する (次のフレームをその画像に描き直させる)。
6. どこかで失敗したらその `UiSurface` は以後ずっと読み戻しに落とす (`Sharing::Off`)。

- 描画は `render_scene_to_view` が **GPU の完了まで待ってから返る**。ホストが読むのはその後なので同期は要らない。
  ホスト側も、次に GPUI が描く前に自分のサブミットを待ち終えていること (テンプレートのホストは毎周 `futures.wait()`)。
- 窓の大きさが変わった周は、そのフレームだけ読み戻しになり、次の周に新しい画像ができて共有に戻る。
- 検証: 共有した 30 枚を、ホスト側で別の DMA-buf 画像にコピーして wgpu 経由で読み直し、読み戻しの結果と
  全ピクセル一致 (`OVERLAY_UI_SHARE_CHECK`)。**5090 の同一 GPU 同士でしか見ていない。**
- `OVERLAY_UI_NO_SHARED_TEXTURES=1` で切れる。GPU を選ぶのは `ZED_DEVICE_ID=<PCI デバイス ID の 16 進>` (未使用。
  内蔵 GPU に逃がすと共有が使えず読み戻しになるので、VR の負荷を減らす目的ではたぶん逆効果)。

### ヒットテスト (`alpha_at`)

「ポインターが何か描かれた場所の上か」は、フレームのアルファで決める (> 8/255)。透明な余白はレーザーを通す。
共有テクスチャのフレームは CPU にないので、描くたびに `copy_texture_to_buffer` → `map_async` を**待たずに**
投げ、次の `tick` の頭で `device.poll(Poll)` して届いていたら差し替える (`AlphaMask`)。1〜2 フレーム遅れる。
最初のマスクが届くまでは不透明 (255) として扱う。

### オーバーレイの画像に描く (`ui.frag`)

フレームのテクスチャを、頂点 4 つの四角で `R8G8B8A8_SRGB` のオーバーレイ画像に描く。

- シェーダーが **アルファ乗算を解いて (rgb / a) から sRGB をデコード**し、線形色 + ストレートアルファを出す。
  乗算は sRGB エンコードした値に対して行われているので、デコードより先に解く。
  テクスチャは UNORM として読む (SRGB 形式で読むと、解く前にデコードされてしまう)。
- **OpenVR のオーバーレイはストレートアルファ** が既定。乗算済みで渡すなら `VROverlayFlags_IsPremultiplied`
  (`openvr.h`: "If this is set, alpha composition assumes the texture is pre-multiplied")。
- 単独のパネルはブレンドなし (置き換え)。他のオーバーレイの絵の上に重ねるときは
  `SrcAlpha / OneMinusSrcAlpha` (アルファは max) のパイプライン (`draw(.., blend = true)`)。
- サンプラーは線形補間。乗算済みのまま補間してから解くので、縁に色がにじまない。

## OpenVR に渡す (Vulkan)

例は `ovr_overlay` クレート (`SetOverlayTexture` + `TextureType_Vulkan`、`ColorSpace_Auto`)。

- Vulkan のインスタンス / デバイスを作る前に、コンポジターに必要な拡張を聞く
  (`GetVulkanInstanceExtensionsRequired` / `GetVulkanDeviceExtensionsRequired(physical_device)`)。
- `VRVulkanTextureData_t` に画像・デバイス・物理デバイス・インスタンス・キュー・キューファミリー・
  幅・高さ・形式・サンプル数 1 を入れる。例では画像を `TRANSFER_SRC` のレイアウトにしてから渡している。
- 画像の一部だけ使うときは `SetOverlayTextureBounds` (uMax / vMax)。
- SteamVR 2.19.6 (Linux) で vrcompositor が落ちるのを避ける工夫 (ホストのオーバーレイ管理側でやる):
  - **オーバーレイを破棄しない。** `DestroyOverlay` は共有画像をすぐ解放させ、そこで落ちる。
    隠して取っておき、次に作るオーバーレイに使い回す。古い絵が見えないよう、最初のフレームが入るまで表示しない。
  - **提出する画像の大きさを変えない。** 256px 刻みで確保して縮めず、使う範囲はテクスチャ境界で指定する。
  - 提出に失敗したら 1 秒待ってから再試行する (死んだコンポジターに毎フレーム確保させない)。

## 入力 (`UiSurface`)

レーザーの当たった位置は UV (左上が 0,0) で来る。`uv × 論理サイズ` が GPUI の座標。

- **手は 2 本、GPUI のポインターは 1 つ。** 両方の手の移動をそのまま流すと、ポインターが毎フレーム行き来して
  ホバーの見た目が切り替わり続け、毎フレーム描き直しになる。先に乗った手がポインターを持ち (`owner`)、
  その手が離れるか、もう片方がクリックしたら持ち主が替わる。持ち主でない手の移動は GPUI に流さない
  (アルファの判定だけ返す)。
- **離れるとき**: `MouseExited` だけでは GPUI のポインター位置が更新されず、ホバーとツールチップが残る。
  先に `MouseMove` で (-1, -1) へ動かしてから `MouseExited`、`set_hovered(false)`。
- **クリック**: 押す手の位置へ `MouseMove` → `MouseDown` / `MouseUp` (`click_count: 1`)。
  パネルの外で離したら、そのあと離脱の処理をする。左 / 右 / 中ボタンはレーザーのモードから決める。
- **スクロール**: `PlatformInput::Scroll(ScrollEvent { delta: ScrollDelta::Pixels(..), .. })`。
  `ScrollWheelEvent` は改名された旧名。
- **触覚と効果音**: 「クリックできる部品に乗った」は `pointer_over_control()` が false → true になった瞬間
  (描画のあとに分かるので 1 フレーム遅れる)。押下音は `MouseDown` のとき `handled || pointer_over_control()`
  なら鳴らし、鳴らした押下に対してだけリリース音を鳴らす。パネルの空白では鳴らない。
  隣り合う部品を隙間なく渡ると false を挟まないので、部品ごとに鳴らしたいものは `kit::control` で包む
  (`on_hover` で合図)。合図はスレッドローカルの旗で、入力を流した直後にバックエンドが読む。
- 文字入力は通していない。VR キーボードはデスクトップへ打つので、オフスクリーンの窓には届かない。
  テキスト欄を置くなら `KeyDown` / `KeyUp` と `PlatformInputHandler` への経路を足す必要がある。
- キーが 100 個あるような面は GPUI のポインターを使わない手もある。例のキーボードは、キーを
  ID もリスナーもない `div` で描き、バックエンドが座標から当たったキーを求めて View の状態 (手ごとの
  ホバー、押下) を直接書き換える。両手が別々に光り、同時に押せる。

## View とアプリ状態

View はアプリ状態を見ない。GPUI の借用中にホストの可変状態へ触る経路を作らないため。

```rust
// View: 表示するものの写しを持つ素の構造体
pub struct WatchView { pub clock: WatchClock, pub edit_mode: bool, /* .. */ }

// View のハンドラ: やってほしいことを積む。入力を流した直後に ui::drain(app) で走る
.on_click(|_, _, _| ui::post(|app| app.tasks.enqueue(task)))

// バックエンド: 毎フレームの前に、変わったときだけ書き換えて notify
panel.on_tick = Some(Box::new(|view, cx, app| {
    let clock = clock(app);
    if view.clock != clock { view.clock = clock; cx.notify(); }
}));
```

- **`cx.notify()` は見た目が変わったときだけ。** notify されない View は描かれず、描かれないパネルは
  GPU も CPU も使わない。時計のように毎フレーム比べるものは、比べる頻度も落とす (100ms ごと)。
- `UiPanel` はバックエンドの定型 (tick → drain → 描画、入力の転送、`on_tick` / `on_notify` /
  `on_lifetime_update`)。隠れているオーバーレイは tick されないので、`resume` で `refresh` する。
- **重ね描き**は `UiSurface` を直接持つ。編集モードのパネルや窓のタイトルバーのように、別のバックエンドが
  描いた絵の上に `draw(app, rdr, rect, true)` で載せる。入力を流したら自分で `ui::drain(app)` と
  `ui::take_haptic()` を呼ぶ。
- 重い問い合わせ (pactl など) は View が `cx.background_spawn` で走らせ、`cx.spawn` で結果を反映する。
  自前のディスパッチャの上でそのまま動く。

## テーマ (`theme.rs`)

- 設定は 2 つ: モード (デスクトップに合わせる / ダーク / ライト) と、アクセント (デスクトップの色 /
  Material の参照テーマ名)。デスクトップが何も返さなければダークの Baseline。
- デスクトップの値は `org.freedesktop.portal.Settings` の `org.freedesktop.appearance`:
  `color-scheme` (1 = ダーク、2 = ライト) と `accent-color` ((ddd)、範囲外の値は「なし」)。
  値はバリアントが入れ子で来るので剥がす。`ReadOne` がない古いポータルは `Read`。
- **ポーリングしない。** 専用スレッドが `SettingChanged` シグナルを待ち、変わったら atomic の旗を立てる。
  ループは毎周その旗と設定値 2 つを比べ、変わったときだけ `theme::init_component_theme` +
  `cx.refresh_windows()`。
- アクセント色からの配色は `SeedScheme::new(0xRRGGBB).variant(Variant::TonalSpot).dark(dark).scheme()`。

## ヘッドセットなしで確かめる (`snapshot.rs`)

SteamVR がなくても、View にサンプルの状態を入れて PNG に出せる。見た目の確認はこれでやる。

```sh
OVERLAY_UI_SNAPSHOT=<dir> <app>                     # 全パネルを PNG に
OVERLAY_UI_SNAPSHOT_TRANSLUCENT=1 ...               # 半透明モードで
OVERLAY_UI_BENCH=1 ...                              # 描き直し時間も測る (VR なしの Vulkan デバイスを作る)
OVERLAY_UI_BENCH=1 OVERLAY_UI_SHARE_CHECK=1 ...     # 共有テクスチャの中身を読み直して <name>.shared.png に
```

環境変数の名前はテンプレートの仮のもの。アプリの名前に合わせて変えてよい (`main` で `OVERLAY_UI_SNAPSHOT` を見て
`snapshot::write_all` を呼ぶのはホスト側)。

- View ごとに `snapshot(dir)` を持ち、`Shot::open(sizing, build)` → `shot.save(dir, "name")`。
  `shot.surface.hover / button / scroll` でクリックして、開いたメニューやタブの先も撮れる。
- **撮る状態を実際の設定に合わせる。** 不透明モードだけ撮っていて、半透明モードの崩れを見落とした。
  ダーク / ライト、言語も同じ。スナップショットはこのマシンのデスクトップ設定とロケールに従う。
- メニューを開くクリックの直後は、数フレーム回してから次のクリックをする (同じフレームではまだ配置されていない)。
- PNG はストレートアルファに直して保存している。合成して見るときは背景色を敷く。

## GPUI / Kit で踏んだこと

- `Fit` のパネルで、flex の行に直接置いたテキストは折り返さない。`min_w_0` の箱か列で包む。
- `overflow_hidden` は四角く切る。`rounded` には従わない。角丸のパネルの上に出すダイアログやシートは、
  角にかからない内側の矩形に収める。
- Material のボタンはポインターを遮る。外側の `div` に付けた `on_mouse_down` は発火しない。
  右クリックを拾うなら、透明な `absolute` の `div` を手前に置く。
- `NavigationRail::container` は役割 (不透明色) しか取れない。半透明のパネルに置くと濃い帯になり、
  角丸も塗りつぶす。`Scope` でその役割だけアルファ 0 に差し替える:
  `Scope::new(id).scheme(theme::scheme().with_role(ROLE, clear)).child(rail)` (レールが他で使わない役割を選ぶ)。
- `SliderState::set_value` は `&mut Window` が要る。外から値を入れるときは `render` の頭で入れるか、
  スライダーの Entity を作り直す。ドラッグ中 (最後に触ってから 1 秒) は外からの値で上書きしない。
- `MaterialMenuItem` の補足文は 1 行で切られる。説明つきの選択肢はラジオのリストにする。
- 翻訳文に入っている手動の改行はそのまま出る。幅があっても短く折り返される。
- `cargo fmt -p <crate> -- <files>` はクレート全体を整形する。ファイルを限るなら `rustfmt --edition 2024 <files>`。

## 確かめていないこと

- 元のアプリはユーザーの手元で起動して使われている (効果音の欠けと設定画面の崩れの指摘はそこから出た) が、
  共有テクスチャの経路が実機で選ばれているか、VR アプリのフレームタイムへの影響は測っていない。
  数字はすべてヘッドセットなしの計測。両手での操作、重ね描き、リサイズのドラッグも検証の記録はない。
- AMD / Intel の GPU、GPU が 2 つあって wgpu とホストが別々を選ぶ場合の挙動 (読み戻しに落ちるはず)。
- デスクトップの色を動作中に変えたときの追従 (起動時の読み取りは確認済み)。
- 共有画像のレイアウト: 2 つのデバイスが同じメモリを別の `VkImage` として持つ。NVIDIA では問題なく読めるが、
  Vulkan の仕様上の保証を突き詰めてはいない (画面キャプチャの DMA-buf 取り込みと同じ前提)。
