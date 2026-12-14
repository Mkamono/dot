# Macの復元

Apple Silicon・macOS 27以降の新しいMacを対象とする。標準のターミナル（zsh）を使う。

最初に [mise](https://mise.jdx.dev/installing-mise.html)、Xcode Command Line Tools、[Homebrew](https://brew.sh/ja/) を準備する。`--dry-run` は最後の復元コマンドだけに適用される。管理者パスワードを求められる場合がある。

既存のMacから移行する場合は、先に[移行時の注意](#移行時の注意)を確認する。

## 最短で復元する

[セットアップページ](https://mkamono.github.io/macos/)で用途を選んでコマンドをコピーする。直接ターミナルで次のコマンドを実行してもよい。個人用は `1`、仕事用は `2` を選ぶ。

```zsh
curl -fsSL https://mkamono.github.io/macos/setup | bash
```

[スクリプト](docs/setup)は準備後に復元予定を表示する。`y` で適用し、完了後は[手動設定](#復元後の手動設定)へ進む。準備したツールは中止しても残る。GitHub へのログインは設定を書き戻すときに行う。

以下はスクリプトを使わずに手動で復元する場合の手順。

## 個人用Macの復元

共通構成に Bitwarden、Brave、Discord、Google Drive、Spotify、Zen、IK Product Manager を追加する。

**1. ターミナルで準備とプレビューを実行する。** インストーラの指示に従い、準備に失敗した場合は先にそのエラーを解消する。

```zsh
cd ~
curl -fsSL https://mise.run | sh
~/.local/bin/mise bootstrap macos command-line-tools apply
if [[ ! -x /opt/homebrew/bin/brew ]]; then
  /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
fi
eval "$(/opt/homebrew/bin/brew shellenv)"
MISE_AUTO_ENV=1 ~/.local/bin/mise -E private bootstrap --adopt Mkamono/macos --dry-run
```

**2. 導入予定を確認して適用する。** 完了後はMacに再ログインし、新しいターミナルを開く。

```zsh
MISE_AUTO_ENV=1 ~/.local/bin/mise -E private bootstrap --adopt Mkamono/macos --save-env
```

個人用では `--save-env` で `private` の選択を保存する。再ログイン後もこの構成で同期される。[手動設定へ進む](#復元後の手動設定)。

## 仕事用Macの復元

共通構成だけを導入する。個人用のアプリは追加しない。

**1. ターミナルで準備とプレビューを実行する。** インストーラの指示に従い、準備に失敗した場合は先にそのエラーを解消する。

```zsh
cd ~
curl -fsSL https://mise.run | sh
~/.local/bin/mise bootstrap macos command-line-tools apply
if [[ ! -x /opt/homebrew/bin/brew ]]; then
  /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
fi
eval "$(/opt/homebrew/bin/brew shellenv)"
MISE_AUTO_ENV=1 ~/.local/bin/mise bootstrap --adopt Mkamono/macos --dry-run
```

**2. 導入予定を確認して適用する。** 完了後はMacに再ログインし、新しいターミナルを開く。

```zsh
MISE_AUTO_ENV=1 ~/.local/bin/mise bootstrap --adopt Mkamono/macos
```

## 復元後の手動設定

- [ ] システム設定の「プライバシーとセキュリティ」で Rayvy、remap、Menu Bar Shelf にアクセシビリティを許可する。Menu Bar Shelf にはアイコン取得用に画面収録も許可する。
- [ ] Google 日本語入力を入力ソースに追加する。
- [ ] Tailscale など利用するサービスにサインインする。Dock の Arrove Duo は `dev-vm` リポジトリの手順で作成する。
- [ ] Git の名前とメールアドレス、Dock の固定アプリを端末ごとに設定する。対応機種では[充電上限を80%に設定する](https://support.apple.com/ja-jp/102338)。
- [ ] このリポジトリへ設定変更を同期する場合は、書き込み権限のあるアカウントで以下を実行する。公開リポジトリの取得だけなら認証は不要。

```zsh
gh auth login --hostname github.com --git-protocol https --web
gh auth setup-git --hostname github.com
```

**このリポジトリは公開されている。** `private` は構成の名前で、同期したファイルは公開される。認証情報や非公開の設定は追跡対象に含めない。

### 必要なアプリだけ追加する

- [ ] LINE と Prime Video は Mac App Store にサインインしてから `mise run install:app-store` で導入する。
- [ ] Melissa は `mise run install:melissa` で公式パッケージを導入する。管理者権限が必要。
- [ ] 曲や音源の復元と製品の認証は[音楽制作ツール](#音楽制作ツール)を参照する。

## 復元結果の確認

新しいターミナルで実行する。途中で失敗した場合は、その項目の出力を確認する。

```zsh
cd ~
command -v mise
mise config ls
mise bootstrap status --missing
mise bootstrap settings status --missing
mise dot status
node --version
python --version
gcloud --version
yt-dlp --version
```

- `mise` は `~/.local/bin/mise` を指し、`config.macos.toml` が読み込まれる。個人用では `config.private.toml` も表示される。
- 2つの `--missing` で未適用項目を確認する。電源設定は後者で確認する。`mise dot status` では同期の競合やエラーがないことを確認する。
- Node.js は LTS、Python は 3.14 系で、gcloud と yt-dlp もバージョンが表示される。
- Rayvy の `Option+B` で個人用は Zen、仕事用は Aside が開く。`Command+Shift+V` でクリップボード履歴、`Option+↑/←/→/↓` でウインドウ配置を確認する。
- remap のキー変換、Menu Bar Shelf の折りたたみ、Finder の並べ替えを確認する。Arrove Duo を使う場合は Tailscale 経由の接続も試す。

---

## 移行時の注意

- 既存の設定と履歴をバックアップする。復元先に内容の異なるファイルがあると復元が止まるので、差分を確認してから進める。アプリを手動で移行済みの場合も、mise の管理外と判定されて導入が止まることがある。
- 旧構成から移る場合だけ、`~/.config/mise.toml` の `XDG_CONFIG_HOME` 指定と `~/.zprofile` の Homebrew 版 mise 起動設定を確認し、不要になった指定を外す。
- 旧 `com.local.remap` を使っている場合は新しい LaunchAgent に切り替える。従来のアプリや補助プロセスは動作確認後に1件ずつ削除する。

## Menu Bar Shelf

[Menu Bar Shelf](https://github.com/Mkamono/menu-bar-shelf) は Apple Silicon の macOS 27 以降でログイン時に起動する。アイコンの右クリックから「表示するアプリを設定…」で表示先を変更できる。

`private` の Mac 間で `~/.config/menu-bar-shelf/config.json` を mise の履歴経由で同期する。同期するのは別バーに置くアプリのバンドル ID のみ。リポジトリは公開されているため ID は外部からも見える。権限は Mac ごとに設定する。対象アプリの起動後に反映されない場合は「同期した設定を再適用」を選ぶ。

## 音楽制作ツール

- Studio One 6はライセンスに対応する公式DMGから導入して認証する。既存の曲と音源は `~/Documents/Studio One` の `Songs` と `Sound Sets` から復元する。 [公式の導入手順](https://support.presonus.com/hc/en-us/articles/8847848511117-Studio-One-6-Installing-Studio-One-from-DMG-on-macOS)
- Melodyne 5はCelemonyアカウントからインストーラを取得し、本体とプラグインを導入して認証する。 [公式の導入手順](https://helpcenter.celemony.com/M5/doc/melodyneEssential5/en/M5tour_InstallationActivation?env=live)
- `private` のbootstrapは、公式インストーラからIK Product Managerを導入し、指定版より古い場合は更新する。アプリにサインインし、AmpliTube 5とTONEXを導入・認証する。 [IK Product Manager](https://ikmultimedia.com/pages/ik-product-manager)
- MPD218 EditorはMPD218を登録済みのinMusicアカウントからダウンロードする。 [Akaiの案内](https://support.akaipro.com/en/support/solutions/articles/69000801286-akai-pro-mpd218-frequently-asked-questions)

## 設定を変更するとき

入力、外観、Finder、デスクトップ項目の表示、Dock、電源設定は bootstrap で管理する。プロジェクト固有の Python や Go は各プロジェクトの `mise.toml` に指定する。

| 操作 | コマンド |
| --- | --- |
| 読み込み中の設定を確認 | `mise config ls` |
| ツールを追加 | `mise use --path <設定ファイル> <ツール>@latest` |
| Homebrew Cask を追加 | `mise bootstrap packages use --path <設定ファイル> brew-cask:<パッケージ名>` |
| 同期された設定の変更を確認して適用 | `mise bootstrap --dry-run` で確認後、`mise bootstrap` |

初回の `MISE_AUTO_ENV=1` は macOS 用の設定を読み込むために指定する。復元後は zsh の起動設定で有効になる。設定ファイルが同期されても、新しいアプリの導入などには `mise bootstrap` の実行が必要。
