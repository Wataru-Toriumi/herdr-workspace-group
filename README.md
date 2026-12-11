# herdr-workspace-group

Herdr TUI の Spaces サイドバーを、ワークスペース名やリポジトリ名で自動的にグループ分けするプラグインです。グループの先頭に見出しを表示し、グループ内では現在の並び順を保ちます。

![Herdr TUI の左サイドバーで「仕事」に web-site と api-server、「個人開発」に notes、「未分類」に demo が並び、右ペインに対応する groups.toml が表示されている](docs/images/workspace-groups.png)

## セットアップ

macOS または Linux の Herdr TUI 0.9.5 以降に対応します。ビルドには Go 1.21 以降が必要です。

1. このリポジトリのルートでプラグインをビルドしてリンクし、設定例をコピーします。

   ```sh
   go build -o workspace-group .

   herdr plugin link "$PWD"
   cp -n groups.example.toml "$(herdr plugin config-dir workspace-group)/groups.toml"
   ```

2. Herdr の `~/.config/herdr/config.toml` の `[ui.sidebar.spaces]` に見出し行を追加します。すでに `rows` がある場合は、先頭に `[{ token = "$workspace_group", bold = true }]` を追加してください。標準レイアウトを使っている場合の設定は以下のとおりです。

   ```toml
   [ui.sidebar.spaces]
   rows = [
     [{ token = "$workspace_group", bold = true }],
     ["state_icon", "workspace"],
     ["branch", "git_status"],
   ]
   ```

3. Herdr を起動し、対象セッションで設定を反映します。

   ```sh
   herdr server reload-config
   herdr plugin action invoke workspace-group.apply
   ```

## グループの設定

`herdr plugin config-dir workspace-group` が表示するディレクトリの `groups.toml` を編集します。

```toml
[[groups]]
name = "仕事"
labels = ["api-*", "web-*"]

[[groups]]
name = "個人開発"
labels = ["notes"]
repositories = ["dotfiles", "herdr-*"]
```

- `labels` はワークスペースの表示名、`repositories` は Herdr の `workspace list` で `worktree.repo_name` として取得できる名前に一致します。どちらも大文字・小文字を区別し、完全一致のほか `*` や `?` を使えます。
- 上から順に、いずれかのパターンに最初に一致したグループに入ります。空のグループは省略し、対象外のワークスペースは末尾にまとめます。すべて対象外なら見出しを消して現在の順序を保ちます。
- Herdr が親子表示する Git worktree はひとまとまりとして扱います。親または子が一致した最初のグループにまとめて移動します。
- セッション起動時やワークスペースの作成・改名・移動・終了時に再適用します。設定ファイルを編集した直後は `herdr plugin action invoke workspace-group.apply` で反映できます。設定エラーは `herdr plugin log list --plugin workspace-group` で確認できます。

見出しは展開したサイドバーの表示行です。見出し自体の折りたたみはできません。並べ替えはセッションのワークスペース順にも反映され、ワークスペース番号が変わります。

[Herdr プラグイン仕様](https://herdr.dev/tui/docs/plugins/) · [サイドバーの設定](https://herdr.dev/tui/docs/configuration/) · [Socket API](https://herdr.dev/tui/docs/socket-api/)
