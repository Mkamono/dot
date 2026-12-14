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
- [ ] 個人用では `mise -E private run vivaldi:bitwarden` でストアを開き、Bitwarden を追加する。本体と拡張機能の両方にログインし、本体で Touch ID を有効にする。拡張機能の「設定 → アカウントのセキュリティ」でデスクトップとのロック解除の同期を有効にし、連携を許可する。[公式手順](https://bitwarden.com/help/biometrics/)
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

## mise dot と Git の使い分け

この Mac でどのファイルを編集すればよいかは、次のコマンドで確認する。

```zsh
mise config ls
mise dot paths
mise dot status
```

| 変更するもの | 編集先 | GitHub への反映 |
| --- | --- | --- |
| mise の設定、Vivaldi の設定や CSS | `~/.config/mise/` 内の追跡対象 | mise dot |
| Rayvy、remap、Menu Bar Shelf などの設定 | `mise dot paths` に表示された実ファイル | mise dot。対象はプロファイルによって異なる |
| README、AGENTS.md、docs/ | macos の Git 作業ツリー | 通常の Git 操作 |

### 設定を変更して同期を確認する

1. `mise dot status` の Repository で接続先が `Mkamono/macos`、ブランチが `main`、モードが `sync` か確認する。別の構成なら、その端末の設定に従う。
2. `mise dot paths` で対象が `track` になっていることと、除外項目を確認する。例えば、このリポジトリの `config/vivaldi/config.toml` に対応する実ファイルは `~/.config/mise/vivaldi/config.toml`。**保存した内容は自動で公開され得る。** `private` は個人用プロファイルを表す。認証情報や非公開の URL は書き込まない。
3. 実ファイルを編集する。自動監視が正常なら、mise が変更を履歴に記録し、`sync` モードではリモートへの送信と取り込みも行う。同じ変更を別の clone から重ねて push する必要はない。
4. `mise dot status` の最新チェックポイントと Last published を確認する。公開の確認には [main の履歴](https://github.com/Mkamono/macos/commits/main/) で対象ファイルの差分を見る。Automatic capture に警告があれば、サービスの状態と表示された対処方法を確認する。競合時はローカルとリモートの差分を保存してから解消する。
5. 同期先の Mac でも設定が届いたことを確認し、必要な適用処理を行う。例えば Vivaldi は ⌘Q で終了してから `mise -E private run vivaldi:apply` を実行し、再起動する。

ドキュメントを同時に変更するときは、先に `git fetch origin` で自動同期分を確認する。作業ツリーがクリーンで早送り可能なら `git merge --ff-only origin/main` で取り込み、ドキュメントだけをステージする。

詳しくは [mise の同期仕様](https://mise.jdx.dev/dotfiles/sync.html)を参照。

## 自作アプリの更新

アプリの設定だけを変える場合は[設定の同期](#mise-dot-と-git-の使い分け)で対応できる。アプリ本体を更新する場合は、次の表で対象の配布元とバージョンの指定先を確認する。

| リリース | パッケージ名 | この Mac で編集するファイル |
| --- | --- | --- |
| [Rayvy](https://github.com/Mkamono/rayvy/releases) | `macos-app:rayvy` | `~/.config/mise/config.toml` |
| [remap](https://github.com/Mkamono/remap/releases) | `macos-app:remap` | `~/.config/mise/config.toml` |
| [Menu Bar Shelf](https://github.com/Mkamono/menu-bar-shelf/releases) | `macos-app:menu-bar-shelf` | `~/.config/mise/config.macos.toml` |

### 1. 配布版を用意する

目的のバージョンが公開済みなら次へ進む。新しい版を公開するときは、各アプリのリポジトリでテスト済みのコミットに未使用の `vX.Y.Z` タグを付け、そのタグを push する。`.github/workflows/release.yml` が arm64 用 ZIP と `.sha256` を GitHub Releases に公開し、**アプリ側**の main にある `mise.example.toml` を更新する。ワークフローの成功と対象バージョンの成果物を確認する。

### 2. macos で使う版を指定する

対象リリースの ZIP と同名の `.sha256` ファイルを同じディレクトリにダウンロードする。そこで `shasum -a 256 -c ZIPファイル名.sha256` を実行し、対象 ZIP が `OK` になることを確認する。

表の設定ファイルで対象の `[bootstrap.packages."macos-app:…"]` の `version`（先頭の v を除く）と `sha256` を一緒に変更する。アプリ側の `mise.example.toml` を参照する場合は、目的の版と一致するか確認する。既存の URL テンプレート、artifact、LaunchAgent は配布仕様が変わらない限り維持する。[同期状況も確認する](#設定を変更して同期を確認する)。

### 3. 対象のアプリだけを適用する

Rayvy の例。他のアプリでは表のパッケージ名に置き換える。

```zsh
mise bootstrap packages apply --dry-run macos-app:rayvy
mise bootstrap packages apply macos-app:rayvy
```

起動中の旧版が残っている場合は、作業を保存してから対象のアプリを再起動する。例えば登録済みの Rayvy の LaunchAgent は `launchctl kickstart -k "gui/$(id -u)/dev.mise.rayvy"` で再起動できる。別の Mac にも新しい版を入れる場合は、同期後にその端末で適用する。

### 4. 動作を確認する

インストール先のアプリのバージョンを確認し、再度 dry-run して対象に未適用の変更がないことを確認する。

- Rayvy は Command+Shift+V で履歴が開き、Option+矢印でウインドウが移動する。
- remap は設定済みのキー変換が効く。
- Menu Bar Shelf はアイコンを折りたたみ、別バーに表示できる。

更新後に操作が効かない場合は、[復元後の手動設定](#復元後の手動設定)でアクセシビリティと画面収録の許可を確認する。旧版に戻す場合は、以前の `version` と `sha256` をセットで復元し、同じ手順で適用・確認する。
