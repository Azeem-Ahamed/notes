package main

import (
"bufio"
"fmt"
"os"
"strconv"
"strings"
"notes/utilities"
)

var NotesRoot string = "./collections/"
var Collection string
var Notes []string
var Operation string
var Greeted bool

func main() {
	args := os.Args[1:]
	if len(args) < 1 {
		fmt.Println("Error: No collection name given! Invoke program with --help for instructions on usage.")
	} else if len(args) > 1 {
		fmt.Println("Error: Too many arguments supplied! Invoke progrm with --help for instructions on usage.")
	} else if (args[0] == "--help") || args[0] == "help" {
		fmt.Print("\033[H\033[2J")
		fmt.Println("\t::: Help page of Notes tool :::\n")
		fmt.Println("Notes tool is a tool for managing notes.\n\nUsage:  Invoke with a single argument for note collection name. ")
		fmt.Println("\tThe tool will ask for input in requested form and order.")
		if args[0] == "help" { fmt.Println("\n\nNote if you want to create a collection \"help\", please start the progrm with another name.") }
	} else {
		SetCollection(args[0])
		Operation = "0"
		mainMenu()
	}
}

func mainMenu() {
//1. Show notes. 2. Add a note. 3. Change collection 4. Delete a note. 5. Exit.
	for {
		Operation = RequestInput(Operation)[0]
		switch Operation {
		case "1":
			notesMenu()
		case "2":
			fileName := RequestInput("2")[0]
			utilities.AddNote(Collection, fileName)
			Operation = "0"
		case "3":
			SetCollection(RequestInput("3")[0])
			Notes = utilities.ShowNotes(Collection)
			if len(Notes) == 0 {
				notesMenu()
				continue
			}
			Operation = "0"
		case "4":
			Notes = utilities.ShowNotes(Collection)
                        Operation = getAsNumeric(RequestInput("4")[0])
                	if Operation == "-1" {
                        	fmt.Print("\033[H\033[2J")
                        	fmt.Println("Error: Input was malformed. Returning to menu...")
                        	bufio.NewReader(os.Stdin).ReadByte()
                        	Operation = "0"
               		}

	                i, err := strconv.Atoi(Operation)
        	        if err != nil {
                	        fmt.Println("FATAL: Command failed to parse! ", err, "\n\nProgram will exit...")
                        	bufio.NewReader(os.Stdin).ReadByte()
				os.Exit(-1)
			}
			if i == 0 {
                        	continue
			} else if (i > len(Notes)) {
                        	fmt.Print("\033[H\033[2J")
                      	 	fmt.Print("Error: Note ", i, " is out of bounds ... but you already knew that, didn't you? >;)")
                        	fmt.Print("\n\nPress Enter to return to previous menu...")
                	        bufio.NewReader(os.Stdin).ReadByte()
				Operation = "4"
				continue
        	        } else {
	                        fmt.Print("\033[H\033[2J")
				utilities.DeleteNote(Collection, Notes[i-1])
				Notes = utilities.ShowNotes(Collection)
				if len(Notes) == 0 {
					notesMenu()
					continue
				}
	                }
			Operation = "0"
		case "5":
			return
		}
	}
}

func notesMenu() {
	Notes = utilities.ShowNotes(Collection)
	Operation = RequestInput("1")[0]
	if len(Notes) < 1 {
		for {
			switch Operation{
			case "0":
				return
			case "1":
	                        fileName := RequestInput("2")[0]
        	                utilities.AddNote(Collection, fileName)
                	        Operation = "0"
				return
			case "2":
				os.RemoveAll(NotesRoot+Collection)
	                        SetCollection(RequestInput("3")[0])
        	                Notes = utilities.ShowNotes(Collection)
                	        if len(Notes) > 0 {
					Operation = "0"
                        	        return
                       		}
				Operation = RequestInput("1")[0]
			case "3":
				Operation = "5"
				return
			default:
				Operation = RequestInput("1")[0]
			}
		}
	} else {
		Operation = getAsNumeric(Operation)
		if Operation == "-1" {
			fmt.Print("\033[H\033[2J")
                        fmt.Println("Error: Input was malformed. Returning to menu...")
                        bufio.NewReader(os.Stdin).ReadByte()
			Operation = "0"
		}
		i, err := strconv.Atoi(Operation)
		if err != nil {
			fmt.Println("FATAL: Command failed to parse! ", err, "\n\nProgram will exit...")
			bufio.NewReader(os.Stdin).ReadByte()
                        os.Exit(-1)
		}

		Operation = "0"
		if i == 0 {
			return
		} else if (i > len(Notes)) {
			fmt.Print("\033[H\033[2J")
			fmt.Print("Error: Note out of bounds!")
                        fmt.Print("\n\nPress Enter to return to previous menu...")
                        bufio.NewReader(os.Stdin).ReadByte()
		} else {
			fmt.Print("\033[H\033[2J")
			fmt.Print(utilities.ShowNote(Collection, Notes[i-1]))
			fmt.Print("\n\nPress Enter to return to previous menu...")
			bufio.NewReader(os.Stdin).ReadByte()
		}
		return
	}
}

