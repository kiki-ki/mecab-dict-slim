// Package unidic holds UniDic 2.1.2 as changed by unidic-lite 1.0.8, with only some of its features, as a compiled MeCab dictionary.
//
// The dictionary is distributed under the BSD License of The UniDic Consortium. A program that embeds it must be distributed with LICENSE and NOTICE.
package unidic

import (
	"embed"
	"io/fs"
)

// The places of the features in a row, named as in the dicrc of UniDic. New ones are only added at the end.
const (
	POS1 = iota
	POS2
	POS3
	CType
	CForm
	Lemma
	OrthBase
	PronBase
	Columns
)

//go:embed dicdir
var files embed.FS

// FS has the files of the dictionary at its root.
func FS() fs.FS {
	dictionary, err := fs.Sub(files, "dicdir")
	if err != nil {
		panic(err)
	}
	return dictionary
}
