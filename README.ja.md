# gem-agent

Vertex AI Gemini 3.x をバックエンドとする CLI エージェントランタイム —
意図的に最小限・サンドボックス化・対話とヘッドレスの両用。

> **リリース済。** `brew install nlink-jp/tap/gem-agent` または
> [リリースページ](https://github.com/nlink-jp/gem-agent/releases)から
> 導入できます（Developer ID 署名 + Apple notarize 済み、macOS arm64）。
> 現在の版はリリースページが正であり、ここには書きません（腐るため）。
> cli-series のツールであり、インターフェースの安定性は約束です。破壊的
> 変更は組織の破壊的変更プロセスを通ります（ADR-0061）。
> 完全な仕様は [RFP](docs/ja/gem-agent-rfp.ja.md) を参照。

[English README](README.md)

使い方は **[取扱説明書](docs/ja/manual.ja.md)** にまとめてあります — 導入から
日々の操作、設定、安全の仕組みまでを順に読める 1 冊です。この README は
概要と、各機能の要点です。

## Why

gem-agent は独立したエージェントランタイムです: Vertex AI Gemini 上の
最小限で監査可能なエージェントループ（read / edit / shell / MCP / 承認）を、
二層（sandbox-exec による封じ込め + human-in-the-loop 承認）で防御し、
分析・GUI サブシステムは持ちません。プロジェクトエコシステムとの
**drop-in** 互換を最重要要件とします: 既存プロジェクトの `AGENTS.md` /
`CLAUDE.md` / `.mcp.json`（および Claude Code 形式の skills）をそのまま
解釈するため、1 つのプロジェクト設定がその上で動くすべてのランタイムに
仕えます。出自は Claude Code のバックアップであり、実戦投入がその役割を
超えた時点で独立ランタイムとして再位置づけされました
（[ADR-0061](docs/ja/adr/0061-independent-runtime-promotion.ja.md)）。

## クイックスタート

```sh
brew install nlink-jp/tap/gem-agent
mkdir -p ~/.config/gem-agent
cp config.example.toml ~/.config/gem-agent/config.toml   # [gcp].project と [model].name を設定
```

```sh
cd /path/to/your/project
gem-agent                                  # 対話 REPL
gem-agent "テストを回して"                   # 対話モード、これが第1ターン
gem-agent -c                               # ここでの最新セッションを再開
gem-agent sessions                         # 再開可能なセッション一覧
gem-agent trust                            # このプロジェクトの信頼状態と信用済みファイル
gem-agent -p "このリポジトリを要約して"      # 単発実行、パイプ向け
```

カレントディレクトリがプロジェクトになります: ファイルツールはそこから
出られず、サンドボックス化されたシェルコマンドは外側に書き込めず、
変更系ツールコールは実行前に承認を求めます。クラウドストレージ
（Google Drive・Dropbox・OneDrive・iCloud Drive）、外部ディスク、
ネットワーク共有にあるプロジェクトでも同じです。さらにセッションごとに
専用の作業ディレクトリが用意され、プロジェクトの一部でないもの——
中間データ、大きすぎるツール結果、サーバーが返した画像——はそちらに
落ちるので、作業コピーは汚れません。今回の場所は `$GEMAGENT_WORK_DIR` が
示し、中身が自動で削除されることはありません。過去セッションの残置分は
`gem-agent workdirs` が一覧し、`workdirs clean` が対象を提示して
確認の上で削除します。プロジェクト外のディレクトリ——ノート、vault、隣の
チェックアウト——で作業したいときは、`--add-dir <path>`（プロジェクトと
同じく書く）か `--read-dir <path>`（読むだけで書かない）で足すか、設定
ファイルの `[directories]` に並べます。セッションの途中なら `/add-dir` / `/read-dir` で
足せ、モデルが要請することもあります（答えるのはいつもあなたです）。同じサンドボックスのレーンの下に入り、
中のもの（その `AGENTS.md`・`.mcp.json`・skill）は何も読み込みません。設定ファイルに並べた
ディレクトリが今のセッションに合わないとき（プロジェクトを含む、すでに覆われている、今は
マウントされていない）は、注記を出して飛ばします。同じパスをフラグで渡したときは起動を止めます。`/clear` のときにサンドボックスの検査に
通らなくなったディレクトリ（取り外したボリューム）は、注記を出してセッションから外し、ほかは残します。注記のとおり `/add-dir` か `/read-dir` でまた足せます。`/Volumes` と `/Network` そのものは足せないので、その内側のディレクトリを足してください。Google Drive・
Dropbox・OneDrive・iCloud Drive のフォルダも write のディレクトリにでき、`~/Dropbox` が
`~/Library/CloudStorage` へのリンクなら、`/Users/<名前>/Dropbox/notes/x.txt` のように
リンクを通した完全なパスも実パスと同じに届きます（`~` そのものは展開しません）。write の
ディレクトリに指示ファイルや git の hooks が現れたら、次の `/clear` か終了時に
知らせます — その下で開くプロジェクトはそれを読み込むか実行し、そのプロジェクト
には知らされないので、開くプロジェクトの上位を write で足さないでください。gem-agent
自身の設定と状態（`~/.config/gem-agent`・`~/.local/state/gem-agent`、よそにある `--config` の
隣のファイル）と lagent・nagent のそれは、セッションをどこで始めても（たとえば `~/.config` でも）モデルの手が
届きません。サンドボックスが有効なら、モデルのシェルのコマンドはそこに書けず（あなたが承認する operator レーンのコマンドは書けます）、ファイルのツールの書き込みは `--auto` でも
あなたに尋ね、そこへ至る途中のリンクも守ります。判定の後に何かが動かしたファイルの
書き込み（ディレクトリをリンクに差し替えたなど）は断られ、何も書きません。MCP
サーバーはサンドボックスの外で走るので、そこにも書けます。それを踏まえて選んでください。動作要件は macOS
（Apple Silicon）、Vertex AI が有効な Google Cloud プロジェクト、ADC
（`gcloud auth application-default login`）— 詳細は
[設定](docs/ja/reference/configuration.ja.md)。

## 何ができるか

以下の各行は [docs/ja/reference/](docs/ja/INDEX.ja.md) 配下の分冊で
詳述されています。判断の理由は ADR にあります。

**[インターフェース](docs/ja/reference/interface.ja.md)** — 素の
スクロールバックが生きた inline Bubble Tea TUI、実行中も生きている
最下部固定の入力欄（Enter は次メッセージの予約）、ライブなターン
ステータス — ストリーム鼓動・リトライの可視化・思考中の
モデルの思考サマリ実況 — 必ず戻ってくる Ctrl+C（ファイル走査は
syscall 1 回分で止まり、それ以外は有界の猶予後に放棄 — ADR-0065）、
日本語 IME に優しい承認ダイアログ、`@` パス・`/` コマンド・スキル名の Tab 補完、
`!コマンド` シェルエスケープ、回答中の mermaid フェンスのその場描画
（画像を描ける端末では絵として、それ以外では罫線で。flowchart / sequence /
ER / 円グラフ / 状態遷移図 / ガントチャート / マインドマップ、日本語のラベルも。罫線は同じエンジンで flowchart / sequence / ER を日本語のラベルも含めて描き、円グラフ・状態遷移図・ガントチャート・マインドマップは罫線では描かずソースのまま。正しく描けないものはソースのまま）、20 のスラッシュコマンド（`/help`
`/tools` `/mcp` `/auto` `/readonly` `/thinking` `/compact` `/settings` `/riskbook` `/show` `/usage`
`/memory` `/skills` `/skill` `/add-dir` `/read-dir` `/dirs` `/version` `/clear` `/quit`）、出所ファーストの `/settings`
パネル、テーマ、完全二言語のクローム（`[tui].language = auto|ja|en`）。
位置引数は対話セッションの第 1 ターン — `gem-agent "…"` はそれを
実行してからキーボードを渡します（ADR-0064）。
`-p` なしのパイプは、自分の入力を流し込む素の REPL に（中の `!` コマンドも実行されるので、第三者のテキストは `-p` に渡します）、`-p` は単発実行に（変更系ツールは拒否され、拒否文は
「あなたに聞け」ではなく何がまだ走るかをモデルに告げます —
`--allow` で実行単位のツール名指し付与、`--auto` でリスク階梯の
武装ができます。ADR-0053）。`データ | gem-agent -p "…"` のパイプ
stdin は隔離データとして添付され、プロンプト文にはなりません
（ADR-0055）。パイプは EOF まで読みます。2 秒経っても開いたままなら
stderr に 1 行出して対処を示します — 何も添付しない起動は
`< /dev/null` を付けてください（ADR-0067）。

**[読み取り専用はモード](docs/ja/reference/approval.ja.md)** — 承認とは
別の軸に立つセッションの上限です。`--read-only` はセッションを read
レーンに抑えるので、書込・メモリ保存・それ以上を求めるシェルコマンドは
ゲートに回されるのではなくその前に拒否され、セッションスクラッチの外は
何も変わりません。`--auto-read-only` は「何も変更しないセッション」を
依頼したときにランタイム側で ON にさせるもので、締める方向にしか
動きません。セッション中は `/readonly on|off` と `/readonly auto on|off`
がそれぞれを動かし、`--writable` は設定された上限からその実行だけ
降ります。状態はステータス行と起動バナーに出ます。上限を超えるコール
は「モードを解除するか」を訊きます — コール自体の承認とは別の問いで、
そちらはその後に改めて訊かれます（ADR-0080）。

**[組み込みツール](docs/ja/reference/tools.ja.md)** — 方向づけ
（`list_files`/`list_tree`/`search_files`、ignore 対応: 依存・ビルド
ディレクトリと `.gitignore` 対象はスキップされ、skip は必ず報告）、
行またはバイトでの窓読み（保存された 1 行の結果の末尾にも届く）と要約
（`read_file`/`summarize_file`）、隔離された子コンテキストでの
委任プロジェクト検索（`agentic_file_search`）、診断つきアトミック一括編集
（`edit_file`/`write_file` — 全文書き換えが文書を黙って要約消滅させ
ないための縮小ガード付きで、保存されたツールの結果を打ち直さずにエビデンスへ
残すバイト単位のコピー `from` も持つ）、ハッシュ付きファイル同定
（`file_info`）、モデルのための画像と文書
（`view_image`/`read_document`）、**あなたの**画面に絵を描く（`show_image`）、
read・write・operator のレーンをカーネルが
強制するサンドボックス化シェル（`shell_exec`）、決定的な時計とカレンダー（`datetime`）、モデル自身の
ランタイム像（`agent_info`）、ターン途中の構造化選択（`ask_user`）、出典付き Web アクセス
（`web_search`/`web_fetch`）。

**[添付](docs/ja/reference/attachments.ja.md)** — `@file`・`@dir/`・
スクリーンショット（`@~/Desktop/…`・`@clipboard`）・PDF と Office
文書・音声/動画 — バケット設定時は GCS 経由、未設定ならインライン。

**インライン画像** — モデルは `show_image` であなたに絵を見せ、あなたは
`/show <path>` で見たい画像を出す（PNG か JPEG、2 MiB まで。パスは空白を含んでも、
引用符付きでも、ウィンドウへドラッグしたファイルでもよい）。端末が描けるときに、入力欄より上の画面に
収まる最大の大きさで、ただし画像そのものより大きくはせずに描く（`[tui].images`、
既定は `auto`。iTerm2、kitty、Ghostty。tmux・screen の中では off）。`view_image` は
逆向きで、**モデルが**画像を見るためのものである
（[ADR-0089](docs/ja/adr/0089-inline-images-declare-their-height.ja.md) /
[ADR-0090](docs/ja/adr/0090-an-images-bytes-never-become-a-path.ja.md) /
[ADR-0091](docs/ja/adr/0091-showing-is-an-act-of-output.ja.md) /
[ADR-0103](docs/ja/adr/0103-a-picture-is-as-large-as-the-screen-allows.ja.md)）。

**待っている対話は端末を鳴らす** — 承認や質問が 6 秒キー入力無しのままだと、
TUI は端末のベルを 1 回鳴らす（`[tui].notify`: 既定は `bell`、iTerm2 などで
デスクトップ通知を出す `osc9`、または `off`）。キーを押すと次の 6 秒ごとの
確認まで先送りされる。キーを押さずに読んでいるだけでは先送りされないので、
長い対話を読んでいる途中で鳴ることがある。何も止めない。plain REPL と
`-p` では知らせない
（[ADR-0104](docs/ja/adr/0104-say-so-when-a-turn-waits-on-the-operator.ja.md)）。

**[承認と安全](docs/ja/reference/approval.ja.md)** — モデル自身が申告した
コールの目的を引数と並べて表示する都度 MITL ゲート（Block 段には
決して届かないセッション allowlist 付き）、1 行の「代わりにこうして」を
拒否そのものに乗せてモデルへ届ける理由つき拒否回答（`N`）、opt-in の
二層自動承認（ルール先行・モデルレビュー後段 — `AGENTS.md` や `.mcp.json`
など指示・設定ファイルへの編集は必ずあなたに確認し、資格情報名のファイル — `.env`・
鍵・資格情報ストア — の読取は全モードであなたに確認して `-p` では拒否。読取自体は
資格情報を開けないサンドボックス下の子で走るので、問いを上げるのは一覧、拒むのは
カーネル。walk はそれらを列挙し、読めなかったファイルを名指し、信頼したプロジェクトの指示・
設定ファイルは内容でピン留めされ変化すれば読み込む前に再確認）、文字列ではなく宣言した
Seatbelt レーンで判定されるシェルコマンド（read レーンは無確認で走り —
compile・vet・test も含む、ツールチェインのキャッシュは全レーンでセッション
スクラッチに乗る — write レーンは `AGENTS.md` や `.git/config` に触れられず、
operator レーンはあなただけのもの。ADR-0084）、MCP サーバーが 3 回続けて同じエラーを返したときのランタイム
注記（モデルはそのエラーが誰の言葉かを知らされ、調査ではなくあなたへの
報告を求められる）、スコープ対応解決と
信用ゲート付きプロジェクト緩和を持つツール別承認ポリシー、auto モード
の評価器が読む積層リスクルールブック — 手書きでも自分の回答記録から
の起草でも作れ、ゲートは決して飛ばさない — Seatbelt
サンドボックス、Claude Code と同じガードスクリプトを実行して階梯より
先にコールを拒否できるオペレーター pre-tool フック、同じ契約で出力が
ラベル付きデータとしてモデルに届くセッション開始・プロンプト送信
フック、広すぎるルートと初見プロジェクトの起動時ゲート、
全ツール出力のノンスタグ隔離 — これがリクエストプレフィックスを
バイト安定に保ち、実測 81〜95% のコンテキストキャッシュ命中も
もたらします。モデルが書く文字列をはじめ、TUI や `gem-agent sessions` が表示するランタイムの外から
来た文字列は制御文字を取り除いてから端末に届くので、プロンプトインジェクションを受けた
返答がウィンドウのタイトルを変えたり、クリップボードに書き込んだり、カーソルを
動かしたり、承認ダイアログのコマンドを偽装したりすることはできません。`-p` の
出力はパイプやファイルに対してはバイト単位でそのままです。

**[セッション](docs/ja/reference/sessions.ja.md)** — 完全忠実な JSONL
トランスクリプト、プロジェクト別の状態配置、意図的な拒否（別
ディレクトリ — パスの綴りは問わない — ・別モデル）を持つ `--continue`/`--resume`（UUID セッション id、前方一致で resume 可）、正直な通知
付きの自動コンテキスト圧縮、`/usage` トークン明細、承認ゲート付きの
セッション横断メモリ。

**[統合](docs/ja/reference/integration.ja.md)** — ディレクトリツリーを
遡る `AGENTS.md`/`AGENT.md`/`CLAUDE.md`/`GEMINI.md` の drop-in 読取、
Claude Code 形式 `.mcp.json` の MCP サーバー（グローバル +
プロジェクト）、progressive disclosure の Claude Code 形式スキル
（ロードした skill は Claude Code と同じく自分のディレクトリを名乗る
ので自前のスクリプトが走る）— どちらもセッション中に再読込可能
（`/mcp reload`・`/skills reload`）、
`--mcp on|off` で実行単位の MCP 切替。MCP サーバーは、プロトコルの新旧
どちらの時代でも開く（2026-07-28 は `server/discover`、それより前の
サーバーは `initialize`。共通モジュール nlink-jp/mcp による。ADR-0126）。`[mcp].exclude` は、そのセッションが
持たない MCP サーバー、あるいはその配下の個々のファンクションを名指す ——
除外されたサーバーは起動されず、除外されたファンクションは宣言されないので、
read と write が同居するサーバーを read 側だけで使える（ADR-0077）。
`[mcp].advertise = "on-request"`（opt-in）は全サーバーを接続したまま、ツールを
ロードされてからモデルに宣言する — モデルが `find_tools`（目録全体を読んで課題に
合うツールを名指す司書の側呼び出し）か `mcp_load` で、あるいはあなたが
`preload`・`--allow`・`/mcp load` で — そして、ツールの説明ではなくアシスタントに
話しかける説明文のツールを差し止める（ADR-0083）。MCP の結果は小さいものも含めて
すべてセッション作業ディレクトリに保存され、sha256 つきでトランスクリプトに記録される
ので、エビデンスをサーバが返したものの写し（`from` 付きの `write_file`）にして、
写しであることを照合できる（ADR-0105）。

**[設定](docs/ja/reference/configuration.ja.md)** — 設定リファレンス
全体、優先順位、CLI フラグ、コンテンツフィルタの挙動、エンドポイント
の注意、そして opt-in の監査ロギング — Cloud Logging（既定）または
OTLP コレクタへ（メタデータのみ・会話内容は送らない・起動時間は
増えない）。

設計上のスコープ外: RAG・ベクトルメモリ、データ分析、GUI、macOS 以外の
プラットフォーム。

## 対応プラットフォーム

gem-agent は Apple Silicon の macOS だけを対象にビルド・署名・テストしており、
上で述べた保護は macOS のカーネルサンドボックス（`sandbox-exec`）に立っています。
起動のたびに gem-agent はそのサンドボックスを実プローブで測定し、結果でコマンドの
扱いが決まります:

- **検証済み** — 起動バナーにサンドボックスの警告が無い: read レーンのコマンドは
  無確認で走り、write レーンのコマンドは確認を求め、どちらもカーネルが範囲を縛ります。
- **未確認** — バナーに `sandbox unverified: …` か `sandbox: DISABLED` が出る:
  全シェルコマンドが実行前にあなたに確認し、コマンドとあなたのマシンの間に他の
  防壁はありません。どちらかはバナーが告げ、`/settings` が測定結果を求めに応じて示します。

別のプラットフォーム（Linux・WSL・Windows）向けに再ビルドしたソースのコピーには、
背後にカーネルサンドボックスがありません。上の警告なしに起動するなら、サンドボックス
の確認処理が改変されており、この README が説明する挙動ではありません — 何が表示されても
未確認として扱ってください。そうしたビルドはここではサポートしません。`internal/sandbox`
配下のテストが、あらゆる移植が満たすべき基準です。

Linux 版は検討のうえ、出さないと決めています
（[ADR-0115](docs/ja/adr/0115-no-linux-version-the-write-lanes-denial-by-name-does-not-carry-over.ja.md)）。Linux の非特権サンドボックスは、既にある
指示ファイルは守れますが、新しいものの作成を名前で断ることができず、write レーンは
まさにそれに頼っています。WSL2 で動かす場合も同じです。

## ビルド

```sh
make build    # dist/gem-agent に出力
make test
```

## ドキュメント

使う人のための文書は [**取扱説明書**](docs/ja/manual.ja.md)
（[English](docs/en/manual.md)）です。文書全体の入口は
[**docs/ja/INDEX.ja.md**](docs/ja/INDEX.ja.md)
（[English](docs/en/INDEX.md)）— 複数箇所で並列維持する一覧ではなく、
カタログ 1 箇所を正とする構成です。[RFP](docs/ja/gem-agent-rfp.ja.md)
（仕様の正本）、上でリンクした機能分冊 7 本、
[アーキテクチャ](docs/ja/reference/architecture.ja.md)、
[月次訓練](docs/ja/reference/drill.ja.md)、
[昇格基準](docs/ja/reference/promotion.ja.md)、そして全 ADR を
収録します。

## ライセンス

MIT
