package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Todo struct {
	Title       string
	Description string
}

type Note struct {
	Title       string
	Description string
}

type saver interface {
	SaveTodoLocally()
}

func main() {
	TodoTitle := getUserInput("Todo title: ")
	TodoDescription := getUserInput("Todo content: ")

	fmt.Printf("Your Todo titled %v has the following content: \n", TodoTitle)
	fmt.Println(TodoDescription)

	newTodo := Todo{
		Title:       TodoTitle,
		Description: TodoDescription,
	}

	newNote := Note{
		Title:       TodoTitle,
		Description: TodoDescription,
	}

	saveData(newTodo)
	saveData(newNote)
	// SaveTodoLocally(newNote)
}

func getUserInput(info string) string {
	fmt.Print(info)
	reader := bufio.NewReader(os.Stdin)
	inputText, err := reader.ReadString('\n')

	if err != nil {
		return ""
	}

	inputText = strings.TrimSuffix(inputText, "\n")
	inputText = strings.TrimSuffix(inputText, "\r")

	fmt.Println()
	return inputText
}

func (todo Todo) SaveTodoLocally() {
	jsonData, _ := json.Marshal(todo)
	os.WriteFile("todos.json", jsonData, 0644)
}

func (note Note) SaveTodoLocally() {
	jsonData, _ := json.Marshal(note)
	os.WriteFile("notes.json", jsonData, 0644)
}

func saveData(data saver) {
	data.SaveTodoLocally()
}
