# herdr-workspace-group

Herdr TUI の Spaces サイドバーで、ワークスペースを名前やリポジトリ名で自動的にグループ分けします。各グループの先頭には「💼 仕事」のような見出しを付けられます。グループ内の並び順はそのままです。

![左のサイドバーでは「💼 仕事」に web-site と api-server、「個人開発」に notes、「未分類」に demo が並ぶ。右のペインには対応する groups.toml が表示されている。](docs/images/workspace-groups.png)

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

設定ファイルの書き方、複数のルールが一致したときの優先順位、Git worktree の扱いは[グループ設定ガイド](docs/configuration.md)で説明しています。最初の設定には[サンプルの groups.toml](groups.example.toml)を使えます。

見出しは展開したサイドバーの表示行です。見出し自体の折りたたみはできません。並べ替えはセッションのワークスペース順にも反映され、ワークスペース番号が変わります。

[Herdr プラグイン仕様](https://herdr.dev/tui/docs/plugins/) · [サイドバーの設定](https://herdr.dev/tui/docs/configuration/) · [Socket API](https://herdr.dev/tui/docs/socket-api/)

## 開発とCI

リポジトリのルートで、CI と同じビルド・テスト・静的解析を実行できます。

```sh
mise trust
mise install
mise run build
mise run test
mise run lint
```

PR と `main` への push で、Linux・macOS のビルドと race 検出付きテスト、Linux の lint が走ります。`v0.1.0` のようなバージョンタグを push すると、同じ CI を通過したコミットに対してリリースノート付きの GitHub Release を作成します。
