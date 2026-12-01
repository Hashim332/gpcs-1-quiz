package main

import (
	"io"
	"fmt"
	"encoding/csv"
	"os"
	"log"
	"bytes"
	"flag"
	"time"
)

func buildMapFromCSV(fileName string) map[string]string {
	in, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatal("Couldn't read file: " + fileName, err)
	}

	r := csv.NewReader(bytes.NewReader(in))

	m := make(map[string]string)
	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}

		m[record[0]] = record[1]
	}

	return m
}

func getFlags() (string, int) {
	quizName := flag.String("fileName", "./problems.csv", "Enter the full filepath of the quiz you'd like to attempt")
	quizTimer := flag.Int("timer", 30 , "Enter the length of the quiz timer in seconds")
	flag.Parse()
	return *quizName, *quizTimer
}

func endQuiz(correctAns int, quizLength int, quitQuiz chan bool) func() {
	return func() {
		fmt.Println("\nQuiz over! You got", correctAns, "out of", quizLength, "correct")
		quitQuiz <- true
	}
}

func main() {
	quizName, quizTimer := getFlags()
	questionMap := buildMapFromCSV(quizName)
	var userAns string
	var correctAns int
	quizLength := len(questionMap)
	quitQuiz := make(chan bool)

	fmt.Println("\n")
	fmt.Println("     QUIZ GAME: \n \n")
	fmt.Println("Time to complete quiz:", quizTimer)
	fmt.Println("Press a key to get started")
	fmt.Scanln()
	time.AfterFunc(time.Duration(quizTimer) * time.Second, endQuiz(correctAns, quizLength, quitQuiz))

	for k, v := range questionMap {
		fmt.Println(k)

		fmt.Printf("Enter your answer: ")
		fmt.Scan(&userAns)
		fmt.Printf("\n")
		
		if userAns == v {
			correctAns++
		}
	}
	
	for {
		select {
			case <- quitQuiz:
				fmt.Println("You got", correctAns, "out of", quizLength, "correct" )
				os.Exit(0)
			}
    }
	
	}
