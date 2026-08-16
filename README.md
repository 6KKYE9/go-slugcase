# go-slugcase

写代码最烦人的事之一：变量名风格对不上。`user_id` 要塞进 Go 结构体得变成 `UserID`，`fooBar` 想当 SQL 列名得变成 `foo_bar`。这个小程序干的事就一个——把命名风格在 小驼峰 / 大驼峰 / 蛇形 / 烤串 之间来回转，不用再手动改到眼花。

## 装

```bash
go build -o slugcase ./cmd/slugcase
```

## 用

从标准输入喂一行一个，第一个参数是目标风格：

```bash
echo "foo_bar" | ./slugcase camel      # fooBar
echo "foo_bar" | ./slugcase pascal     # FooBar
echo "fooBar"  | ./slugcase snake      # foo_bar
echo "fooBar"  | ./slugcase kebab      # foo-bar
```

风格参数为空或拼错就默认按 camel 处理。

## 它怎么切词

难点不在转换本身，在于把 `HTTPServer`、`userID`、`fooBarBaz` 这类混排正确切开。规则大致是：

- 连续字母数字算一块；
- 小写转大写的交界（`foo|Bar`）断开；
- 一串大写里最后一个大写后面跟小写时（`HTTP|Server`）也断开，避免把 HTTP 拆成四个字母。

所以 `HTTPServer` 会先切成 `HTTP` + `Server`，再拼成 `httpServer` / `http_server`，而不是 `hTtPServer` 那种鬼东西。

## 当库用

```go
import "slugcase/slugcase"

slugcase.Camel("foo_bar")   // "fooBar"
slugcase.Pascal("foo_bar")  // "FooBar"
slugcase.Snake("fooBar")    // "foo_bar"
slugcase.Kebab("fooBar")    // "foo-bar"
```

## License

MIT
