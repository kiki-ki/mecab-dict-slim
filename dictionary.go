package main

import (
	"bytes"
	"encoding/binary"
	"errors"
)

// The layout of a compiled MeCab dictionary: a header, the trie, the tokens, and the features.
const (
	magic         = 0xef718f77
	headerSize    = 72
	tokenSize     = 16
	featureOffset = 8
)

type header struct {
	Magic, Version, Type, Words, Left, Right uint32
	TrieSize, TokensSize, FeaturesSize       uint32
	Reserved                                 uint32
	Charset                                  [32]byte
}

func shrinkDictionary(b []byte, ids connections, choose func(string) string) ([]byte, error) {
	var h header
	if err := binary.Read(bytes.NewReader(b), binary.LittleEndian, &h); err != nil {
		return nil, err
	}
	tokensAt := headerSize + int(h.TrieSize)
	featuresAt := tokensAt + int(h.TokensSize)
	if h.Magic^magic != uint32(len(b)) || featuresAt+int(h.FeaturesSize) != len(b) {
		return nil, errors.New("not a compiled MeCab dictionary")
	}
	if h.TokensSize%tokenSize != 0 {
		return nil, errors.New("a word is cut off")
	}
	tokens, features := bytes.Clone(b[tokensAt:featuresAt]), b[featuresAt:]
	var kept bytes.Buffer
	offsets := map[string]uint32{}
	for at := 0; at < len(tokens); at += tokenSize {
		token := tokens[at : at+tokenSize]
		// The side of a word that faces the word before it picks the row, and the other side picks the column.
		for side, renumbered := range [][]uint16{ids.rows, ids.columns} {
			id := token[2*side:]
			old := int(binary.LittleEndian.Uint16(id))
			if old >= len(renumbered) {
				return nil, errors.New("a word is not in the matrix")
			}
			binary.LittleEndian.PutUint16(id, renumbered[old])
		}
		offset := binary.LittleEndian.Uint32(token[featureOffset:])
		if int(offset) >= len(features) {
			return nil, errors.New("a feature is out of the file")
		}
		feature, _, ok := bytes.Cut(features[offset:], []byte{0})
		if !ok {
			return nil, errors.New("a feature does not end")
		}
		row := choose(string(feature))
		offset, seen := offsets[row]
		if !seen {
			offset = uint32(kept.Len())
			offsets[row] = offset
			kept.WriteString(row)
			kept.WriteByte(0)
		}
		binary.LittleEndian.PutUint32(token[featureOffset:], offset)
	}
	for kept.Len()%4 != 0 {
		kept.WriteByte(0)
	}
	h.Left, h.Right = ids.width, ids.height
	h.FeaturesSize = uint32(kept.Len())
	h.Magic = uint32(featuresAt+kept.Len()) ^ magic
	var out bytes.Buffer
	if err := binary.Write(&out, binary.LittleEndian, h); err != nil {
		return nil, err
	}
	out.Write(b[headerSize:tokensAt])
	out.Write(tokens)
	out.Write(kept.Bytes())
	return out.Bytes(), nil
}
