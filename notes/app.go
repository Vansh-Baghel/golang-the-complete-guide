package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Note struct {
	Title string
	Description string
}

func main () {
	noteTitle := getUserInput("Note title: ")
	noteDescription := getUserInput("Note content: ")

	fmt.Printf("Your note titled %v has the following content: \n", noteTitle)
	fmt.Println(noteDescription)

	newNote := Note {
		Title: noteTitle,
		Description: noteDescription,
	}

	saveNoteLocally(newNote)
}

func getUserInput(info string) (string) {
	fmt.Print(info)
	reader := bufio.NewReader(os.Stdin)
	inputText, err := reader.ReadString('\n')

	if (err != nil) {return ""}

	inputText = strings.TrimSuffix(inputText, "\n")
	inputText = strings.TrimSuffix(inputText, "\r")

	fmt.Println()
	return inputText
}

func saveNoteLocally(note Note) {
	jsonData, _ := json.Marshal(note)
	os.WriteFile("notes.json", jsonData, 0644)
}

