# ascii-art

A command-line tool that renders text as large ASCII art banners using customizable font styles.

## Overview

`ascii-art` takes a string and prints it to the terminal using one of three built-in banner styles. It supports multi-line output via the `\n` escape sequence and validates input to ensure only printable ASCII characters are used.

## Usage

```bash
go run . "<string>" [--banner=<style>]
```

### Arguments

| Argument | Required | Description |
|---|---|---|
| `<string>` | ✅ | The text to render as ASCII art |
| `--banner=<style>` | ❌ | Banner font style (default: `standard`) |

### Available Banner Styles

| Style | Flag |
|---|---|
| Standard | `--banner=standard` |
| Shadow | `--banner=shadow` |
| Thinkertoy | `--banner=thinkertoy` |

## Examples

**Basic usage — default `standard` style:**
```bash
go run . "Hello"
```
```
 _    _        _  _
| |  | |      | || |
| |__| |  ___ | || |  ___
|  __  | / _ \| || | / _ \
| |  | ||  __/| || || (_) |
|_|  |_| \___||_||_| \___/
```

---

**Shadow style:**
```bash
go run . "Hello" --banner=shadow
```
```
                               
_|    _|          _| _|        
_|    _|   _|_|   _| _|   _|_| 
_|_|_|_| _|_|_|_| _| _| _|    
_|    _| _|       _| _| _|     
_|    _|   _|_|_| _| _|   _|_|_|
```

---

**Thinkertoy style:**
```bash
go run . "Hello" --banner=thinkertoy
```
```
o  o     o o
|  |     | |
O--O o-o | | o-o
|  | |-' | | | |
o  o o-o o o o-o
```

---

**Multi-line output using `\n`:**
```bash
go run . "Hello\nWorld"
```
```
 _    _        _  _
| |  | |      | || |
| |__| |  ___ | || |  ___
|  __  | / _ \| || | / _ \
| |  | ||  __/| || || (_) |
|_|  |_| \___||_||_| \___/

 _    _                _      _
| |  | |              | |    | |
| |  | |  ___   _ __  | |  __| |
| |/\| | / _ \ | '__| | | / _` |
\  /\  /| (_) || |    | || (_| |
 \/  \/  \___/ |_|    |_| \__,_|
```

---

**Numbers and symbols:**
```bash
go run . "Hi 2 U!" --banner=standard
```

---

**Empty segment between `\n\n` prints a blank line:**
```bash
go run . "One\n\nTwo"
# Renders "One", then a blank line, then "Two"
```

## Input Validation

- Only printable ASCII characters are accepted (space `0x20` through tilde `0x7E`).
- The `\n` sequence (two characters: backslash + n) is treated as a line break.
- Any character outside the printable ASCII range will produce an error and exit.

## Project Structure

```
.
├── main.go
├── standard.txt     # Standard banner font file
├── shadow.txt       # Shadow banner font file
└── thinkertoy.txt   # Thinkertoy banner font file
```

### Banner File Format

Each banner file contains every printable ASCII character (` ` through `~`) rendered in 8-row tall ASCII art. Characters are stored sequentially, with a blank separator line between each, making each character entry exactly 9 lines (1 blank + 8 art rows).

## Requirements

- [Go](https://go.dev/) 1.22 or later (uses `range` over integers)
- Banner `.txt` files must be present in the working directory

## Running

```bash
git clone https://github.com/abdoalrefaie/ascii-art.git 
cd ascii-art
go run . "your text here"
```

## Error Handling

| Scenario | Output |
|---|---|
| Wrong number of arguments | Usage instructions |
| Unknown or malformed flag | Usage instructions |
| Non-printable ASCII character in input | `Error: please use only printable ASCII characters (space to ~)` |
| Missing or unreadable banner file | `Error: could not read banner file — <details>` |
| Empty banner file | `Error: The banner file is empty` |
