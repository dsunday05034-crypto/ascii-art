# ASCII-ART

A robust Go implementation of a terminal-based graphic representation tool. This program converts input strings into stylized ASCII art using specified banner templates, strictly following the logic required for handling printable ASCII characters and complex newline sequences.

## 📖 How It Works

The program functions by mapping characters from the input string to their corresponding 8-line tall graphical representations stored in external banner files (e.g., `standard.txt`).

### The Mapping Logic

Since banner files are formatted with each character occupying 9 lines (8 lines of art + 1 separator newline), the code calculates the exact starting position for any character:

1. **Index Calculation:** `index := int(char) - startASCII` (Aligns the ASCII value with the banner file starting at the space character).
2. **Line Offset:** `startLine := topOffset + index * 9` (Skips the initial file newline and jumps to the target character block).

### Handling Newlines

The project features specialized logic to handle both literal characters and the `\n` escape sequence:

* **Sequential Newlines:** If the input consists only of newlines (e.g., `\n\n\n`), the program outputs the exact number of empty lines required.
* **Mixed Input:** When text is split by a newline (e.g., `Hello\nThere`), the program renders the full 8-line ASCII block for "Hello", followed by a newline, then the 8-line block for "There".

---

## 🛠 Features

* **Standard Compliance:** Built using only Go standard library packages (`os`, `fmt`, `bufio`, `io`, `strings`).
* **Data Manipulation:** Efficient string processing using `strings.Builder` to minimize memory allocations.
* **Character Validation:** Filters out non-printable ASCII characters (outside the 32–126 range) to prevent crashes.
* **Banner Versatility:** Designed to work with `standard.txt`, `shadow.txt`, and `thinkertoy.txt`.

---

## 💻 Usage

Run the program by passing a string as an argument. Use quotes for strings containing spaces or escape sequences.

```bash
go run . "Hello\nWorld"

```

### Academic Requirements Met:

* **Empty String:** `go run . ""` returns nothing.
* **Single Newline:** `go run . "\n"` returns a single blank line.
* **Piping:** Compatible with `cat -e` to verify trailing spaces and line breaks.

---

## 🧪 Testing

The project includes a table-driven unit test suite to ensure consistent output across various edge cases.

To execute tests:

```bash
go test -v

```

The tests validate:

* Correct line counts for newline-only inputs.
* Proper file handling and error reporting for missing banners.
* Visual integrity of generated ASCII blocks.

---

## 📂 Project Structure

- **main.go**: Entry point; handles CLI arguments and final output.
- **printascii.go**: Core engine that maps characters to ASCII art blocks.
- **readfile.go**: Utility functions for interacting with the banner files.
- **main_test.go**: Test suite for validating logic and edge cases.
- **standard/shadow/thinkertoy.txt**: Graphical template files.