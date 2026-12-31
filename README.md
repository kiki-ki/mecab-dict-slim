# mecab-dict-slim

Makes a compiled [MeCab](https://taku910.github.io/mecab/) dictionary smaller, without changing how it splits text. It keeps only the features you use, and merges the equal rows and columns of the connection matrix.

A prebuilt UniDic for Go is included.

## Prebuilt dictionaries

Each dictionary is a Go module of its own, so you download only the one you import.

| Module | Source | Size | Features |
|---|---|---|---|
| [`unidic-lite-1.0.8`](unidic-lite-1.0.8) | [unidic-lite](https://github.com/polm/unidic-lite) 1.0.8, based on UniDic 2.1.2 | 125 MB, from 260 MB | `pos1` `pos2` `pos3` `cType` `cForm` `lemma` `orthBase` `pronBase` |

`FS()` returns the files of the dictionary, and the constants say where each feature is. With [go-mecab-wasm2go](https://github.com/mattn/go-mecab-wasm2go):

```go
import (
	mecab "github.com/mattn/go-mecab-wasm2go"

	unidic "github.com/kiki-ki/mecab-dict-slim/unidic-lite-1.0.8"
)

tagger, err := mecab.NewFS(unidic.FS(), nil)
// The lemma of a word is strings.Split(feature, ",")[unidic.Lemma].
```

### unidic-lite and UniDic

unidic-lite 1.0.8 has the same 756,261 words as the official UniDic 2.1.2, with the same costs. The differences are:

- 202 words of one letter, digit or sign are removed, so that numbers and English words are split less.
- 3 words are added: 令和 and two for ㋿.
- Some unknown words are read as signs instead of nouns.

## Make your own

```sh
go install github.com/kiki-ki/mecab-dict-slim@latest
mecab-dict-slim -columns 0,1,7 SOURCE_DIR TARGET_DIR
```

- `SOURCE_DIR` holds a compiled dictionary: `sys.dic`, `unk.dic`, `matrix.bin`, `char.bin` and `dicrc`.
- `-columns` numbers the features from 0, as `%f[0]` does in MeCab. The features come out in the order you give.
- Tried with UniDic and IPADIC in UTF-8. User dictionaries are not supported.

If you distribute the result, follow the license of the source dictionary.

## License

The tool is under the [MIT License](LICENSE). Each dictionary has its own license, in its directory:

- `unidic-lite-1.0.8`: the BSD License of The UniDic Consortium. Distribute your program with its [LICENSE](unidic-lite-1.0.8/LICENSE) and [NOTICE](unidic-lite-1.0.8/NOTICE).

This project is not affiliated with The UniDic Consortium, NINJAL, or the authors of MeCab and unidic-lite.
