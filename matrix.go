package main

import (
	"encoding/binary"
	"errors"
)

type connections struct {
	rows, columns []uint16
	width, height uint32
}

func shrinkMatrix(b []byte) ([]byte, connections, error) {
	const cell, sizes = 2, 4
	if len(b) < sizes {
		return nil, connections{}, errors.New("not a MeCab matrix")
	}
	width, height := int(binary.LittleEndian.Uint16(b)), int(binary.LittleEndian.Uint16(b[2:]))
	cells := b[sizes:]
	if len(cells) != width*height*cell {
		return nil, connections{}, errors.New("not a MeCab matrix")
	}
	rows, keptRows := unique(height, func(row int) []byte { return cells[row*width*cell:][:width*cell] })
	columns, keptColumns := unique(width, func(column int) []byte {
		c := make([]byte, 0, len(keptRows)*cell)
		for _, row := range keptRows {
			at := (row*width + column) * cell
			c = append(c, cells[at:at+cell]...)
		}
		return c
	})
	out := make([]byte, 0, sizes+len(keptRows)*len(keptColumns)*cell)
	out = binary.LittleEndian.AppendUint16(out, uint16(len(keptColumns)))
	out = binary.LittleEndian.AppendUint16(out, uint16(len(keptRows)))
	for _, row := range keptRows {
		for _, column := range keptColumns {
			at := (row*width + column) * cell
			out = append(out, cells[at:at+cell]...)
		}
	}
	return out, connections{rows, columns, uint32(len(keptColumns)), uint32(len(keptRows))}, nil
}

func unique(n int, line func(int) []byte) (numbers []uint16, kept []int) {
	seen := map[string]uint16{}
	for i := range n {
		key := string(line(i))
		number, ok := seen[key]
		if !ok {
			number = uint16(len(kept))
			seen[key] = number
			kept = append(kept, i)
		}
		numbers = append(numbers, number)
	}
	return numbers, kept
}
