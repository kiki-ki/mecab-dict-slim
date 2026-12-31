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
	for _, want := range []map[int]string{
		{
			POS1: "動詞", POS2: "一般", POS3: "*", CType: "五段-ワア行", CForm: "連用形-促音便",
			Lemma: "行う", OrthBase: "行なう", PronBase: "オコナウ",
		},
		{
			POS1: "名詞", POS2: "固有名詞", POS3: "人名", CType: "*", CForm: "*",
			Lemma: "キュウタロウ", OrthBase: "Q太郎", PronBase: "キュータロー",
		},
	} {
		row := make([]string, NumFeatures)
		for at, feature := range want {
			row[at] = feature
		}
		if !bytes.Contains(words, []byte("\x00"+strings.Join(row, ",")+"\x00")) {
			t.Errorf("no word has the features %q", row)
		}
	}
}
