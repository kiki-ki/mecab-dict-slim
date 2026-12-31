// Mecab-dict-slim makes a compiled MeCab dictionary smaller without changing how it splits text.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("mecab-dict-slim: ")
	list := flag.String("columns", "", "features to keep, numbered from 0 as in %f[0] of MeCab, such as 0,1,7")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: mecab-dict-slim -columns 0,1,7 SOURCE_DIR TARGET_DIR")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 2 || *list == "" {
		flag.Usage()
		os.Exit(2)
	}
	var columns []int
	for s := range strings.SplitSeq(*list, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil {
			log.Fatalf("not a column: %q", s)
		}
		columns = append(columns, n)
	}
	if err := build(flag.Arg(0), flag.Arg(1), columns); err != nil {
		log.Fatal(err)
	}
}
