package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/kljensen/snowball"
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

// readfile returns the whole document at path as a string.
func readfile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func main() {
	book, err := readfile("harrypotter.txt")
	if err != nil {
		log.Fatal(err)
	}

	// stopwords := []string{
	// 	"the", "is", "an",
	// }

	// build vocallary
	// Tolower case and splin
	lowered := strings.ToLower(book)
	//  remove special characters
	r := strings.NewReplacer(".", "", "'", "", `"`, "", ",", "", "-", "", ";", "", "&", "", "?", "", "!", "", ":", "")
	cleaned := r.Replace(lowered)

	badOfWords := strings.Fields(cleaned)

	fmt.Printf("%T ", badOfWords)
	fmt.Println(len(badOfWords))
	vocab := make(map[string]bool)
	// stemming and add to vocab
	for _, word := range badOfWords {
		stemmed, err := snowball.Stem(word, "english", true)
		if err == nil {
			fmt.Println(stemmed) // Prints "accumul"
			vocab[stemmed] = true
		}

	}

	fmt.Println(vocab)
	fmt.Println(len(vocab))
	// unique := len(vocab)
	// stem and lemetize

	//  give each word a index

	fmt.Println(err)

}

// Rong's paper; derive the SGNS gradient by hand
