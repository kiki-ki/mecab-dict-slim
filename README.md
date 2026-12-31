# mecab-dict-slim

Shrinks a compiled [MeCab](https://taku910.github.io/mecab/) dictionary to the features you need, without changing how it splits text.

```sh
go install github.com/kiki-ki/mecab-dict-slim@latest
mecab-dict-slim -features 0,1,7 SOURCE_DIR TARGET_DIR
```

Features are numbered from 0, as `%f[0]` in MeCab. Output formats are dropped from `dicrc`, because they use the old numbers. User dictionaries are not supported.

## Prebuilt dictionaries

Each one is a Go module.

| Module | Source | Size |
|---|---|---|
| [`unidic-lite-1.0.8`](unidic-lite-1.0.8/unidic.go) | [unidic-lite](https://github.com/polm/unidic-lite) 1.0.8, based on UniDic 2.1.2 | 260 MB → 125 MB |

```go
import (
	mecab "github.com/mattn/go-mecab-wasm2go"

	unidic "github.com/kiki-ki/mecab-dict-slim/unidic-lite-1.0.8"
)

tagger, err := mecab.NewFS(unidic.FS, nil)
// The lemma of a node is strings.Split(node.Feature(), ",")[unidic.Lemma].
```

## License

[MIT](LICENSE) for the tool. Each dictionary has its own `LICENSE` and `NOTICE`; distribute them with any program that embeds it.
