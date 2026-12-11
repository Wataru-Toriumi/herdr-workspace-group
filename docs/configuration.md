# ワークスペースのグループを設定する

[セットアップ](../README.md#セットアップ)を済ませたら、次のコマンドで表示されるディレクトリの `groups.toml` を編集します。設定は各セッションで共有され、並べ替えはセッションごとに適用されます。

```sh
herdr plugin config-dir workspace-group
```

## 特定のワークスペースを先頭に置く

たとえば `api-prod` を「本番」に、それ以外の `api-*` と `web-*` を「開発」にまとめるには、範囲の狭いルールを先に書きます。

```toml
[[groups]]
name = "本番"
labels = ["api-prod"]

[[groups]]
name = "開発"
labels = ["api-*", "web-*"]
repositories = ["backend"]
```

`[[groups]]` の記述順がサイドバーの表示順になります。各グループの `labels` と `repositories` のうち、一つでも一致すれば対象です。複数のグループに一致するときは最初のグループに入ります。

| ワークスペース名 | リポジトリ名 | 表示先 | 一致した条件 |
| --- | --- | --- | --- |
| `api-prod` | — | 本番 | 最初のルールの `api-prod` |
| `web-site` | — | 開発 | ワークスペース名が `web-*` に一致 |
| `fix-login` | `backend` | 開発 | リポジトリ名が `backend` に一致 |
| `notes` | — | 未分類 | どのルールにも一致しない |

空のグループは表示されません。一致するワークスペースが一つもなければ、見出しを消して現在の順序を保ちます。

## 分類に使う名前を確認する

`herdr workspace list` の出力で、`labels` は `label`、`repositories` は `worktree.repo_name` に対応します。`worktree` が省略されているワークスペースには `labels` を使えます。

パターンは名前全体に対して大文字・小文字を区別して照合します。`api-*` は `api-` で始まる名前、`web-?` は `web-` の後にちょうど1文字続く名前に一致します。各グループには一意の `name` と、少なくとも一つのパターンが必要です。

Herdr がメインのチェックアウトとリンクされた worktree を親子表示しているときは、まとめて分類します。たとえば親が `backend`、子の表示名が `api-prod` なら、上の例では親子ともに「本番」に入ります。

## 変更を反映する

設定ファイルを保存したら、反映したいセッションでアクションを実行します。セッション起動時やワークスペースの作成・改名・並べ替え・終了時にも自動で適用されます。

```sh
herdr plugin action invoke workspace-group.apply
```

グループ分けを解除するには、`groups.toml` の内容を `groups = []` に置き換えて、同じアクションを実行します。見出しが消え、その時点の並び順が残ります。

## 期待した表示にならないとき

- **所属先が違う**ときは、`herdr workspace list` で名前を確認し、対象のルールより上に広いパターンがないか調べます。親子表示では、同じリポジトリの別の worktree が先に一致することもあります。
- **順序は変わったのに見出しが出ない**ときは、サイドバーを展開し、Herdr の `[ui.sidebar.spaces]` の `rows` に `$workspace_group` が含まれているか確認します。Herdr の設定を編集したら `herdr server reload-config` で読み込み直します。
- **適用に失敗した**ときは、次のコマンドで直近の実行結果を確認します。失敗した記録の `stderr` に設定エラーがあれば、該当箇所を直してアクションを再実行します。

```sh
herdr plugin log list --plugin workspace-group --limit 5
```
