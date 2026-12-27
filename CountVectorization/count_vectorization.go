package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/kljensen/snowball"
)

//  Count vectorization

// Count vectorization converts a collection of text documents into a matrix of word counts.
// Problem: machine learning algorithms need fixed-length numeric input, but
// text is unstructured and varies in length.
//
// Given N documents, build a vocabulary V of unique tokens and return an
// N x |V| matrix X, where X[i][j] is the number of times word j appears in
// document i. Words not seen while building the vocabulary are ignored.

// readfile returns the whole document at path as a string.
func readfile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func stem(word string) (string, error) {
	stemmed, err := snowball.Stem(word, "english", true)
	if err != nil {
		return "", err
	}
	return stemmed, nil
}

func clean(book string) (string, error) {
	// Tolower case and splin
	lowered := strings.ToLower(book)
	//  remove special characters
	r := strings.NewReplacer(".", "", "'", "", `"`, "", ",", "", "-", "", ";", "", "&", "", "?", "", "!", "", ":", "")
	cleaned := r.Replace(lowered)

	return cleaned, nil
}

func main() {
	book, err := readfile("harrypotter.txt")
	if err != nil {
		log.Fatal(err)
	}

	// build vocallary
	cleaned, err := clean(book)
	badOfWords := strings.Fields(cleaned)

	vocab := make(map[string]bool)
	// stemming and add to vocab
	for _, word := range badOfWords {
		stemmed, err := stem(word)
		if err == nil {
			vocab[stemmed] = true
		}

	}

	//  give each word a index
	count := 0
	indexed := make(map[string]int)
	for word := range vocab {
		indexed[word] = count
		count++
	}

	// vectorize a sentence
	sentence := "He turned away from Uncle Vernon to survey Harry"
	pieces := strings.Split(sentence, " ")
	// sparse array of counts: one position per vocab word, mostly zeros
	sparse := make([]int, len(vocab))
	for _, word := range pieces {
		stemmed, err := stem(word)
		if err != nil {
			fmt.Print(err)
		}
		// skip words that are not in vocab
		if i, ok := indexed[stemmed]; ok {
			sparse[i]++
		}
	}

	fmt.Println(sparse)
	fmt.Println("vocab:", len(vocab), "array:", len(sparse))
	for i, n := range sparse {
		if n > 0 {
			fmt.Printf("sparse[%d] = %d\n", i, n)
		}
	}

}
