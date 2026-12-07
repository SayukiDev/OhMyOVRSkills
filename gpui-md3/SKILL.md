---
name: gpui-md3
description: gpui-kit-material (github.com/mizorewww/gpui-kit-material) で GPUI + Longbridge GPUI Kit のアプリに Material Design 3 / M3 Expressive の UI を作るときの知識。Cargo の依存と feature、起動時の初期化、テーマ (20 の参照テーマ / seed color からの動的配色 / ダーク / コントラスト / 文字倍率) と切り替えアニメーション、ColorRole での塗り、型スケール・角丸・elevation・state layer のトークン、モーション、Material Symbols のアイコン、ボタン・チップ・テキストフィールド・メニュー・ダイアログ・シート・ナビゲーション・ピッカーなど 50 以上のコンポーネントの書き方。Rust で `gpui_kit_material` / `gpui-kit-material` を使うコードを書く・直すとき、GPUI で「MD3」「Material You」「Material 3 Expressive」の UI を作るときに使う。
---

# gpui-md3: gpui-kit-material (Material 3 / M3 Expressive for GPUI)

[gpui-kit-material](https://github.com/mizorewww/gpui-kit-material) は、GPUI と
[Longbridge GPUI Kit](https://github.com/longbridge/gpui-kit) の上に載る Material 3 の層。
Kit が挙動 (入力、フォーカス、キーボード操作、アクセシビリティ、オーバーレイ、ウィンドウ) を持ち、
このクレートが Material の見た目とモーションを持つ。macOS / Linux / Windows と WASM で動く。

この文書は commit `898ae35` (2026-12-01、v0.5.0) の内容。**プレリリース**で、安定とされた
コンポーネントはまだなく、API は変わりうる。

- `components.md` — コンポーネントごとの使用例 (rustdoc から抜粋)。部品を書く前に該当箇所を読む。
- GPUI 自体の書き方 (Entity、Render、スタイル、アクション、非同期) は `gpui-*` スキルを見る。

API に迷ったら記憶で書かず、手元のソースを読む。

```sh
# 依存を解決したあとのソースの場所
cargo metadata --format-version 1 | jq -r '.packages[] | select(.name=="gpui-kit-material") | .manifest_path'
```

- rustdoc: <https://docs.rs/gpui-kit-material>
- Gallery (全コンポーネントを設定パネル付きで試せる。各ページの Code カードがそのまま写せる): <https://material.mizore.blog/gallery/>
- Gallery のソース: リポジトリの `crates/gallery/src/pages/` と `playgrounds/`
- 設計: `docs/ARCHITECTURE.md`、コンポーネントごとの実装状況: `docs/COVERAGE.md`

## クレート

| クレート | 中身 |
| --- | --- |
| `gpui-kit-material` | テーマ、トークン、モーション、アイコン、コンポーネント |
| `gpui-kit-material-color` | 色の役割、テーマ、動的配色。GPUI に依存しない。`gpui_kit_material::color` として再公開 |
| `gpui-material-symbols` | Material Symbols (Google の全アイコン)。`gpui_kit_material::icons` から使う |

## 依存

Rust は **1.100 以上**。`gpui-kit` はこのクレートが依存しているのと同じリリースを使う
(Kit、Base、GPUI、Symbols が 1 つの実装に解決されるようにするため)。`[patch]` は要らない。

```toml
[dependencies]
gpui-kit = "0.12.0"
gpui-kit-material = "0.5"
```

使う分だけコンパイルするなら、既定を切って feature を並べる。グループは必要な他グループを自分で引く。

```toml
gpui-kit-material = { version = "0.5", default-features = false, features = ["buttons", "selection", "embedded-symbols"] }
```

| feature | 中身 |
| --- | --- |
| `buttons` | `MaterialButton`, `IconButton`, `ButtonGroup`, `ConnectedButtonGroup`, `SplitButton`, `Fab`, `ExtendedFab`, `FabMenu` |
| `progress` | `LinearProgress`, `CircularProgress`, `Stepper` |
| `loading` | `LoadingIndicator`, `PullToRefresh` |
| `feedback` | `Badge`, `Snackbar`, `MaterialTooltip`, `MaterialCard`, `drop_target`, ステータスチップ、`notice_banner` |
| `selection` | `MaterialCheckbox`, `MaterialRadio`, `MaterialSwitch`, チップ, `ChipSet`, `MaterialSlider`, タイル (`TileGroup`), `ChoiceTile` |
| `inputs` | `TextField`, `SearchField`, `SearchView` |
| `menus` | `MaterialMenu`, `MenuPopup`, `MaterialContextMenu`。`inputs` もあれば `ExposedDropdown` |
| `pickers` | `DatePicker`, `TimePicker` (日付型は `jiff`) |
| `dialogs` | `MaterialDialog`, `MaterialBottomSheet`, `MaterialSideSheet` |
| `containment` | `Avatar`, `MaterialCarousel`, `MaterialDivider`, `ListItem` |
| `navigation` | `NavigationBar`, `NavigationRail`, `NavigationDrawer`, `NavigationSuite`, `MaterialTabs`, `TopAppBar`, `BottomAppBar`, `Toolbar` |
| `adaptive` | `WindowSizeClass`, `PaneScaffold`, `FeedLayout` |
| `window-chrome` | `TitleBar`, `CaptionButtons` |
| `shapes` | `MaterialShape`, `Morph` |
| `dynamic-color` | `color::dynamic` (HCT、seed からの配色) |
| `gpui-fast` | Kit の GPUI Fast バックエンド。既定は切。切のときは上流 GPUI (`gpui-pre`) |
| `embedded-symbols` | Material Symbols のフォントと SVG をバイナリに埋め込む |
| `serde` | テーマ設定をシリアライズできるようにする |

`default` は `full` (全グループ) + `serde` + `embedded-symbols`。テーマ、トークン、モーション、アイコン、
`Scope`、フォーカスリング、リップル、テキストの補助は feature に関係なく常にある。

WASM: 公開版の Kit 0.12.0 は Web をマルチスレッドでビルドする (`web-threads`)。Kit の WebAssembly ガイドが
指定する nightly が要る。

## 起動

`gpui_kit::init` → `gpui_kit_material::init` → `theme::init_component_theme` の順に、ウィンドウを開く前に呼ぶ。
ウィンドウは `gpui_kit::open_window` で開く (Kit が Root を用意する)。アイコンのために `icons::Assets` を登録する。

```rust
use gpui_kit::{prelude::*, *};
use gpui_kit_material::color::themes::{Contrast, ThemeId, ThemeMode};
use gpui_kit_material::{icons::Assets, prelude::*, theme};

struct Settings {
    wifi: bool,
}

impl Render for Settings {
    fn render(&mut self, _: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        div()
            .p(rem(24.))
            .bg(color(ColorRole::SURFACE))
            .child(
                MaterialSwitch::new("wifi", "Wi-Fi")
                    .show_label(true)
                    .checked(self.wifi)
                    .on_change(cx.listener(|this, on: &bool, _, cx| {
                        this.wifi = *on;
                        cx.notify();
                    })),
            )
    }
}

fn main() {
    gpui_kit::application()
        .with_assets(Assets::new()) // 自前のアセットもあるなら Assets::with(fallback)
        .run(|cx| {
            gpui_kit::init(cx);
            gpui_kit_material::init(cx);
            let scheme = ThemeId::Baseline.scheme(ThemeMode::Light, Contrast::Standard);
            theme::init_component_theme(scheme, 1.0, cx); // 第 2 引数は文字倍率 (1.0〜2.0)
            gpui_kit::open_window(WindowOptions::default(), cx, |_, cx| {
                cx.new(|_| Settings { wifi: true })
            })
            .unwrap();
        });
}
```

`gpui_kit_material::prelude::*` で入るもの: `ThemeId` / `ThemeMode` / `Contrast`、`ColorRole`、`Scope`、
全コンポーネント、`theme::color`、`tokens::{layout, shape, typography}` の中身 (`rem` を含む)。
`gpui_kit_material::color` は色の**モジュール**で、関数の `color(role)` は prelude か `theme::color`。

## 色

色は必ず役割で塗る。値を保存しない。テーマ・ダーク・コントラストの切り替えにそのまま付いてくる。

```rust
div().bg(color(ColorRole::SURFACE_CONTAINER)).text_color(color(ColorRole::ON_SURFACE))
```

- `ColorRole` の定数は `PRIMARY` / `ON_PRIMARY` / `PRIMARY_CONTAINER` / `ON_PRIMARY_CONTAINER`
  (`SECONDARY`、`TERTIARY`、`ERROR` も同じ並び)、`SURFACE` / `SURFACE_DIM` / `SURFACE_BRIGHT` /
  `SURFACE_CONTAINER_LOWEST`〜`SURFACE_CONTAINER_HIGHEST` / `ON_SURFACE` / `ON_SURFACE_VARIANT`、
  `OUTLINE` / `OUTLINE_VARIANT`、`INVERSE_*`、`*_FIXED` / `*_FIXED_DIM`、`SCRIM`、`SHADOW`。
  M3 にない `SUCCESS` / `WARNING` / `INFO` (と `ON_*`) もある。
- `theme::color(role) -> Rgba` はスレッドローカルを読む素の関数で、`cx` が要らない。
- `theme::scheme()` で今の `Scheme` 全体、`theme::is_dark()`、`theme::system_dark(cx)` (OS がダークか)。
- `theme::blend(from, to, t)` で 2 色の補間。

### スキームを作る

```rust
// 20 の参照テーマ: Baseline, Ocean, Forest, Sunset, Vibrant, Monochrome, ... (color::themes::ALL)
let scheme = ThemeId::Ocean.scheme(ThemeMode::Dark, Contrast::High); // Contrast: Standard / Medium / High

// seed color から (feature "dynamic-color")
use gpui_kit_material::color::dynamic::{SeedScheme, Variant};
let scheme = SeedScheme::new(0x6750a4)   // 0xRRGGBB。SeedScheme::parse_hex("#6750a4") もある
    .variant(Variant::TonalSpot)         // Monochrome / Neutral / TonalSpot / Vibrant / Expressive / Fidelity ...
    .dark(true)
    .contrast(0.)                        // -1 最小、0 標準、0.5 中、1 高
    .scheme();

// 一部の役割だけ差し替える
let scheme = scheme.with_role(ColorRole::PRIMARY, Color::hex(0x65558f));
```

ほかに `Scheme::from_palette(PaletteId::Nord)` など 10 の組み込みパレット (Paper、Ink、Nord、Tokyo Night、
Catppuccin 各種) がある。

### テーマを切り替える

`theme::advance_component_theme(scheme, scale, window, cx)` を呼ぶと、今の塗りから目標へアニメーションする。
戻り値が `true` の間はまだ動いているので、次のフレームでもう一度呼ぶ。

- **`render` の中から呼ばない。** 入力イベントのハンドラと next-frame コールバックから呼ぶ。
- この関数は自分ではフレームを予約しない。予約は呼び出し側の仕事で、保留中のコールバックは 1 つだけにする。
- 色か倍率が変わると `window.refresh()` まで行うので、ビューを `cx.notify()` する必要はない。

```rust
fn prepare_theme(&mut self, window: &mut Window, cx: &mut Context<Self>) {
    gpui_kit_material::motion::set_motion_scheme(self.motion_scheme);
    let running = theme::advance_component_theme(self.target_scheme(), self.text_scale, window, cx);
    if running && !self.theme_frame_pending {
        self.theme_frame_pending = true;
        let view = cx.weak_entity();
        window.on_next_frame(move |window, cx| {
            let _ = view.update(cx, |this, cx| {
                this.theme_frame_pending = false;
                this.prepare_theme(window, cx);
            });
        });
    }
}
```

`theme::apply` / `apply_palette` / `apply_scale` は非推奨 (Kit 側のテーマが古いまま残る)。
`theme::apply_scheme` は Kit のコンポーネントを使わない Base だけの描画用。

### 一部だけ別のスキームで塗る

```rust
let card = Scope::new("dark-card")
    .scheme(ThemeId::Baseline.scheme(ThemeMode::Dark, Contrast::Standard))
    .child(div().bg(color(ColorRole::SURFACE)).child("Hello"));
```

- `Scope` の中では `theme::color` / `scheme` / `is_dark` がそのスキームで答える。
- Material のコンポーネントは描画時に色を決めるので `.child(...)` に渡してよい。自分で色を計算した要素は
  スコープに入る前の色を持ってしまうので、`Scope::child_with(|window, cx| ...)` の中で組み立てる。
- Kit のコントロール (`cx.theme()` を読むもの)、Kit の Root のオーバーレイ、スクロールバーはスコープに
  従わず、アプリ全体のテーマで塗られる。Material のダイアログ・シート・メニュー・ツールチップは従う。

## トークン

- **rem は文字に付いてくる。** 100% で 14px = 1rem。文字と同じ物差しで測る寸法 (余白、コントロールの高さ) は
  `rem(px)` で書く (`tokens::typography::rem`、prelude にある)。プラットフォームの寸法 (キャプションボタン、
  1px の線、タイルの隙間) は `px` のまま。
- 型スケール: `TypeRole::{DisplayLarge..LabelSmall}` の 15 種。`TypeRole::BodyLarge.scale()` が `TypeScale`
  (`font_family`、`font_size`、`line_height`、`font_weight`、`letter_spacing`) を返す。`.emphasized()` もある。
  `letter_spacing` は記録だけで、GPUI が対応していないので描画には使われない。
- 角丸 (`tokens::shape`): `RADIUS_EXTRA_SMALL` 4 / `RADIUS_SMALL` 8 / `RADIUS_MEDIUM` 12 / `RADIUS_LARGE` 16 /
  `RADIUS_LARGE_INCREASED` 20 / `RADIUS_EXTRA_LARGE` 28 / `RADIUS_EXTRA_LARGE_INCREASED` 32 /
  `RADIUS_EXTRA_EXTRA_LARGE` 48 / `RADIUS_FULL`。用途別に `RADIUS_CARD`、`FIELD_RADIUS`、`MENU_RADIUS`。
- elevation (`tokens::elevation`): `level(n)` (0〜5) が `Vec<BoxShadow>` を返す。`level1()`〜`level5()` もある。
- state layer (`tokens::state`): `HOVER` 0.08、`FOCUS` 0.10、`PRESS` 0.10、`DRAG` 0.16、
  `DISABLED_CONTAINER` 0.10、`DISABLED_CONTENT` 0.38。`state::hovered(container, content)`、
  `pressed(..)`、`disabled(color)`、`layer(container, content, opacity)`。
- レイアウト (`tokens::layout`): `CONTROL_HEIGHT` (40)、`ICON_SLOT` (20)、`ICON_GAP` (8)、`COMPACT_WINDOW` (960)、
  `is_compact(window)`、`app_bar_height(window)`。

## モーション

- `motion::set_motion_scheme(MotionScheme::Expressive | Standard)`。既定は Expressive。
- トークンは `MotionToken::{Fast,Default,Slow}{Spatial,Effects}`。`motion::curve(token)` が今のスキームでの
  `MotionCurve` (`.duration()`、`.ease()`) を返す。Spatial は位置や形、Effects は色や不透明度に使う。
- 入場: `motion::enter(id, view)` (フェード)、`state_enter(id, view)` (8px 上がりながら)、
  `page_enter(id, view)` (12px、ページや設定カテゴリの切り替え)。`id` はフレームや進行度ではなく、
  **論理的な状態**ごとに付ける。
- 追従する値: `motion::value(id, target, window, cx) -> f32` (DefaultSpatial)、
  `selection_value(..)` (FastSpatial)。目標が途中で変わると今の位置から向かい直す。
- `motion::disclosure(id, open, content)` で開閉する内容。
- OS の「視差効果を減らす」はコンポーネントが自分で見る (`cx.reduce_motion()`)。

## アイコン

```rust
use gpui_kit_material::icons::{Icon, IconName, Symbol};

IconButton::new("settings", Symbol::SETTINGS, "Settings")   // コンポーネントは Symbol をそのまま取る
Symbol::FAVORITE.icon().filled(true)                        // 軸 (FILL など) を変えた SymbolIcon
Symbol::SEARCH.icon().component().size(rem(20.))            // Kit の Icon として (メニュー項目や検索欄の leading)
IconName::Check.icon().size(rem(20.)).color(color(ColorRole::PRIMARY)) // よく使う 10 個の別名
```

- `Symbol::NAME` は Google のアイコン名を大文字にしたもの (`arrow_back` → `Symbol::ARROW_BACK`)。
- `Icon` の既定の大きさは 20px。`.size()`、`.color()`、`.rotate(radians)`。
- `gpui_kit_material::init` が Kit の既定アイコン (Lucide) 103 個を Material Symbols に置き換える。
  Lucide を別に足さない。
- `embedded-symbols` を切った場合は、描画の前にアセットを自分で供給する。

## コンポーネントの決まり

- **ビルダー**: `Type::new(id, ...)` に `self` を返すセッターを続ける。`on_*` のコールバックは
  最後の 2 引数が `(&mut Window, &mut App)`。
- **controlled**: 値は呼び出し側のビューが持つ。コンポーネントは変更を知らせるだけで、値を保存しない。
  `on_change` で受け取って自分の状態を書き換え、`cx.notify()` する。そうしないと見た目が変わらない。
- **文字列は呼び出し側が渡す。** コンポーネントは文言を持たない。アクセシビリティに要るラベルは
  `new` の必須引数になっている (`IconButton::new(id, symbol, "Settings")`、
  `MaterialSwitch::new(id, "Wi-Fi")`)。見えるラベルにするには `.show_label(true)` などを付ける。
- **開閉も呼び出し側**: メニュー、ダイアログ、シート、ドロワー、スナックバーは `.open(bool)` /
  `.modal(bool)` と `on_dismiss` / `on_open_change` の組。閉じる要求が来たら自分の状態を `false` にする。
- **内部状態を持つ入力は Entity**: テキストは `Entity<InputState>` (`gpui_kit::base::input`)、
  スライダーは `Entity<SliderState>` (`gpui_kit::base::slider`)、ピッカーは `Entity<DatePickerState>` /
  `Entity<TimePickerState>`。ビューの生成時に `cx.new(..)` で作って持っておく。
- **ナビゲーションの項目は一度だけ作る。** `NavItem` はアイコンの解決で確保が走るので、ビューの生成時に
  `Vec<NavItem>` を作り、`render` では `.items(self.destinations.iter().cloned())` と渡す。
- リスナーは `cx.listener(|this, value: &T, window, cx| ...)` か、`cx.entity()` / `cx.weak_entity()` を
  move して `view.update(cx, ..)`。

よく使う形:

```rust
// ボタン: Filled / Tonal / Outlined / Text / Elevated
material_button("save", ButtonVariant::Tonal)
    .icon(IconName::Check)
    .on_click(cx.listener(|this, _: &ClickEvent, _, cx| { this.save(cx); }))
    .child("Save")

// テキストフィールド
TextField::new("email", &self.email)          // self.email: Entity<InputState>
    .variant(TextFieldVariant::Outlined)
    .label("Email")
    .supporting_text("We never share it")

// ダイアログ
MaterialDialog::new("discard-dialog")
    .modal(self.discarding)
    .headline("Discard draft?")
    .supporting_text("Discarding removes it permanently.")
    .action(material_button("cancel", ButtonVariant::Text).child("Cancel").on_click(cancel))
    .on_dismiss(move |_, cx| view.update(cx, |this, cx| { this.discarding = false; cx.notify(); }))

// カード
MaterialCard::new("trip", CardVariant::Outlined)   // Elevated / Filled / Outlined
    .on_click(|_, _window, _cx| {})
    .child(div().p(rem(16.)).child("Trip to Lisbon"))
```

ほかの部品 (FAB、チップ、メニュー、ナビゲーション、タブ、シート、スナックバー、ピッカー、スライダー、
リスト、ツールチップ、進捗表示 ...) は `components.md` に例がある。

### 画面の骨組みに使うもの

- 見出しと文: `page_heading(id, title)`、`section_heading(..)`、`section_title(id, title)`、
  `supporting_info(id, text)`、`info_callout(id, text)`、`error_text(id, message)`。
- 設定画面の行: `TileGroup::new(id, title)` に `.tile(|corners| ...)` / `.pair(..)` を足す。各項目が
  自分の面を持ち、外側 24px・内側 6px の角丸、間隔 2px でつながる。素で組むなら `list_tile(index, count)`。
- リスト: `ListItem` を `segmented_list(items)` に渡すと Expressive の区切られたリストになる。
  見出しは `list_subheader(id, text)`。
- 通知: `notice_banner(id, NoticeKind::.., text)` (ページ上部の帯。アクションは呼び出し側が子として足す)、
  `status_chip(StatusKind::..)`。
- ウィンドウ幅で切り替える: `WindowSizeClass::of_window(window)`、
  `NavigationSuite` (幅に応じてバー / レール / ドロワーを選ぶ)、`PaneScaffold::list_detail(id, &navigator)`
  (一覧と詳細)、`FeedLayout`。
- 自前のタイトルバー: `title_bar_window_options(title, height, window_size, cx)` で `WindowOptions` を作り、
  内容の先頭に `TitleBar::new(id, height, CaptionLabels { .. })` を置く。Linux はクライアント側装飾になる。

## 注意点

- **Kit のテーマを `render` で更新しない。** テーマと倍率は `advance_component_theme` だけが動かす。
- 通知は一番狭いビューにだけ出す。`render` の中で `cx.notify()` して回り続けるループを作らない。
  長い一覧は仮想化する。何もしていないウィンドウは描画しないのが目標。
- 仮想化した行のアニメーションは、要素が外れると状態が消える。行の持ち主が再生ハンドルを持つ
  (`ButtonTransitionPlayback`、`CircularProgressPlayback`、`motion::RepeatAnimationPlayback`)。
- レイアウトは左から右だけ。右から左には対応していない。
- 既定のバックエンドは上流 GPUI (`gpui-pre`)。自分のワークスペースで `gpui-pre` を `[patch]` していれば
  このクレートにも効く。`gpui-fast` はアプリが選ぶもので、ライブラリ側から勝手に入らない。
- Material の見た目とモーションを Kit の既定で置き換えない。Kit に同じ名前の部品があっても、
  Material 版 (`Material*`) を使う。
- テストは `gpui-kit` の `test-support` feature を dev-dependencies に入れ、`TestAppContext` で
  イベントを流して確かめる。要素の位置は `debug_selector` で取る。
- ライセンスは MIT (androidx から移した規則は Apache-2.0)。Material Symbols は Apache-2.0。
