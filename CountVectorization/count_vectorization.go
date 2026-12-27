package main

import (
	"bufio"
	"io"
	"os"
)

// take from page 12 to 50 in the harrypotter.pdf

// define what is count vectorization

// Count vectorization converts a collection of text documents into a matrix
// of word counts.
//
// Problem: machine learning algorithms need fixed-length numeric input, but
// text is unstructured and varies in length.
//
// Given N documents, build a vocabulary V of unique tokens and return an
// N x |V| matrix X, where X[i][j] is the number of times word j appears in
// document i. Words not seen while building the vocabulary are ignored.

// character based tokanisation

// simple - stemmer and lemmetizor

// tf-idf
// write code without 1/n
// then write with log
// word2vec
// glove
// worrd anologies - find anologies and nearist neighbours

func readfile() {

	// open input file
	fi, err := os.Open("harrypotter.txt")
	if err != nil {
		panic(err)
	}
	// close fi on exit and check for its returned error
	defer func() {
		if err := fi.Close(); err != nil {
			panic(err)
		}
	}()
	// make a read buffer
	r := bufio.NewReader(fi)

	// open output file
	fo, err := os.Create("output.txt")
	if err != nil {
		panic(err)
	}
	// close fo on exit and check for its returned error
	defer func() {
		if err := fo.Close(); err != nil {
			panic(err)
		}
	}()
	// make a write buffer
	w := bufio.NewWriter(fo)

	// make a buffer to keep chunks that are read
	buf := make([]byte, 1024)
	for {
		// read a chunk
		n, err := r.Read(buf)
		if err != nil && err != io.EOF {
			panic(err)
		}
		if n == 0 {
			break
		}

		// write a chunk
		if _, err := w.Write(buf[:n]); err != nil {
			panic(err)
		}
	}

	if err = w.Flush(); err != nil {
		panic(err)
	}

}

func main() {
	readfile()
}

// Rong's paper; derive the SGNS gradient by hand
