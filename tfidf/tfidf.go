package main

import (
	"fmt"
	"math"

	countvectorization "go-word2vec/countvectorization"
)

// import the count vectorizer
// do count vector for each chapter

// what is tf idf
// build the entire algorithm
// tf-idf
// write code with 1/n

// then write with log

func main() {

	// how many chapters contain the word
	// counts has one row of word counts per chapter
	counts, vocab := countvectorization.CountChapters("harrypotter.txt")
	numChapters := float64(len(counts))

	// documentFrequency is the number of chapters that contain each word
	documentFrequency := make([]int, len(vocab))
	for _, chapter := range counts {
		for id, n := range chapter {
			if n > 0 {
				documentFrequency[id]++
			}
		}
	}

	totalFrequency := counts[0] // chapter 1

	tfIdf := []float64{}

	for i, val := range totalFrequency {
		tf := float64(val)
		idf := math.Log10(numChapters / float64(documentFrequency[i]))

		tfIdf = append(tfIdf, tf*idf)
	}

	fmt.Println(tfIdf)
}
