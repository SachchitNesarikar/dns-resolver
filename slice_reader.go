package main

import (
	"bufio"
	"io"
	"os"
)

func AppendStrings(slice []string, elems ...string) []string {
	curr := len(slice)
	tot := curr + len(elems)
	
	if tot > cap(slice) {
		nc := tot * 3 / 2 + 1
		ns := make([]string, tot, nc)
		copy(ns, slice)
		slice = ns
	}

	slice = slice[:tot]
	copy(slice[curr:], elems)
	return slice
}

func ReadLines(transform func(string) string) []string {
	reader := bufio.NewReader(os.Stdin)
	var result []string

	for {
		rawLine, _, err := reader.ReadLine()
		if err == io.EOF {
			break
		} else if err != nil {
			panic(err)
		}

		res := transform(string(rawLine))
		if len(res) > 0 {
			result = AppendStrings(result, res)
		}
	}

	return result
}
