# Go Reloaded

## Description

Go Reloaded is a command-line text processing program written in Go. It reads text from an input file, applies a series of formatting and conversion rules, and writes the modified text to an output file.

The project demonstrates string manipulation, file handling, parsing, and text transformation using the Go standard library.

---

## Features

The program supports the following transformations:

### Number Conversions

- `(hex)` converts the previous hexadecimal number to decimal.

**Example**

Input:

```
1E (hex)
```

Output:

```
30
```

---

- `(bin)` converts the previous binary number to decimal.

**Example**

Input:

```
1010 (bin)
```

Output:

```
10
```

---

### Case Modifications

#### `(up)`

Converts the previous word to uppercase.

Input:

```
hello (up)
```

Output:

```
HELLO
```

---

#### `(low)`

Converts the previous word to lowercase.

Input:

```
HELLO (low)
```

Output:

```
hello
```

---

#### `(cap)`

Capitalizes the previous word.

Input:

```
john (cap)
```

Output:

```
John
```

---

### Multiple Word Modifiers

The modifiers can also affect multiple previous words.

Examples:

Input:

```
this is amazing (up, 2)
```

Output:

```
this IS AMAZING
```

Input:

```
THIS IS AMAZING (low, 3)
```

Output:

```
this is amazing
```

Input:

```
john doe smith (cap, 2)
```

Output:

```
john Doe Smith
```

---

### Punctuation Formatting

Removes unnecessary spaces before punctuation and ensures proper spacing after punctuation.

Input:

```
Hello , world !
```

Output:

```
Hello, world!
```

Input:

```
Wait ... what ?
```

Output:

```
Wait... what?
```

---

### Apostrophe Handling

Correctly joins apostrophes with surrounding words.

Input:

```
I ' m happy .
```

Output:

```
I'm happy.
```

Input:

```
' Hello '
```

Output:

```
'Hello'
```

---

### Article Correction

Automatically replaces **a** with **an** when the following word begins with a vowel or silent **h**.

Input:

```
a apple
```

Output:

```
an apple
```

Input:

```
a hour
```

Output:

```
an hour
```

---

## Project Structure

```
go-reloaded/
│
├── main.go
├── input.txt
├── output.txt
├── README.md
└── process/
    ├── hex.go
    ├── binary.go
    ├── uppercase.go
    ├── lowercase.go
    ├── capitalize.go
    ├── punctuation.go
    └── article.go
```

## Requirements

- Go 1.25

---

## Installation

Clone the repository:

```bash
git clone <https://github.com/Tundeakinbami-dev/strings-manipulation.git>
```

Move into the project directory:

```bash
cd go-reloaded
```

---

## Usage

Run the program using:

```bash
go run . input.txt output.txt
```

Where:

- `input.txt` is the source file.
- `output.txt` is the generated file.

Example:

```bash
go run . sample.txt result.txt
```

---

## Example

### Input (`input.txt`)

```
1E (hex)
1010 (bin)
hello (up)
HELLO (low)
john (cap)
I ' m a honest person .
```

### Output (`output.txt`)

```
30
10
HELLO
hello
John
I'm an honest person.
```

---

## Error Handling

The program validates:

- Missing command-line arguments
- Invalid hexadecimal values
- Invalid binary values
- Invalid modifier syntax
- File reading errors
- File writing errors

Appropriate error messages are displayed when an error occurs.

---

## Concepts Used

- File I/O
- Strings package
- Rune iteration
- Slices
- Command-line arguments
- Functions
- Error handling

---

## Learning Outcomes

Through this project you will practice:

- Parsing structured text
- Building reusable functions
- String manipulation
- Working with files
- Writing clean Go code
- Organizing a Go project

---

## Author

Abidemi Babatunde
