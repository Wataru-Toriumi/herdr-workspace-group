# herdr-workspace-group

Herdr TUI の Spaces サイドバーで、ワークスペースを名前やリポジトリ名で自動的にグループ分けします。各グループの先頭には「💼 仕事」のような見出しを付けられます。グループ内の並び順はそのままです。

![Spaces の「💼 仕事」に web-site、api-server、api-worker がツリーで並び、「個人開発」と「未分類」の名前も同じ位置に揃っている。右のペインには対応する groups.toml が表示されている。](docs/images/workspace-groups.png)

見出しは各グループの先頭に一度だけ表示します。ツリー記号で状態アイコンと名前の位置を揃え、グループの間にだけ空行を入れます。ワークスペース名は変更しません。

## セットアップ

macOS または Linux の Herdr TUI 0.9.5 以降に対応します。ビルドには Go 1.21 以降が必要です。

1. このリポジトリのルートでプラグインをビルドしてリンクし、設定例をコピーします。

   ```sh
   go build -o workspace-group .

   herdr plugin link "$PWD"
   cp -n groups.example.toml "$(herdr plugin config-dir workspace-group)/groups.toml"
   ```

2. Herdr の `~/.config/herdr/config.toml` で `[ui.sidebar.spaces]` の `rows` を設定します。すでに見出し行がある場合は、`state_icon` の前に `$tree` を追加し、末尾に `["$group_end"]` の行を追加します。

   ```toml
   [ui.sidebar.spaces]
   rows = [
     [{ token = "$workspace_group", bold = true }],
     [{ token = "$tree", fg = "#89b4fa" }, "state_icon", "workspace"],
     ["branch", "git_status"],
     ["$group_end"],
   ]
   ```

   グループ間の空行が不要なら、`["$group_end"]` の行を省けます。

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
