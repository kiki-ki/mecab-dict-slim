# mecab-dict-slim

Shrinks a compiled [MeCab](https://taku910.github.io/mecab/) dictionary to the features you need, without changing how it splits text.

It drops the other features, and stores equal data only once. Every word and every cost stays.

## Usage

```sh
go install github.com/kiki-ki/mecab-dict-slim@latest
mecab-dict-slim -features 0,1,7 SOURCE_DIR TARGET_DIR
```

`SOURCE_DIR` is the directory of a compiled dictionary, with `sys.dic` in it. Features are numbered from 0, as `%f[0]` in MeCab, and come out in the order you give.

- Tried with UniDic and IPADIC.
- Output formats are dropped from `dicrc`, because they use the old numbers.
- User dictionaries are not supported.

## Prebuilt dictionaries

Each one is a Go module.

| Module | Source | Features | Size |
|---|---|---|---|
| [`unidic-lite-1.0.8`](unidic-lite-1.0.8) | [unidic-lite](https://github.com/polm/unidic-lite) 1.0.8 | 8 of 26: `pos1` `pos2` `pos3` `cType` `cForm` `lemma` `orthBase` `pronBase` | 260 MB → 125 MB |

unidic-lite is UniDic 2.1.2 with [a few changes](unidic-lite-1.0.8/NOTICE).

```go
import unidic "github.com/kiki-ki/mecab-dict-slim/unidic-lite-1.0.8"
```

- `unidic.FS` holds the files. Pass it to a library that reads a dictionary from an `fs.FS`, such as [go-mecab-wasm2go](https://github.com/mattn/go-mecab-wasm2go).
- Constants such as `unidic.Lemma` tell where each feature is.

## License

[MIT](LICENSE) for the tool. Each dictionary has its own `LICENSE` and `NOTICE`; distribute them with any program that embeds it. A dictionary you shrink yourself keeps the license of its source.
