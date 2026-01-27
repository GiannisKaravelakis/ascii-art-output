# ASCII Art Output

A simple Go program that generates ASCII art from text input using predefined banner styles.

## Features

- Convert text to ASCII art
- Support for multiple banner styles: standard, shadow, and thinkertoy
- Output to console or save to a file
- Handles newlines in input text

## Installation

1. Ensure you have Go installed on your system.
2. Clone or download this repository.
3. Navigate to the project directory.

## Usage

Run the program from the command line:

```bash
go run ./cmd [OPTION] [STRING] [BANNER]
```

### Examples

- Print ASCII art to console:
  ```bash
  go run ./cmd "Hello World" standard
  ```

- Save ASCII art to a file:
  ```bash
  go run ./cmd --output=output.txt "Hello World" shadow
  ```

- Use a different banner:
  ```bash
  go run ./cmd "Test" thinkertoy
  ```

### Options

- `--output=<fileName.txt>`: Specify a file to save the output instead of printing to stdout.

### Banners

- `standard`: Default banner style.
- `shadow`: Shadowed text effect.
- `thinkertoy`: Thinkertoy font style.

If no banner is specified, `standard` is used by default.

## Input Requirements

- The input string must contain only printable ASCII characters (from space to tilde: ` ` to `~`).
- Newlines in the input are supported and will be rendered accordingly.

## Error Handling

The program will exit with an error message for:
- Invalid number of arguments
- Unsupported banner options
- Non-printable characters in input
- File I/O errors

## Project Structure

- `cmd/main.go`: Main entry point
- `internal/`: Internal packages for file I/O, dictionary creation, and transformation
- `data/`: Banner files (standard.txt, shadow.txt, thinkertoy.txt)

## License
- Licensed under the MIT License. See the [`LICENSE`](LICENSE) file for details.