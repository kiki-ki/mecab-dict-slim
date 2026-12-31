// Package unidic holds UniDic 2.1.2 as changed by unidic-lite 1.0.8, with fewer features, as a compiled MeCab dictionary.
//
// The dictionary is distributed under the BSD License of The UniDic Consortium. A program that embeds it must be distributed with LICENSE and NOTICE.
package unidic

import "embed"

// The places of the features of a word, named as in the dicrc of UniDic. New ones are only added at the end.
// An unknown word has an empty Lemma, OrthBase and PronBase.
const (
	POS1 = iota
	POS2
	POS3
	CType
	CForm
	Lemma
	OrthBase
	PronBase
	NumFeatures
)

// FS has the files of the dictionary at its root.
//
//go:embed *.dic *.bin dicrc
var FS embed.FS
