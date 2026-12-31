package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestShrinkDictionaryKeepsEveryWord(t *testing.T) {
	rows := []string{
		"動詞,一般,*,*,五段-ワア行,終止形-一般,オコナウ,行う,行う,オコナウ,行う,オコナウ,和",
		"動詞,一般,*,*,五段-ワア行,終止形-一般,オコナウ,行う,行なう,オコナウ,行なう,オコナウ,和",
		"動詞,一般,*,*,五段-ワア行,終止形-一般,オコナウ,行う,行う,イウ,行う,オコナウ,和",
	}
	trie := []byte("12345678")
	ids := connections{rows: []uint16{0, 1, 0}, columns: []uint16{0, 1, 2}, width: 3, height: 2}
	var tokens, features bytes.Buffer
	for i, row := range rows {
		token := make([]byte, tokenSize)
		token[0], token[2] = byte(i), byte(i)
		token[6] = byte(i + 1)
		binary.LittleEndian.PutUint32(token[featureOffset:], uint32(features.Len()))
		tokens.Write(token)
		features.WriteString(row + "\x00")
	}
	h := header{Words: uint32(len(rows)), TrieSize: uint32(len(trie)), TokensSize: uint32(tokens.Len()), FeaturesSize: uint32(features.Len())}
	h.Magic = uint32(headerSize+len(trie)+tokens.Len()+features.Len()) ^ magic
	var source bytes.Buffer
	if err := binary.Write(&source, binary.LittleEndian, h); err != nil {
		t.Fatal(err)
	}
	source.Write(trie)
	source.Write(tokens.Bytes())
	source.Write(features.Bytes())

	keep := func(row string) string {
		f := split(row)
		return strings.Join([]string{f[0], f[4], f[7], f[8]}, ",")
	}
	out, err := shrinkDictionary(source.Bytes(), ids, keep)
	if err != nil {
		t.Fatal(err)
	}
	at := headerSize + len(trie)
	if !bytes.Equal(out[headerSize:at], trie) {
		t.Error("the trie changed")
	}
	kept := out[at+tokens.Len():]
	want := h
	want.Magic = uint32(len(out)) ^ magic
	want.Left, want.Right = ids.width, ids.height
	want.FeaturesSize = uint32(len(kept))
	var head header
	if err := binary.Read(bytes.NewReader(out), binary.LittleEndian, &head); err != nil || head != want {
		t.Errorf("got header %+v, %v, want %+v", head, err, want)
	}
	var got []string
	for i := range rows {
		token := out[at+i*tokenSize:][:tokenSize]
		if token[0] != byte(ids.rows[i]) || token[2] != byte(ids.columns[i]) || token[6] != byte(i+1) {
			t.Errorf("token %d changed", i)
		}
		row, _, _ := strings.Cut(string(kept[binary.LittleEndian.Uint32(token[featureOffset:]):]), "\x00")
		got = append(got, row)
	}
	shared := "動詞,五段-ワア行,行う,行う"
	if want := []string{shared, "動詞,五段-ワア行,行う,行なう", shared}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if n := strings.Count(string(kept), shared); n != 1 {
		t.Errorf("the shared row is stored %d times", n)
	}
	if _, err := shrinkDictionary(source.Bytes()[:source.Len()-1], ids, keep); err == nil {
		t.Error("a truncated dictionary is accepted")
	}
}

