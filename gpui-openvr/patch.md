# gpui-pre-wgpu へのパッチ

`gpui-pre-wgpu` は GPUI の wgpu レンダラ (Zed の `gpui_wgpu`、Apache-2.0)。オーバーレイに出すには
2 つ足りないので、クレートをリポジトリに取り込んで直している。変更は 2 ファイル (114 行の追加、2 行の置き換え) で、
変えた箇所にはすべて `// wayvr:` のコメントが付いている。

- `gpui-pre-wgpu-0.3.15.patch` — 公開版 0.3.15 との差分 (`patch -p1`)。素の 0.3.15 に当てて
  wayvr の `vendor/gpui-pre-wgpu/src` と一致することを確認済み
- 当てた実物: `~/RustroverProjects/wayvr/vendor/gpui-pre-wgpu/`

## 足りなかったもの

`WgpuHeadlessRenderer` (ウィンドウなしで `Scene` を描く、`test-support` で公開) は、

1. **不透明にしか描けない。** `CompositeAlphaMode::Opaque` でパイプラインを作り、黒 (アルファ 1) で
   クリアする。出てくる画像のアルファは全面 1 で、角丸の外も影も抜けない。
2. **自分のテクスチャにしか描けない。** 結果は `render_scene_to_image` の CPU 読み戻し (`RgbaImage`) でしか
   取れない。内部の `WgpuRendererCore` (任意の `TextureView` に描ける) は非公開。

## 変更点

| 場所 | 変更 | 理由 |
| --- | --- | --- |
| `wgpu_context.rs` `create_device` | アダプターが持っていれば `VULKAN_EXTERNAL_MEMORY_DMA_BUF` を要求する | DMA-buf をレンダーターゲットとして取り込むのに要る。持たない GPU では要求しないので、今までどおり動く |
| `wgpu_renderer.rs` `WgpuHeadlessRenderer::new` | `CompositeAlphaMode::Opaque` → `PreMultiplied` | ターゲットのアルファに被覆を残す。ブレンドが乗算済み用になり、シェーダーにも `premultiplied_alpha = 1` が渡る |
| 同 `render` | クリア色 `BLACK` → `TRANSPARENT` | 同上 |
| 同 (追加) `device()` / `queue()` / `target_format()` / `adapter_ids()` | アクセサ | 呼び出し側が同じデバイスでターゲットを作る・コピーする・GPU を見分けるため |
| 同 (追加) `import_dmabuf_target(fd, w, h, modifier, stride, offset) -> wgpu::Texture` | DMA-buf を `RENDER_ATTACHMENT \| COPY_SRC` のテクスチャにする | 他の Vulkan デバイスが書き出した画像に直接描く |
| 同 (追加) `render_scene_to_view(scene, view, size)` | 呼び出し側の `TextureView` に透明クリアで描き、**GPU の完了を待って**返る | 別デバイスがそのメモリを読む前に描き終わっている必要がある |

`import_dmabuf_target` の中身は wgpu の HAL 経由:

```rust
let hal_texture = unsafe {
    let hal_device = device.as_hal::<wgpu::hal::api::Vulkan>()?;          // Vulkan バックエンドのときだけ Some
    hal_device.texture_from_dmabuf_fd(fd, &hal_desc, drm_modifier, stride, offset)?   // 単一プレーンのみ
};
unsafe { device.create_texture_from_hal::<wgpu::hal::api::Vulkan>(hal_texture, &desc, wgpu::TextureUses::UNINITIALIZED) }
```

- `hal_desc.usage` は `wgpu::TextureUses::COLOR_TARGET | COPY_SRC`、形式はレンダラのターゲット形式
  (`Rgba8Unorm` が第一候補、だめなら `Bgra8Unorm`)。ホストの画像が RGBA なら、`Bgra8Unorm` のときは共有しない。
- fd の所有権は成功すると Vulkan に移る。呼び出し側は複製 (`try_clone`) を渡す。
- 初期状態を `UNINITIALIZED` にするので、wgpu は最初の描画で `UNDEFINED` から遷移する。毎回クリアするので問題ない。

出力は「sRGB エンコードした値にアルファを乗算したもの」。ストレートアルファが要るなら受け取り側で解く
(`templates/ui.frag`)。2 パス版 (下) との比較では、差が出るのはアルファ 19/255 以下の画素だけだった
(8 ビットで乗算を解くときの丸め)。

## 当て方 (新しいプロジェクト)

```sh
REG=$(ls -d ~/.cargo/registry/src/*/gpui-pre-wgpu-0.3.15)     # なければ先に cargo fetch
mkdir -p vendor && cp -r "$REG" vendor/gpui-pre-wgpu
chmod -R u+w vendor/gpui-pre-wgpu
rm -f vendor/gpui-pre-wgpu/{Cargo.lock,.cargo-ok,.cargo_vcs_info.json}
(cd vendor/gpui-pre-wgpu && patch -p1 < ~/.claude/skills/gpui-openvr/gpui-pre-wgpu-0.3.15.patch)
```

```toml
# ワークスペースの Cargo.toml
[workspace]
exclude = ["vendor"]                 # 取り込んだクレートをメンバーにしない

[patch.crates-io]
gpui-pre-wgpu = { path = "vendor/gpui-pre-wgpu" }
```

```sh
cargo tree -i gpui-pre-wgpu          # パスが vendor/ になっていること
```