func SetCollection(newName string) {
	Collection = ValidateInput(newName)
	if rune(Collection[0]) == '[' {
		Collection = RequestInput("0")[0]
	}

	_, err := os.Stat(NotesRoot+Collection)
    	if err != nil {
		err = os.MkdirAll(NotesRoot+Collection, os.ModePerm)
		if err != nil {
			fmt.Print("\033[H\033[2J") // Clear screen
			fmt.Printf("FATAL: Could not create directory @: %v\nRetrieved error: %v\n\nProgram will quit.\n", NotesRoot+Collection, err)
			bufio.NewReader(os.Stdin).ReadByte()
			os.Exit(-1)
		}
	}
}

//Internal usage: supply a number as a string to set predefined string-based requests or write custom request.
func RequestInput(req string) []string {
	reader := bufio.NewReader(os.Stdin)
	currReq := ""
	if len(req) < 3 {
		switch req{
		case "--":	//Fatal error - Tries exiting program.
			fmt.Print("\033[H\033[2J") // Clear screen
			fmt.Printf("FATAL: Could not create directory @: %v\nRetrieved error: %v\n\nProgram will quit.\n")
			bufio.NewReader(os.Stdin).ReadByte()
			os.Exit(-1)
		case "-1":	//Invalid collection name.
			currReq = "Error: Invalid collection name given!\nPlease insert collection name in alphanumerics and underscores only:"
		case "0":	//Main menu when collection name is valid.
			currReq = "Current collection: " + Collection + "\n\nSelect operation:\n1. Show notes.\n2. Add a note.\n3. Change collection.\n4. Delete a note.\n5. Exit."
			if !Greeted {
				currReq = "Welcome, user of the notes tool!\n\n" + currReq
				Greeted = true
			}
		case "1":
			currReq = "\n000 [CANCEL]"
			for i, s := range Notes { currReq += fmt.Sprintf("\n%03v %v", strconv.Itoa(i+1), PrettifyString(s)) }
			if len(Notes) < 1 {
				currReq = "No notes is collection.\n\n1. Add note.\n2. Remove collection.\n3. Exit."
			} else {
				currReq = "Select from notes in collection: " + currReq
			}
		case "2":
			currReq = "Enter name for your note in this collection"
		case "3":
			currReq = "Enter collection name to change into (alphanumeric and spaces/underscores only):"
		case "4":
			currReq = "000 [CANCEL]"
			for i, s := range Notes { currReq += fmt.Sprintf("\n%03v %v", strconv.Itoa(i+1), PrettifyString(s)) }
                        if len(Notes) < 1 {
                                currReq = "No notes is collection.\n\n1. Add note.\n2. Remove collection.\n3. Exit."
                        } else {
                                currReq = currReq + "\n\nEnter the number of note to remove or 0 to cancel:"
			}
		case "5":
			os.Exit(0)
		default:
			fmt.Println("Error: Invalid request id supplied: ", req, " - Program will exit...")
			bufio.NewReader(os.Stdin).ReadByte()
			os.Exit(-1)
		}
		currReq += "\n>"
	}

	for {
		fmt.Print("\033[H\033[2J") // Clear screen
		fmt.Print(currReq)
		input, _ := reader.ReadString('\n')
		input = ValidateInput(strings.TrimSpace(input))
		if input != "[INVALID INPUT]" { return []string{input} }
	}
}

//Replaces spaces from a string with underscores and removes other non-alphanumeric characters.
func ValidateInput(str string) string {
	var rtn []rune

	for _, r := range []rune(str) {
		//Accept alphanumerics and '_'
		if ((r >= '0' && r <= '9') || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r == '_')){
			rtn = append(rtn, r)
		//Handle spaces by appending as '_'
		} else if (r == ' ') {
			rtn = append(rtn, '_')
		}
	}

	if len(rtn) < 1 { return "[INVALID INPUT]" }
	return string(rtn)
}

//Replaces underscores from a string with spaces.
func PrettifyString(str string) string {
	var rtn []rune

	for _, r := range []rune(str) {
		if (r == '_') { r = ' ' }
		rtn = append(rtn, r)
	}

	return string(rtn)
}


//Remove all non-numeric characters.
func getAsNumeric(str string) string {
	var rtn []rune

	for _, r := range []rune(str) {
		if (r >= '0' && r <= '9') {
			rtn = append(rtn, r)
		}
	}

	if len(rtn) == 0 { return "-1" }
	return string(rtn)
}
