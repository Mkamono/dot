## macOSのセットアップ

Apple SiliconのMacで、[miseの公式バイナリ](https://mise.jdx.dev/installing-mise.html)を `~/.local/bin/mise` に導入する。Gitが使えない場合は `~/.local/bin/mise bootstrap macos command-line-tools apply` でコマンドラインツールを導入する。
リポジトリの取得に認証が必要な場合は、先に `~/.local/bin/mise x gh@latest -- gh auth login` と `~/.local/bin/mise x gh@latest -- gh auth setup-git` を実行する。

次のプレビューでは、`MISE_AUTO_ENV=1` を指定してmacOS用の設定を初回から読み込む。以降の対話シェルはzshの起動設定で有効になる。

```sh
MISE_AUTO_ENV=1 ~/.local/bin/mise bootstrap --adopt Mkamono/macos --dry-run
```

出力を確認して `--dry-run` を外す。個人用アプリも入れる場合は、プレビューと適用の両方で `mise` の直後に `-E private` を付ける。個人用の構成を適用するときは `--save-env` も付け、再ログイン後の設定同期でも `private` が選ばれるようにする。セットアップ後は新しいターミナルを開く。

macOSではmiseでPython 3.14とyt-dlpを導入する。プロジェクトごとのPython・Goは各 `mise.toml` で指定する。Gitの設定は各Macで管理する。

入力、外観、Finder、デスクトップの項目非表示、Dockの表示設定、電源設定はbootstrapで適用する。Dockの固定アプリは端末ごとに選ぶ。設定によっては再ログイン後に反映される。

### 初回に行うこと

- システム設定の「バッテリー」から、標準の充電上限を80%に設定する。 [Appleの手順](https://support.apple.com/ja-jp/102338)
- Google日本語入力を入力ソースに追加する。Rayvy、remap、Menu Bar Shelf にアクセシビリティを許可する。Menu Bar Shelf にはアイコン取得用に画面収録も許可する。
- Tailscaleにサインインする。DockのArrove Duoは `dev-vm` リポジトリの手順で作る。
- Mac App Storeにサインインして `mise run install:app-store` を実行する。購入済みのLINEとPrime Videoを導入する。
- `mise run install:melissa` でMelissaの公式パッケージを導入する。インストーラの実行には管理者権限が必要。

### Menu Bar Shelf

[Menu Bar Shelf](https://github.com/Mkamono/menu-bar-shelf) は Apple Silicon の macOS 27 以降でログイン時に起動する。アイコンの右クリックから「表示するアプリを設定…」で表示先を変更できる。

`private` の Mac 間で `~/.config/menu-bar-shelf/config.json` を mise の履歴経由で同期する。同期するのは別バーに置くアプリのバンドル ID のみ。リポジトリは公開されているため ID は外部からも見える。権限は Mac ごとに設定する。対象アプリの起動後に反映されない場合は「同期した設定を再適用」を選ぶ。

### 音楽制作ツール

- Studio One 6はライセンスに対応する公式DMGから導入して認証する。既存の曲と音源は `~/Documents/Studio One` の `Songs` と `Sound Sets` から復元する。 [公式の導入手順](https://support.presonus.com/hc/en-us/articles/8847848511117-Studio-One-6-Installing-Studio-One-from-DMG-on-macOS)
- Melodyne 5はCelemonyアカウントからインストーラを取得し、本体とプラグインを導入して認証する。 [公式の導入手順](https://helpcenter.celemony.com/M5/doc/melodyneEssential5/en/M5tour_InstallationActivation?env=live)
- `private` のbootstrapは、公式インストーラからIK Product Managerを導入し、指定版より古い場合は更新する。アプリにサインインし、AmpliTube 5とTONEXを導入・認証する。 [IK Product Manager](https://ikmultimedia.com/pages/ik-product-manager)
- MPD218 EditorはMPD218を登録済みのinMusicアカウントからダウンロードする。 [Akaiの案内](https://support.akaipro.com/en/support/solutions/articles/69000801286-akai-pro-mpd218-frequently-asked-questions)

### 移行前の検証

まずTartのクリーンなmacOSでセットアップを試す。ローカルの検証用リポジトリを使う場合は `--adopt` の対象にそのパスを渡す。本番と同じ同期先を使う前に、書き込み可能な検証用リポジトリで履歴の自動同期を確認する。

1. 共通設定を適用して再ログインする。zsh、mise本体、Node.jsのLTS、gcloud、Python 3.14、yt-dlp の実行と、`private` を選んだ場合の導入対象を確認する。
2. Rayvyの `Option+B` で共通構成ではAside、`private` ではZenを開く。`Command+Shift+V` でクリップボード履歴を開く。Rayvyで `Option+↑`（全体）、`Option+←`（左）、`Option+→`（右）、`Option+↓`（下）のウインドウ配置を確認する。remapのキー変換とFinderの並べ替えも確認する。
3. Logi Options+の導入後、bootstrapはログインユーザーのWebカメラ自動フレーミング機能「RightSight」を無効にする。再ログイン後もRightSightが停止していることを確認する。Logitechの機器設定とTailscale経由のArrove Duoは実機でも確認する。 [Logi Options+の対応機器と機能](https://support.logi.com/hc/en-gb/articles/26234733929111-Getting-Started-Logi-Options)
4. 実機への移行前に現行設定と履歴を保存する。旧 `~/.config/mise.toml` の `XDG_CONFIG_HOME` 指定と、`~/.zprofile` のHomebrew版mise起動設定を退役させ、`mise config ls` と `command -v mise` で参照先を確かめる。
5. remapは旧 `com.local.remap` と新しいLaunchAgentの起動を切り替える。動作確認が済んだものから、従来のアプリや補助プロセスを1件ずつアンインストールする。

## setting

mise cfg

## path specific use

mise use --path {config_path} xxx@latest

## bootstrap

mise bootstrap

## brew-cast

mise bootstrap packages use --path {config_path} brew-cask:package
