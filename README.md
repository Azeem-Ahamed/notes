# notes
# Notes Tool (Go CLI Application)

## Overview

The Notes Tool is a command-line application written in Go that allows users to manage text-based notes organized into collections.  
Each collection represents a separate group of notes, and users can interact with these collections through a menu-driven interface.

The tool is interactive and continues running until the user explicitly exits from the menu.

---

## What the Tool Does

The Notes Tool provides the following functionality:

- Create and manage **note collections**
- Display notes within a collection
- Add new notes to a collection
- Remove notes or entire collections
- Switch between different collections during runtime

Each operation is performed through a textual menu, and after completing an operation, the user is returned to the menu.

---

## Usage

### Starting the Program

The tool must be started with **exactly one command-line argument**, which represents the name of the note collection.

```bash
go run main.go MyCollection

Menu Operations

After launching the tool with a valid collection name, the user is greeted and presented with the main menu:
1. Show notes 
2. Add a note
3. Change collection
4. Delete a note
5. Exit


### Example of Workflow

1. Start the tool with command: 
    go run main.go WorkNotes
2.  Add a note: 
    . Select option 2
    . Enter the name of the note
3. Display note :
    . Select option 1
    . Notes are displayed with numbered entries
4. Change collection :
    . Select option 3
    . Enter a new collection name
5. Exit
    . Select option 5

After each action, the tool returns to the menu until the user chooses to exit.

### Data Storage

##Directory Structure

collections/
├── WorkNotes/
│   ├── Meeting_Notes.txt
│   └── TODO_List.txt
├── Personal/
│   └── Shopping_List.txt

Storage Details

    . Collections are directories created automatically if they do not exist
    . Notes are stored as files, where the file name represents the note name
    . Removing a collection deletes its entire directory and all contained notes
Rush02 - Notes taking CLI-tool