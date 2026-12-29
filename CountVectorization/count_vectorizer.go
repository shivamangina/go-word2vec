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

func tokenize(book string) ([]string, error) {
	// Tolower case and splin
	lowered := strings.ToLower(book)
	//  remove special characters
	r := strings.NewReplacer(".", "", "'", "", `"`, "", ",", "", "-", "", ";", "", "&", "", "?", "", "!", "", ":", "")
	cleaned := r.Replace(lowered)

	badOfWords := strings.Fields(cleaned)
	tokens := []string{}

	// stemming and add to vocab
	for _, word := range badOfWords {
		stemmed, err := stem(word)
		if err == nil {
			tokens = append(tokens, stemmed)

		}

	}

	return tokens, nil

}

func buildVocab(tokens []string) (map[string]int, []string, error) {
	//  give each word a number, starting at 0
	count := 0
	vocab := make(map[string]int)
	vocabArr := []string{} // vocabArr[id] is the word
	for _, word := range tokens {
		if _, ok := vocab[word]; !ok {
			vocab[word] = count
			vocabArr = append(vocabArr, word)
			count++
		}

	}

	return vocab, vocabArr, nil

}

func fit(sentence string, vocab map[string]int) ([]int, error) {
	tokens, _ := tokenize(sentence)
	sparse := make([]int, len(vocab)) // sparse[id] is the count

	fmt.Println(tokens)

	for _, word := range tokens {
		// skip words that are not in vocab (tokenize has already stemmed them)
		if id, ok := vocab[word]; ok {
			sparse[id]++
		}
	}

	return sparse, nil

}

func main() {
	book, err := readfile("harrypotter.txt")
	if err != nil {
		log.Fatal(err)
	}

	// tokenize
	tokens, err := tokenize(book)
	if err != nil {
		fmt.Println("unable to tokenize")
	}

	// build vocab
	vocab, vocabArr, err := buildVocab(tokens)
	if err != nil {
		fmt.Println("unable to build vocab")
	}

	// vectorize a sentence
	sentence := "He turned away from Uncle Vernon to survey Harry and turned me up"
	sparse, err := fit(sentence, vocab)

	fmt.Println("vocab:", len(vocab), "array:", len(sparse))
	for id, n := range sparse {
		if n > 0 {
			fmt.Printf("id %d = %d (%s)\n", id, n, vocabArr[id])
		}
	}

}
