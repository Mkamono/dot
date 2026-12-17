# Macの復元

[mise](https://mise.jdx.dev/) で、Apple Silicon 搭載の Mac に開発ツール、アプリ、macOS の設定をまとめて導入します。対象は macOS 27 以降です。

[初回セットアップ](#初回セットアップ) · [復元後の手動設定](#復元後の手動設定) · [動作確認](#動作確認) · [設定の変更と同期](#設定の変更と同期) · [自作アプリの更新](#自作アプリの更新)

> [!IMPORTANT]
> このリポジトリは公開されています。`private` は個人用の構成名です。追跡対象のファイルは保存後に自動で公開されることがあるため、認証情報や非公開の URL を書き込まないでください。

## 初回セットアップ

既存の環境を引き継ぐ場合は、先に[移行時の注意](#移行時の注意)を確認してください。

| 選択 | 構成 | 導入するもの |
| --- | --- | --- |
| `1` | 個人用 | 共通構成に加えて [Tart、Tailscale、mas、yt-dlp、Bitwarden などの個人用ツールとアプリ](config/config.private.toml) |
| `2` | 仕事用 | [共通のツールとアプリ](config/config.toml)、[macOS 用の設定](config/config.macos.toml)、[仕事用の設定](config/config.work.toml) |

標準のターミナル（zsh）で次のコマンドを実行し、用途を選びます。`sudo` は付けません。[セットアップページ](https://mkamono.github.io/dot/)では、用途を指定したコマンドをコピーできます。

```zsh
curl -fsSL https://mkamono.github.io/dot/setup | bash
```

1. [セットアップスクリプト](docs/setup)が mise、Xcode Command Line Tools、Homebrew を準備します。管理者パスワードを求められる場合があります。
2. 復元予定を確認し、適用する場合は `y` を入力します。ここで中止しても、準備したツールは残ります。
3. 完了したら Mac に再ログインし、[復元後の手動設定](#復元後の手動設定)に進みます。

<details>
<summary>セットアップスクリプトを使わずに復元する</summary>

まず、どちらの構成でも次の準備を行います。途中でエラーが出た場合は、その原因を解消してから次に進んでください。

```zsh
cd ~
curl -fsSL https://mise.run | sh
~/.local/bin/mise bootstrap macos command-line-tools apply
xcode-select -p
if [[ ! -x /opt/homebrew/bin/brew ]]; then
  /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
fi
eval "$(/opt/homebrew/bin/brew shellenv)"
```

以下のうち、使う構成のコマンドだけを実行します。最初のコマンドで復元予定を確認し、問題がなければ次のコマンドを実行します。`MISE_AUTO_ENV=1` は初回から macOS 用の設定を読み込むために指定します。

**個人用** — `--save-env` で次回以降も `private` を使います。

```zsh
MISE_AUTO_ENV=1 ~/.local/bin/mise -E private bootstrap --adopt Mkamono/dot --dry-run
```

```zsh
MISE_AUTO_ENV=1 ~/.local/bin/mise -E private bootstrap --adopt Mkamono/dot --save-env
```

**仕事用** — 個人用の構成が保存されていない Mac で実行します。`--save-env` で次回以降も `work` を使います。

```zsh
MISE_AUTO_ENV=1 ~/.local/bin/mise -E work bootstrap --adopt Mkamono/dot --dry-run
```

```zsh
MISE_AUTO_ENV=1 ~/.local/bin/mise -E work bootstrap --adopt Mkamono/dot --save-env
```

適用後は Mac に再ログインします。

</details>

### 移行時の注意

以前の仕事用セットアップで共通構成だけを導入した Mac では、同期後に次の手順で `work` を有効にできます。ホームディレクトリで `mise config ls` に `config.private.toml` が表示されず、`~/.config/mise/config.work.toml` が届いていることを確認してください。現在の構成にリポジトリの導入指定はないため、`--only repos` でアプリやツールを再インストールせずに選択を保存できます。

```zsh
cd ~
mise -E work bootstrap --only repos --save-env
mise config ls
```

その他の移行時の確認事項

- 既存の設定と履歴をバックアップします。復元先のファイルと内容が異なる場合や、手動で移行したアプリを mise が管理できない場合は、復元が止まることがあります。上書きする前に差分を確認してください。
- 旧構成では `~/.config/mise.toml` の `XDG_CONFIG_HOME` と `~/.zprofile` の Homebrew 版 mise の起動設定を確認し、不要になった指定だけを外します。
- 旧 `com.local.remap` を使っている場合は、新しい LaunchAgent に切り替えます。従来のアプリや補助プロセスは動作確認後に一つずつ削除します。

## 復元後の手動設定

### Mac ごとに設定する項目

- [ ] 「システム設定」→「プライバシーとセキュリティ」→「アクセシビリティ」で Rayvy、remap、Menu Bar Shelf、Koe を許可する。
- [ ] Koe のモデル準備後に ⌃⌥V を押し、マイクを許可する。
- [ ] Menu Bar Shelf がアイコンを取得できるよう、画面収録も許可する。
- [ ] Google 日本語入力を入力ソースに追加する。
- [ ] Git のユーザー名とメールアドレスを設定し、よく使うアプリを Dock に固定する。
- [ ] 個人用では Tailscaleにサインインする。Arrove Duo を使う場合は `dev-vm` リポジトリの手順で Dock 用アプリを作成する。
- [ ] 対応機種では[充電上限を 80% に設定する](https://support.apple.com/ja-jp/102338)。

### GitHub に設定を書き戻す場合

公開設定の取得だけならログインは不要です。変更を同期する Mac では、書き込み権限のある GitHub アカウントで認証します。

```zsh
gh auth login --hostname github.com --git-protocol https --web
gh auth setup-git --hostname github.com
```

### Vivaldi の設定を保存・復元する（個人用・仕事用）

普段は Vivaldi の設定画面で変更します。個人用・仕事用のどちらでも、セットアップで登録した LaunchAgent がログイン時と約5分ごとに Default プロファイルを読み、変更があれば [config.toml](config/vivaldi/config.toml) を更新します。ファイルは mise dot が GitHub に同期し、他の Mac にも反映されます。複数台から同時に保存すると、別の Mac の設定で置き換わる可能性があります。

- 外観、テーマ、タブ、パネル、アドレスバーなどの設定は、インストール済みの Vivaldi の定義に沿って[設定の種類ごとに抽出](config/tools/capture.go)します。ショートカットは標準との差分を保存します。独自テーマは配色や数値設定などが対象で、背景画像やアイコン、Web パネルの内容は保存しません。
- **ワークスペースと URL の振り分けルールは Mac ごとに管理します。** 保存も復元もせず、公開もされません。ワークスペースの切り替えショートカットとワークスペース機能の設定は、他の設定と同じく全 Mac で共有します。
- 履歴、Cookie、ログイン情報、開いているタブ、端末固有のファイルパスは収集しません。プロファイル全体を Git に登録しないでください。
- CSS は従来通り [css/](config/vivaldi/css/) を直接編集します。生成される config.toml は次の保存時に上書きされます。
- 新しい Mac では Vivaldi を初めて開く前にセットアップを実行します。Default の Preferences が既にある場合、セットアップは自動復元を省略します。手動復元は保存項目を既存設定に適用し、未管理の項目は残します。
- 自動保存の状態は `launchctl print gui/$(id -u)/local.vivaldi.snapshot` の `last exit code`（成功時は 0）で確認できます。既存の Mac に追加するときは `mise -E macos run vivaldi:install-snapshot` を実行します。

### Vivaldi で Touch ID を使う場合（個人用）

1. `mise -E private run vivaldi:bitwarden` を実行し、開いたストアから Bitwarden 拡張機能を追加します。
2. Bitwarden 本体と拡張機能の両方にログインし、本体で Touch ID を有効にします。
3. 拡張機能の「設定」→「アカウントのセキュリティ」でデスクトップとのロック解除の同期を有効にし、連携を許可します。
4. 本体を起動したまま拡張機能をロックし、Touch ID で解除できるか確認します。[Bitwarden の公式手順](https://bitwarden.com/help/biometrics/)

### 必要に応じて追加するアプリ（個人用）

| アプリ | 手順 |
| --- | --- |
| LINE、Prime Video | Mac App Store にサインインし、`mise run install:app-store` を実行 |
| Melissa | 管理者権限のあるアカウントで `mise run install:melissa` を実行 |
| 音楽制作ツール | [製品ごとの導入と認証](#音楽制作ツール)を参照 |

## 動作確認

再ログイン後に新しいターミナルを開き、ホームディレクトリで確認します。

```zsh
cd ~
command -v mise
mise config ls
mise bootstrap status --missing
mise bootstrap settings status --missing
mise dot status
node --version
go version
python --version
gcloud --version
```

| 確認対象 | 期待する結果 |
| --- | --- |
| mise | `~/.local/bin/mise` が使われ、`config.macos.toml` が読み込まれる。個人用では `config.private.toml`、仕事用では `config.work.toml` も表示される |
| bootstrap | どちらの `--missing` にも未適用項目が残っていない。電源設定は `settings status` で確認できる |
| mise dot | 同期の競合、エラー、自動監視の警告がない |
| 開発ツール | Go は latest、Node.js は LTS、Python は 3.14 系。gcloud もバージョンが表示される |
| 個人用のみ | `yt-dlp --version`、`tart --version`、`mas version` で各バージョンを確認する |

### アプリの動作確認

- **Rayvy** — 個人用では ⌥B で Vivaldi が開きます。⌘⇧V でクリップボード履歴が開き、⌥＋矢印キーでウインドウを配置できます。
- **remap** — 設定したとおりにキーが変換されます。
- **Menu Bar Shelf** — メニューバーのアイコンを折りたたみ、別バーに表示できます。
- **Koe** — Control を短く2回押すと録音が始まり、録音中に Control を単独で1回押して離すと停止します。2回目を長押しすると離した時点で停止します。⌃⌥V も使えます。初回のみ実行環境とモデルをダウンロードします。
- **Finder** — 指定した順序で項目が並びます。
- **Arrove Duo（個人用）** — 利用する場合は Dock から起動し、Tailscale 経由で接続できます。

## 設定の変更と同期

**mise dot** は設定ファイルの変更を記録し、Mac 間で同期します。**mise bootstrap** はその設定に従ってアプリを導入し、システム設定を適用します。別の Mac にファイルが届いた後も、アプリの更新には適用操作が必要です。

### 編集先を選ぶ

ホームディレクトリで `mise config ls` と `mise dot paths` を実行し、読み込み中の設定と追跡対象を確認します。

| 変更内容 | 編集先 |
| --- | --- |
| 共通のツールとアプリ、Dock の自動非表示、Finder の表示形式 | `~/.config/mise/config.toml` |
| 自作アプリのバージョンと起動設定、macOS の電源設定、Dock と Finder の defaults、Vivaldi の導入と設定の保存 | `~/.config/mise/config.macos.toml` |
| 個人用のツール、アプリとタスク | `~/.config/mise/config.private.toml` |
| 仕事用のツール、アプリとタスク | `~/.config/mise/config.work.toml` |
| Vivaldi の外観、ショートカット（ワークスペースと振り分けは Mac ごと） | Vivaldi の設定画面で変更すると自動保存 |
| Rayvy、remap、Menu Bar Shelf | `mise dot paths` に表示される各アプリの設定ファイル |
| プロジェクト固有の Python や Go | 各プロジェクトの `mise.toml` |
| README、AGENTS.md、セットアップページ | dot の Git 作業ツリーにある `README.md`、`AGENTS.md`、`docs/` |

### 同期を確認する

1. 編集前に `mise dot status` で接続先が `Mkamono/dot`、ブランチが `main`、モードが `sync` であることを確認します。
2. `mise dot paths` で `track` と表示された実ファイルを編集します。除外されたファイルは同期されません。
3. `mise dot status` の最新チェックポイントで変更が記録されたことを確認します。送信時刻は `Last published`、公開された差分は [main の履歴](https://github.com/Mkamono/dot/commits/main/)で確認できます。

自動監視が正常なら、mise が変更を記録し、リモートへの送信と取り込みを行います。別の clone から同じ変更を push する必要はありません。`Automatic capture` に警告が出たら、表示された診断と対処方法を確認してください。競合がある場合は、双方の変更を保全してから差分を確認します。[mise の同期仕様](https://mise.jdx.dev/dotfiles/sync.html)

README やセットアップページの変更は通常の Git 操作で反映します。自動同期で `main` が進むことがあるため、`git fetch origin` で差分を確認し、作業ツリーがクリーンで早送りできる場合は `git merge --ff-only origin/main` で取り込みます。

### 変更を適用する

| 操作 | コマンド |
| --- | --- |
| ツールを追加 | `mise use --path <設定ファイル> <ツール>@latest` |
| Homebrew Cask を追加 | `mise bootstrap packages use --path <設定ファイル> brew-cask:<パッケージ名>` |
| 同期された構成を適用 | `mise bootstrap --dry-run` で内容を確認してから `mise bootstrap` |
| Vivaldi の設定を今すぐ保存 | `mise -E macos run vivaldi:snapshot` |
| Vivaldi の保存済み設定を復元 | ⌘Q で終了し、`mise -E macos run vivaldi:apply` を実行してから起動 |

### Menu Bar Shelf の表示先を変更する

ログイン時に起動する Menu Bar Shelf のアイコンを右クリックし、「表示するアプリを設定…」を選びます。対象アプリの起動後も表示が変わらない場合は「同期した設定を再適用」を選んでください。

個人用の Mac 間では、別バーに置くアプリのバンドル ID を `~/.config/menu-bar-shelf/config.json` で同期します。ID は公開されます。アクセシビリティと画面収録の許可は Mac ごとに必要です。

## 自作アプリの更新

設定だけを変える場合は[設定の変更と同期](#設定の変更と同期)を参照してください。本体を更新する場合は、次の表で配布元とバージョンの指定先を確認します。

| 配布元 | パッケージ名 | 設定ファイル（`~/.config/mise/` 配下） |
| --- | --- | --- |
| [Rayvy](https://github.com/Mkamono/rayvy/releases) | `macos-app:rayvy` | `config.macos.toml` |
| [Koe](https://github.com/Mkamono/koe/releases) | `macos-app:koe` | `config.macos.toml` |
| [Pulse](https://github.com/Mkamono/pulse/releases) | `macos-app:pulse` | `config.macos.toml` |
| [remap](https://github.com/Mkamono/remap/releases) | `macos-app:remap` | `config.macos.toml` |
| [Menu Bar Shelf](https://github.com/Mkamono/menu-bar-shelf/releases) | `macos-app:menu-bar-shelf` | `config.macos.toml` |

### 1. リリースを選ぶ

公開済みのバージョンを使う場合は、配布元から対象の arm64 用 ZIP と対応する `.sha256` ファイルをダウンロードします。

**自作ツール共通の公開方針** — この Mac で作業するときは、ローカルでテスト、ビルド、配布ファイルの検証を行い、この Mac から GitHub Releases に公開します。Mac が使えないときは GitHub ホストのランナーで公開します。この Mac はセルフホステッドランナーに登録しません。

公開前に対象リポジトリの開発・リリース手順と CI の結果を確認します。以下の5つのアプリは、タグを push しただけでは公開されません。同じ版をローカルと GitHub Actions の両方から公開しないでください。

<details>
<summary>アプリごとの公開方法</summary>

各リポジトリで `scripts/release.sh --dry-run` を実行すると、公開せずにビルドと検証ができます。公開するときは最新の main で次のコマンドを実行します。`X.Y.Z` は新しいバージョンに置き換えてください。

| アプリ | この Mac から公開するコマンド | バージョンの指定方法 |
| --- | --- | --- |
| [Koe](https://github.com/Mkamono/koe/blob/main/docs/development.md#リリース) | `scripts/release.sh --publish` | 事前に `Resources/Info.plist` のバージョンとビルド番号を更新 |
| [Rayvy](https://github.com/Mkamono/rayvy/blob/main/docs/development.md#リリース)、[Pulse](https://github.com/Mkamono/pulse/blob/main/docs/development.md#リリース)、[remap](https://github.com/Mkamono/remap/blob/main/docs/development.md#リリース)、[Menu Bar Shelf](https://github.com/Mkamono/menu-bar-shelf/blob/main/docs/development.md#リリース) | `scripts/release.sh --publish X.Y.Z` | 引数で指定。公開後に各リポジトリの `mise.example.toml` も更新 |

この Mac が使えないときは、対象リポジトリの最新の main から次の手順で公開します。

```sh
tag=vX.Y.Z
git push origin "HEAD:refs/tags/$tag"
gh workflow run release.yml --ref "$tag"
```

公開方法にかかわらず、CI の結果を確認し、公開された ZIP と `.sha256` をダウンロードして次の手順に進みます。

</details>

### 2. 配布ファイルを検証してバージョンを指定する

両方のファイルを同じディレクトリに置き、そこで次のコマンドを実行します。ファイル名はダウンロードしたものに置き換えてください。

```zsh
shasum -a 256 -c Rayvy-X.Y.Z-arm64.zip.sha256
```

対象の ZIP に `OK` と表示されたら、表の設定ファイルを開きます。対象の `[bootstrap.packages."macos-app:…"]` で次の 2 項目を一緒に更新します。

- `version` に、タグの先頭の `v` を除いたバージョンを指定します。
- `sha256` に、検証した `.sha256` ファイルの先頭のハッシュ値を指定します。

配布形式が同じなら `url`、`artifact`、LaunchAgent の設定はそのまま使えます。[同期状況](#同期を確認する)も確認してください。

### 3. 対象のアプリだけを更新する

以下は Rayvy の例です。他のアプリでは表のパッケージ名に置き換えます。各 Mac に設定が届いたら、まず変更予定を確認します。

```zsh
mise bootstrap packages apply --dry-run macos-app:rayvy
```

対象とバージョンを確認し、次のいずれかで設定済みの版を適用します。

```zsh
mise run app:update rayvy
mise run app:update-all
```

個別更新には `rayvy`、`remap`、`menu-bar-shelf`、`pulse`、`koe` を指定できます。
通常の `mise bootstrap` でもパッケージ導入後に[共通署名処理](config/tools/apps.go)が動きます。
`packages apply` 単体では署名処理を通らないため、個別更新には上のタスクを使います。

初回はログインキーチェーンにコード署名用の鍵を生成します。鍵の識別に使う証明書の指紋は `~/.local/state/local-apps/signing.sha1` に保存します。
秘密鍵は Mac ごとに保持し、同期しません。署名時にキーチェーンの確認が表示されることがあります。
署名を初めて切り替えたときは、[権限の設定](#復元後の手動設定)を確認してください。

更新時は設定した SHA-256 と一致する ZIP を展開し、インストール内容と Bundle ID を照合して署名します。
起動中の対象は署名後に再起動します。既に同じ鍵で署名済みのアプリはそのままです。
自分でビルドした信頼できるアプリには、インストール前に `mise run app:sign rayvy ./dist/Rayvy.app` を使えます。
この操作は配布 ZIP の照合を省くため、入手元が不明なアプリには使わないでください。

署名と Vivaldi 設定のタスクは [共通の Go モジュール](config/tools) を `go run` で実行します。
初回は mise が Go を用意し、Go が依存モジュールを取得します。テストは `go -C ~/.config/mise/tools test ./...` で実行できます。

### 4. 更新結果を確認する

インストールしたアプリのバージョンを確認し、もう一度 dry-run して未適用の変更がないことを確認します。[アプリの動作確認](#アプリの動作確認)で操作が効かない場合は、[権限の設定](#復元後の手動設定)を見直してください。

旧版に戻す場合は、以前の `version` と `sha256` をセットで復元し、手順 3 と 4 を繰り返します。設定の変更は他の Mac にも同期されます。

## 音楽制作ツール

- [Studio One 6](https://support.presonus.com/hc/en-us/articles/8847848511117-Studio-One-6-Installing-Studio-One-from-DMG-on-macOS) はライセンスに対応する公式 DMG から導入し、認証します。曲と音源は `~/Documents/Studio One` 配下の `Songs` と `Sound Sets` に復元します。
- [Melodyne 5](https://helpcenter.celemony.com/M5/doc/melodyneEssential5/en/M5tour_InstallationActivation?env=live) は Celemony アカウントからインストーラを取得し、本体とプラグインを導入して認証します。
- [IK Product Manager](https://ikmultimedia.com/pages/ik-product-manager) は個人用のセットアップで導入され、指定版より古い場合は更新されます。サインイン後に AmpliTube 5 と TONEX を導入し、認証します。
- [MPD218 Editor](https://support.akaipro.com/en/support/solutions/articles/69000801286-akai-pro-mpd218-frequently-asked-questions) は MPD218 を登録した inMusic アカウントからダウンロードします。