- `Cargo.toml` はレジストリのもの (正規化済み) をそのまま使う。`benches/` と `Cargo.toml.orig` は残してよい。
- `[patch]` はワークスペース全体に効くので、gpui-kit / gpui-kit-material が引くレンダラも同じものになる。
- 依存側の `gpui_wgpu` には `features = ["test-support"]` が要る (`WgpuHeadlessRenderer` の公開条件)。

## gpui-pre を上げるとき

パッチは版に固定されている。`gpui-pre` / `gpui-kit` を上げると `gpui-pre-wgpu` も上がり、`[patch]` の
版が合わなくなって**黙って公開版が使われる** (cargo は警告 "patch ... was not used in the crate graph" を出す)。

1. 新しい版をレジストリから取り込み直し、`patch -p1` を試す。当たらなければ `// wayvr:` の箇所を手で移す。
   見るところ:
   - `WgpuHeadlessRenderer::new` が `WgpuRendererCore::new(.., alpha_mode)` を呼ぶ行
   - `render` の `render_frame(.., wgpu::Color::BLACK)`
   - `render_frame` の戻り値 (`wgpu::SubmissionIndex`) と `PollType::Wait` の形
   - `create_device` の `required_features`
   - wgpu の版が上がると `as_hal` / `create_texture_from_hal` / `texture_from_dmabuf_fd` /
     `hal::TextureDescriptor` の形が変わりやすい (`~/.cargo/registry/src/*/wgpu-hal-*/src/vulkan/device.rs`)
2. 上流がオフスクリーンの透過描画や外部ターゲットを公開していないか先に見る。していればパッチをやめる。
3. 差分を作り直してこのスキルに置く:

   ```sh
   mkdir -p /tmp/p/a /tmp/p/b && cp -r "$REG/src" /tmp/p/a/ && cp -r vendor/gpui-pre-wgpu/src /tmp/p/b/
   (cd /tmp/p && diff -ruN a b) > gpui-pre-wgpu-<版>.patch
   ```
4. 確かめる (wayvr の場合):

   ```sh
   WAYVR_UI_SNAPSHOT=<dir> WAYVR_UI_BENCH=1 WAYVR_UI_SHARE_CHECK=1 target/debug/wayvr --multi
   # ログの "bench <name>: WxH N ms per redraw, shared=true" と、<name>.png と <name>.shared.png の一致
   ```

   角丸の外のアルファが 0 であること、`shared=true` が出ること、2 枚が一致することの 3 つ。

## パッチなしで透過を取る (2 パス)

パッチを当てられない・当てる前に動かしたいときは、公開 API だけで透過を復元できる。同じ `Scene` を
黒地と白地で 1 回ずつ描き、差から被覆を求める。黒地の結果がそのまま乗算済みの色になる。

```rust
fn render(&mut self, scene: &Scene) -> Result<()> {
    let size = device_size(self.bounds, self.scale);
    let black = self.renderer.render_scene_to_image(scene, size)?;

    // Scene は Clone でない。白い全面の四角を先に入れた新しい Scene に、元の描画命令を再生する
    let mut over_white = Scene::default();
    let full = Bounds {
        origin: Point::default(),
        size: Size { width: ScaledPixels(size.width.0 as f32), height: ScaledPixels(size.height.0 as f32) },
    };
    over_white.insert_primitive(Quad {
        bounds: full,
        content_mask: ContentMask { bounds: full },
        background: Background::from(gpui::white()),
        ..Default::default()
    });
    over_white.replay(0..scene.len(), scene);
    over_white.finish();
    let white = self.renderer.render_scene_to_image(&over_white, size)?;

    let mut pixels = black.into_raw();
    for (b, w) in pixels.chunks_exact_mut(4).zip(white.as_raw().chunks_exact(4)) {
        let uncovered = (w[0] as i32 - b[0] as i32) + (w[1] as i32 - b[1] as i32) + (w[2] as i32 - b[2] as i32);
        b[3] = (255 - (uncovered / 3).clamp(0, 255)) as u8;      // 色は黒地のまま = 乗算済み
    }
    // ..
}
```

- View を 2 回描き直してはいけない。アニメーションが 2 回の間に進んで、アルファが狂う。
  `PlatformWindow::draw(&Scene)` で受け取った 1 つの `Scene` を 2 回描く。
- コストは描画 2 回 + 読み戻し 2 回 + CPU のループ。読み戻しまでの時間で 1 パスの 2〜3.5 倍
  (576×426 で 1.2 / 0.56 ms、1680×567 で 5.6 / 1.8 ms、1920×1080 で 9.1 / 2.6 ms)。
- `Scene::replay` / `insert_primitive` / `finish` は公開 API (ビューのキャッシュ用)。

## 関連して知っておくこと

- wgpu のデバイスはプロセスで 1 つ (`WgpuContext::new_headless` が static に持つ)。窓ごとの
  `WgpuHeadlessRenderer` はそれを共有し、アトラスだけ別に持つ。
- アダプターはディスクリート GPU が優先。`ZED_DEVICE_ID` (PCI デバイス ID、16 進) で指定できる。
  ホストの Vulkan デバイスと別の GPU になると共有テクスチャは使えない (`adapter_ids` で見分けて読み戻しに落とす)。
- ホスト側の書き出しは、単一プレーン・明示的な DRM 修飾子・`VK_EXT_external_memory_dma_buf` +
  `VK_EXT_image_drm_format_modifier`。wayvr では画面キャプチャ用にあった `export_dmabuf_image` を使っている
  (`wgui/src/gfx/dmabuf.rs`、用途は `TRANSFER_DST | TRANSFER_SRC | SAMPLED`)。