func TestShrinkMatrixKeepsEveryCost(t *testing.T) {
	const width, height = 4, 3
	costs := [height][width]int16{{1, 2, 1, -3}, {4, 5, 4, 6}, {1, 2, 1, -3}}
	var source bytes.Buffer
	for _, v := range []any{uint16(width), uint16(height), costs} {
		if err := binary.Write(&source, binary.LittleEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	out, ids, err := shrinkMatrix(source.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if ids.rows[0] != 0 || ids.columns[0] != 0 {
		t.Error("the edge of a sentence is no longer 0")
	}
	if !bytes.HasPrefix(out, []byte{3, 0, 2, 0}) || ids.width != 3 || ids.height != 2 || len(out) != 4+3*2*2 {
		t.Fatalf("got %v and %d x %d in %d bytes, want 3 x 2", out[:4], ids.width, ids.height, len(out))
	}
	for row := range height {
		for column := range width {
			at := 4 + 2*(int(ids.rows[row])*int(ids.width)+int(ids.columns[column]))
			if got := int16(binary.LittleEndian.Uint16(out[at:])); got != costs[row][column] {
				t.Errorf("row %d, column %d: got %d, want %d", row, column, got, costs[row][column])
			}
		}
	}
	if _, _, err := shrinkMatrix(source.Bytes()[:source.Len()-1]); err == nil {
		t.Error("a truncated matrix is accepted")
	}
}

func TestSplitKeepsQuotedCommas(t *testing.T) {
	for row, want := range map[string][]string{
		`名詞,"1,2",,"a"",b"`: {"名詞", `"1,2"`, "", `"a"",b"`},
		`5"レコード,ゴインチ`:       {`5"レコード`, "ゴインチ"},
	} {
		if got := split(row); !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", row, got, want)
		}
	}
}

func TestShrinkConfig(t *testing.T) {
	second := func(row string) string { return split(row)[1] }
	got, err := shrinkConfig([]byte("; note = 1\ncost-factor = 700\n\nnode-format-x = %f[9]\noutput-format-type = x\nbos-feature = BOS/EOS,*\nunk-feature=a,b"), second)
	if want := "cost-factor = 700\nbos-feature = *\nunk-feature = b\n"; err != nil || string(got) != want {
		t.Errorf("got %q, %v, want %q", got, err, want)
	}
	if _, err := shrinkConfig([]byte("userdic = user.dic"), second); err == nil {
		t.Error("a user dictionary is accepted")
	}
}

func TestBuildWritesNothingAfterAnError(t *testing.T) {
	source, target := t.TempDir(), filepath.Join(t.TempDir(), "out")
	if err := os.WriteFile(filepath.Join(source, "matrix.bin"), []byte{1, 0, 1, 0, 0, 0}, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := build(source, target, []int{0}); err == nil {
		t.Error("a missing sys.dic is accepted")
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Error("the target was written")
	}
}

func TestBuild(t *testing.T) {
	dictionary := func(row string) string {
		h := header{Words: 1, TokensSize: tokenSize, FeaturesSize: uint32(len(row) + 1)}
		h.Magic = uint32(headerSize+tokenSize+len(row)+1) ^ magic
		b, err := binary.Append(nil, binary.LittleEndian, h)
		if err != nil {
			t.Fatal(err)
		}
		return string(b) + strings.Repeat("\x00", tokenSize) + row + "\x00"
	}
	source, target := t.TempDir(), t.TempDir()
	for name, content := range map[string]string{
		"matrix.bin": "\x01\x00\x01\x00\x00\x00",
		"sys.dic":    dictionary("a,b,c"),
		"unk.dic":    dictionary("a"),
		"char.bin":   "categories",
		"dicrc":      "bos-feature = x,y,z",
	} {
		if err := os.WriteFile(filepath.Join(source, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := build(source, target, []int{2, 0}); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"matrix.bin": "\x01\x00\x01\x00\x00\x00",
		"sys.dic":    "\x00c,a\x00",
		"unk.dic":    "\x00,a\x00",
		"char.bin":   "categories",
		"dicrc":      "bos-feature = z,x\n",
	} {
		if got, err := os.ReadFile(filepath.Join(target, name)); err != nil || !strings.Contains(string(got), want) {
			t.Errorf("%s: got %q, %v, want %q in it", name, got, err, want)
		}
	}
	if err := build(source, target, []int{3}); err == nil {
		t.Error("a feature that no word has is accepted")
	}
}
