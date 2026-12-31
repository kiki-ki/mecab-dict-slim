package unidic

import (
	"bytes"
	"strings"
	"testing"
)

func TestFeaturesAreWhereTheConstantsSay(t *testing.T) {
	words, err := FS.ReadFile("sys.dic")
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]string{
		POS1: "動詞", POS2: "一般", POS3: "*", CType: "五段-ワア行", CForm: "連用形-促音便",
		Lemma: "行う", OrthBase: "行なう", PronBase: "オコナウ",
	}
	row := make([]string, Features)
	for at, feature := range want {
		row[at] = feature
	}
	if !bytes.Contains(words, []byte("\x00"+strings.Join(row, ",")+"\x00")) {
		t.Errorf("no word has the features %q", row)
	}
}
