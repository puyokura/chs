# chs

`chs`は、チートシートを管理するためのシンプルなCLIツールです。

## 概要

`chs`は、ユーザーが用意したチートシートファイルを表示するためのCLIツールです。チートシートは、`~/.chs/`ディレクトリに保存されます。

## インストール

```bash
go install github.com/username/chs@latest
```

または、バイナリを直接ダウンロードしてください。

## 使い方

### チートシートを表示する

```bash
chs <command> [subcommand ...]
```

例:

```bash
chs tar
chs git commit
```

### チートシートを編集する

```bash
chs --edit, -e <command> [subcommand ...]
```

例:

```bash
chs -e tar
chs -e git commit
```

### ヘルプを表示する

```bash
chs --help
```

### バージョンを表示する

```bash
chs --version
```

## ライセンス

MIT