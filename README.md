# skk-popup

Wails 製の常駐型 SKK ポップアップ入力窓。ホットキーで呼び出して日本語を入力し、確定文字列をクリップボードへ送ります。Linux/Wayland (Hyprland)・Windows・macOS に対応しています。

[chrome-skk-lite](https://github.com/takeshy/chrome-skk-lite) の「クリップボード入力窓」(`Ctrl+Shift+K`) をブラウザ外でも使えるようにした、独立したデスクトップアプリです。Chromium の起動モード (Ozone / Wayland) やバージョンに一切依存しません。

<img src="assets/skk-popup.gif" alt="skk-popup のデモ" width="600">

## 動作要件

| OS | 必要なもの |
|---|---|
| Linux + Wayland (Hyprland 推奨) | `wl-clipboard` (`wl-copy`)、WebKit2GTK 4.1、任意で `wtype` (自動貼り付け時) |
| Windows 10 以降 | 追加要件なし (ホットキーはアプリ内登録) |
| macOS | 自動貼り付けを使う場合は **アクセシビリティ** の許可 |

## インストール

Windows 版は [Microsoft Store](https://apps.microsoft.com/detail/9PNF2XK5S13N?hl=ja-jp&gl=JP&ocid=pdpshare) からインストールできます。

Linux 版と Windows の EXE 単体版は、CPU に合ったバイナリ (amd64 / arm64) を [GitHub Releases](https://github.com/takeshy/skk-popup/releases) からダウンロードしてください。Apple Silicon 搭載の Mac では、下記のインストールスクリプトを利用できます。

```sh
# Linux
install -Dm755 skk-popup-linux-amd64 ~/.local/bin/skk-popup

# Windows (PowerShell)
# skk-popup-windows-amd64.exe を skk-popup.exe として PATH の通った場所へ
```

### Hyprland への登録

```ini
# ~/.config/hypr/hyprland.conf

windowrulev2 = float, class:^(skk-popup)$
windowrulev2 = center, class:^(skk-popup)$
windowrulev2 = pin, class:^(skk-popup)$
windowrulev2 = stayfocused, class:^(skk-popup)$
windowrulev2 = noborder, class:^(skk-popup)$
windowrulev2 = noanim, class:^(skk-popup)$

bind = CTRL SHIFT, K, exec, skk-popup show

exec-once = uwsm app -- skk-popup
```

- `stayfocused` が最重要です。これがないと窓が表示されてもキーボードフォーカスが移らず入力できません。
- 実際の `class` 名は `hyprctl clients` で確認し、必要なら正規表現を調整してください。
- `exec-once` でデーモンを常駐させます。二重起動しようとしても既存プロセスは壊れません。

### Windows

ホットキーはアプリ自身が `RegisterHotKey` で登録します(既定 `Ctrl+Shift+K`、`[hotkey]` セクションで変更・無効化可能)。

Microsoft Store / MSIX 版は、インストールまたは更新後に一度起動すると自動起動が登録され、次回の Windows サインインから常駐します。「設定 → アプリ → スタートアップ」の **skk-popup** で有効・無効を切り替えられます。以前にユーザーが無効化した場合は、ここで再度有効にしてください。これはパッケージの [StartupTask](https://learn.microsoft.com/en-us/uwp/schemas/appxpackage/uapmanifestschema/element-desktop-startuptask) による登録です。

EXE 単体版では、スタートアップフォルダにショートカットを置いてください (`Win+R` → `shell:startup`)。

フォーカス復帰は表示直前の前景ウィンドウを記憶して `SetForegroundWindow` で戻します。
常駐プロセスとの IPC には、MSIX パッケージでも利用できるセッションローカルの Windows 名前付きパイプを使用します。

### macOS

Apple Silicon 向けのビルド済みバイナリを、管理者権限なしで `~/.local/bin/skk-popup` にインストールできます。辞書はバイナリに内蔵されているため、Go・Node.js や辞書の別途ダウンロードは不要です。

```sh
skk_installer=$(mktemp -t skk-popup-install)
curl -fsSL https://raw.githubusercontent.com/takeshy/skk-popup/main/scripts/install_macos.sh -o "$skk_installer"
less "$skk_installer"  # 内容を確認 (q で終了)
sh "$skk_installer"
# バージョン指定も可能: sh "$skk_installer" v0.10.3
```

スクリプトは GitHub Releases の SHA-256 ダイジェストを照合してから配置します。既存の実行ファイルはバックアップし、設定・ユーザー辞書・自動起動設定は変更しません。更新後、旧版が常駐している場合は終了して起動し直してください。

```sh
~/.local/bin/skk-popup           # 常駐プロセスを起動
# 別のターミナルで:
~/.local/bin/skk-popup show      # 入力窓を表示
```

macOS 配布版 v0.10.3 は Developer ID 署名・Apple 公証を受けていません。取得方法や Mac の管理ポリシーによっては起動が制限されます。このスクリプトは隔離属性の削除やセキュリティ設定の変更を行いません。警告が出た場合は [Apple の案内](https://support.apple.com/ja-jp/102445) を確認してください。

v0.10.6 からは、常駐アプリにホットキーを直接登録できます。初期設定では無効です。直接登録すると、キーを押すだけで常駐アプリが入力窓を表示します。

1. 上の `skk-popup show` コマンドで入力窓を開き、**⋮ → 設定 → ショートカット** を開きます。
2. ショートカット.app などで同じキーを使っている場合は、そちらの割り当てを解除します。
3. 「アプリ内でグローバルホットキーを登録する」にチェックを入れ、キーを指定して保存します。たとえば `Ctrl+Shift+K` は ⌃⇧K です。⌘ を使う場合は `Cmd+Shift+K` と入力します。

保存時に「ホットキーを登録できません」と表示された場合は、競合する割り当てを解除するか別のキーを選び、もう一度保存してください。

外部ランチャーから呼び出す場合は、アプリ内ホットキーを無効のままにして、次のいずれかを設定します。

- [Shortcuts.app](https://support.apple.com/guide/shortcuts-mac/intro-to-shortcuts-apdfebc4f80a/mac) で「シェルスクリプトを実行」→ `/Users/自分のユーザー名/.local/bin/skk-popup show` を作成し、詳細の「キーボードショートカットを追加」で `Control+Shift+K` を割り当てる。必要に応じてショートカット.app の設定 → 詳細で「スクリプトの実行を許可」を有効にする
- または skhd / Raycast / Hammerspoon などから `skk-popup show` を呼ぶ

入力窓はすべてのデスクトップ (Spaces) とフルスクリーンのアプリ上に表示できます。Dock 側での「割り当て先」の設定は不要です。

フォーカス復帰には追加の権限は不要です。自動貼り付けは Core Graphics でキーを送信します。初回の自動貼り付け時に許可を求められたら、**システム設定 → プライバシーとセキュリティ → アクセシビリティ** で表示されたアプリを許可してください。オートメーションの許可は不要です。

macOS では `paste_key` の `ctrl` は **Cmd** として扱われます (`ctrl+v` → Cmd+V、`ctrl+shift+v` → Cmd+Shift+V)。貼り付けを速くするには、**⋮ → 設定 → クリップボード / 貼り付け → 待ち時間 (ms)** を既定の 80 から 20 や 0 に下げて試せます。設定時間が過ぎても元のアプリが最前面に戻らない場合は、さらに最大 250 ms 待ちます。貼り付け先を確認できない場合はコピーだけ行います。

自動起動は「ログイン項目」またはユーザー用 LaunchAgent に登録してください。

## 使い方

```text
skk-popup            デーモンを起動 (常駐)
skk-popup toggle     表示/非表示をトグル
skk-popup show       表示、または表示済みの入力欄へフォーカス
skk-popup hide       非表示
skk-popup quit       デーモン終了
skk-popup version    バージョン表示
```

1. 常駐中に、設定したホットキー (Windows の既定は `Ctrl+Shift+K`) または `skk-popup show` で入力窓を開きます。窓は `かな` モードで開き、すでに表示している場合は入力欄にフォーカスが戻ります。
2. たとえば `Nihongo` と入力し、`Space` で「日本語」を選び、`Enter` で候補を確定します。
3. もう一度 `Enter` を押すか `Copy` をクリックすると、確定した文字列をクリップボードにコピーして窓を閉じます。
4. 既定では直前のウィンドウにフォーカスを戻し、貼り付けキーを送ります。自動貼り付けを無効にしている場合は、貼り付け先で手動で貼り付けます。

デーモンは辞書をメモリに保持したまま常駐するため、2 回目以降の表示は即時です。

ヘッダー右端の **⋮ メニュー** からバージョン確認 / 設定 / ヘルプ (キー操作一覧) を開けます。設定・ヘルプの表示中はウィンドウが一時的に広がり、閉じると元のサイズに戻ります。

## キー操作

chrome-skk-lite のクリップボード入力窓と同じ挙動です。

- 小文字ローマ字: かな入力
- 大文字で開始: 変換開始 (例: `Nihongo` → `▽にほんご`)
- 変換入力中の大文字: 送り仮名あり変換 (例: `KanJi` → `感じ`。`▽かん*じ` のように表示)
- `;`: sticky shift。変換開始 / 送り仮名開始位置の指定
- `Space`: 候補変換 / 次候補
- 5 候補目からは候補一覧を表示し、`A S D F J K L` で直接選択 (`Space`: 次ページ / `x`: 前ページ)
- 辞書注釈がある場合は `候補 ※注釈` の形で表示 (注釈は確定文字列に含まれない)
- 最後に確定した候補は、同じ読みの次回変換で優先表示。送り仮名あり変換は送り仮名ごとに学習するため、「大きい」の選択は「多く」の候補順に影響しない
- 送り仮名を区別していなかった旧形式の学習履歴は、送り仮名あり変換には使わず、以後の確定から学習し直す
- 候補がない `Space` / 最終候補の次の `Space`: 単語登録モーダルを開く
- 登録モーダル内でもローマ字かな入力・候補変換・`q` / `Ctrl+Q` / `l` / `L` / `Ctrl+J` が使える
- 登録モーダル内でも送り仮名が揃うと自動で候補変換する
- 登録モーダル内の `Ctrl+G`: 候補 → 変換中 → ローマ字 → モーダルを閉じる、と 1 段階ずつ取り消す
- 送り仮名あり変換の単語登録では読みを `はげ*る` のように表示 (送り仮名は確定時に自動付与され、辞書には語幹のみ登録)
- 登録モーダル内で `\u3042` のように入力して `Enter`: Unicode 文字を挿入 (`¥u3042` / `￥u3042` でも可)
- 候補表示中の `x`: 前候補へ / 先頭で `x`: かな表示へ戻る
- 候補表示中の `X`: 表示中の候補をユーザー辞書・学習履歴から削除
- 候補表示中の `Ctrl+G`: 候補をキャンセルして変換バッファに戻る
- 送り仮名入力中 (候補未表示) の `Ctrl+G`: 送り仮名を読みへ畳み込み、1 つの見出しとして再変換できる状態に戻す
- 変換入力中の `Tab`: 過去に変換した読みから補完
- 読みに数字を含めると数値変換 (例: `だい5かい` → `第５回` / `第五回`)
- 変換入力中の `>`: 接頭辞変換 (例: `ちょう>` → `超`) / `▽>`: 接尾辞入力
- 変換入力中の `q`: カタカナで確定 (`Ctrl+Q`: 半角カタカナで確定)
- 非変換時の `q` / `Ctrl+Q`: カタカナ入力モード切替 (`SKK カナ` / `SKK 半ｶﾅ`)
- `l`: 英数モード (`SKK OFF`) へ / `L`: 全角英数モードへ / `Ctrl+J`: かなモードへ
- 空のかな入力状態で `/`: Abbrev モード (`▽/word`)。`//` で `/` を確定入力
- `zh zj zk zl` → `←↓↑→` / `z Space` → 全角スペース / `z. z, z- z/ z[ z]` → `… ‥ ～ ・ 『 』`
- `Shift+Enter`: 改行
- 確定文字列の編集 (Emacs 風): `Ctrl+A` 行頭 / `Ctrl+E` 行末 / `Ctrl+F` `Ctrl+B` 1 文字前後 / `Ctrl+K` 行末まで削除 (行末では改行も削除して連結) / `Ctrl+U` 行頭まで削除 / `Ctrl+O` 全選択 / `Ctrl+X` 選択を切り取り / `Ctrl+Z` 元に戻す
- `Escape` / `Ctrl+[`: 変換中はキャンセル / 未変換状態なら窓を閉じる (コピーせず、入力内容は次回まで保持)
- `↑` / `↓`: コピー履歴を移動 (最大30件。`↓` で現在の下書きに戻る)
- popup 表示時、外部アプリでコピーされた新しいテキストも履歴へ自動追加
- `Enter`(未変換) / `Copy`: コピーして窓を閉じる
- ⋮ メニュー → ヘルプ: 上記のキー操作一覧を窓の中に表示 (`Escape` / `Ctrl+[` で閉じる)

状態は窓下部のステータスバー (`SKK かな` / `SKK OFF` / ...) に表示されます。操作ヒントは状況に応じて `Space: convert / Enter: copy / Ctrl+O: select all` と `Space: next / Enter: commit / x: previous` を切り替えます。

## 設定

Linux: `~/.config/skk-popup/config.toml` / Windows: `%AppData%\skk-popup\config.toml` / macOS: `~/Library/Application Support/skk-popup/config.toml`

**⋮ → 設定** で同じ内容を GUI から編集・保存できます。保存すると `config.toml` が書き換わり、ウィンドウサイズ・クリップボード/貼り付け設定・Windows / macOS のホットキーは即時に反映されます。外部辞書の変更だけは再起動後に反映されます。Linux ではホットキー欄に入力したキーから Hyprland 用の `bind =` 行を生成してコピーできます (キー自体は Hyprland 側で登録)。設定ファイルの場所・データディレクトリ・使用中の辞書もここで確認できます。

```toml
[window]
width = 600
height = 240
# 閉じたあとに直前のウィンドウへフォーカスを戻す
restore_focus = true

[clipboard]
# "wl-copy" | "wails" (既定: Linux=wl-copy, Windows/macOS=wails)
backend = "wl-copy"
# コピー後に自動で貼り付けショートカットを送出 (Linux: wtype, Windows: SendInput, macOS: CGEvent)
auto_paste = true
# 自動貼り付け時、フォーカス復帰から送出までの待ち時間 (ミリ秒)
auto_paste_delay_ms = 80
# "ctrl+v" | "ctrl+shift+v"
# foot/alacritty/kitty などの多くのターミナルは Ctrl+V を readline の「次の
# 文字をリテラル入力」に使うため貼り付けに反応せず、ctrl+shift+v が必要。
# GUI アプリ (ブラウザ・GTK/Qt) は主に ctrl+v だが ctrl+shift+v も通ることが
# 多いため、デフォルトは ctrl+shift+v。貼り付け先で反応しない場合は ctrl+v に
paste_key = "ctrl+shift+v"

[hotkey]
# Windows / macOS で常駐アプリに直接登録する。既定は Windows のみ true。
# Linux では Hyprland 側で bind する。
enabled = true
# macOS: A-Z, 0-9, Space, F1-F20 + Ctrl/Shift/Option/Cmd
# Windows: A-Z, 0-9, F1-F24 + Ctrl/Shift/Alt/Win
accelerator = "Ctrl+Shift+K"

[dictionary]
# 外部辞書ファイルのパス。指定するとバイナリ埋め込みより優先される (省略可)
external_path = ""
```

## データファイル

| ファイル | Linux | Windows | macOS |
|---|---|---|---|
| ユーザー辞書 (`userdict.json`) | `$XDG_DATA_HOME/skk-popup/` | `%LocalAppData%\skk-popup\` | `~/Library/Application Support/skk-popup/` |
| 学習履歴 (`history.json`) | 同上 | 同上 | 同上 |
| コピー履歴 (`input-history.json`) | 同上 | 同上 | 同上 |

書き込みは最終更新 2 秒後にデバウンスフラッシュされ、窓を閉じるタイミングでも必ずフラッシュされます。

## 自前でビルドする

前提:

- Go 1.25 以降 (Go / Node.js は `mise install` でも準備できます)
- Node.js 22 以降
- Linux のみ: `libgtk-3-dev` と `libwebkit2gtk-4.1-dev` 相当のパッケージ (Arch なら `webkit2gtk-4.1`)。Windows/macOS は追加パッケージ不要 (macOS ビルドは Xcode command line tools)
- `https://skk-dev.github.io/dict/` にアクセスできるネットワーク環境 (初回のみ)

```sh
cd frontend && npm run build && cd ..   # 辞書取得 (~50MB) + dist 生成。2 回目以降は辞書をスキップ
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0-beta.12
wails3 task linux:build ARCH=amd64       # Linux
# wails3 task windows:build ARCH=amd64   # Windows
# wails3 package GOOS=windows GOARCH=arm64 FORMAT=msix  # Windows MSIX
install -Dm755 bin/skk-popup ~/.local/bin/skk-popup
```

- LinuxビルドはWails v3の `gtk3` タグを使用し、WebKit2GTK 4.1環境との互換性を維持します。
- 使用する辞書はルートの `dictionary_sources.json` で変更できます。再生成する場合は `node scripts/build_dictionary.js --force`。
- バイナリは約 13MB の辞書を embed します。肥大が気になる場合は `dictionary.external_path` に外部ファイルを指定するとそちらが優先されます。

開発モード:

```sh
wails3 dev
```

テスト:

```sh
node tests/skk_engine.test.js      # 変換エンジン
node tests/skk_clipboard.test.js   # 入力窓の操作フロー (Wails ブリッジをフェイクで置き換え)
go test ./...
```

## デプロイ

`v*` タグを push すると GitHub Actions が linux/amd64・linux/arm64・windows/amd64・windows/arm64・darwin/arm64 のバイナリをビルドし、draft リリースを作成します (`.github/workflows/release.yml`)。

## アーキテクチャ

Windows と macOS のアプリ内ホットキーは常駐プロセスを直接呼び出します。Hyprland の `bind` や外部ランチャーは `skk-popup show` を実行し、Linux / macOS では Unix ドメインソケット、Windows では名前付きパイプ経由で同じ入力窓を表示します。

入力窓の WebView は `/dictionary.json` からシステム辞書を読み込み、`skk_engine.js` で変換します。Go 側がユーザー辞書・学習履歴の保存とクリップボードへの転送を担当します。
