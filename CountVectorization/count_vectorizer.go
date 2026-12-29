package countvectorization

import (
	"fmt"
	"log"
	"os"
	"slices"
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

func buildVocab(tokens []string) (map[string]int, error) {
	// sort the words and drop duplicates
	words := slices.Clone(tokens) // copy, so the caller's tokens keep their order
	slices.Sort(words)
	words = slices.Compact(words)

	//  give each word a number, starting at 0
	vocab := make(map[string]int, len(words))
	for id, word := range words {
		vocab[word] = id
	}

	return vocab, nil
}

func fit(sentence string, vocab map[string]int) ([]int, error) {
	tokens, _ := tokenize(sentence)
	sparse := make([]int, len(vocab)) // sparse[id] is the count

	for _, word := range tokens {
		// skip words that are not in vocab (tokenize has already stemmed them)
		if id, ok := vocab[word]; ok {
			sparse[id]++
		}
	}

	return sparse, nil

}

func Count_vectorizer(document_path string) []int {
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
	vocab, err := buildVocab(tokens)
	if err != nil {
		fmt.Println("unable to build vocab")
	}

	// vectorize a sentence

	sentence, err := readfile(document_path)
	sparse, err := fit(sentence, vocab)

	// fmt.Println("vocab:", len(vocab), "array:", len(sparse))
	// for id, n := range sparse {
	// 	if n > 0 {
	// 		fmt.Printf("id %d = %d (%s)\n", id, n, vocabArr[id])
	// 	}
	// }

	return sparse
}

// CountChapters splits the book into chapters and returns one row of word
// counts per chapter, plus the vocabulary (word -> id).
func CountChapters(path string) ([][]int, map[string]int) {
	book, err := readfile(path)
	if err != nil {
		log.Fatal(err)
	}

	// everything before the first heading is the title page, so skip it
	chapters := strings.Split(book, "- CHAPTER ")[1:]

	// build the vocab from the chapters only, so every word is in at least one
	tokens, err := tokenize(strings.Join(chapters, "\n"))
	if err != nil {
		log.Fatal(err)
	}
	vocab, err := buildVocab(tokens)
	if err != nil {
		log.Fatal(err)
	}

	counts := [][]int{}
	for _, chapter := range chapters {
		row, err := fit(chapter, vocab)
		if err != nil {
			log.Fatal(err)
		}
		counts = append(counts, row)
	}

	return counts, vocab
}
