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

func statusUpdate() string { return "" }

func main() {
	quizName, quizTimer := getFlags()
	questionMap := buildMapFromCSV(quizName)
	var userAns string
	var correctAns int

	fmt.Println("\n")
	fmt.Println("     QUIZ GAME: \n \n")

	// how I think I can setup an inline timer:
	// time remaining below question statement
	// use /r to update the timer 
	// in next loop iteration,
	
	// set up ticker channel
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop() // defer its stop
	done := make(chan bool)
	go func () {
		time.Sleep(time.Duration(quizTimer) * time.Second)
		done <- true
	}()

	for k, v := range questionMap {
		fmt.Println(k)
		for {
			select {
			case <- done: 
				fmt.Println("Done!")
				return

			case t := <- ticker.C:
				fmt.Println("Current time %d",  t)
				}
			}

		fmt.Printf("Enter your answer: ")
		fmt.Scan(&userAns)
		fmt.Printf("\n")
		

		if userAns == v {
			correctAns++
		}
	}

	fmt.Println("You got", correctAns, "out of", len(questionMap), "correct" )
}
