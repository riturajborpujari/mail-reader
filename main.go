package main

import (
	"fmt"
	"io"
	"mime/quotedprintable"
	"net/mail"
	"os"
	"path"
	"strings"
)

func listMailDir(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("Could not open directory: %s\n", err)
	}

	output := ""
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		filepath := path.Join(dir, entry.Name())
		file, err := os.Open(filepath)
		if err != nil {
			return "", fmt.Errorf("Could not open file: %s: %s\n", filepath, err)
		}
		defer file.Close()

		msg, err := mail.ReadMessage(file)
		if err != nil {
			return "", fmt.Errorf("Could not parse mail: %s: %s\n", filepath, err)
		}

		output += fmt.Sprintf("Filepath: %s\n", filepath)
		output += fmt.Sprintf("Subject : %s\n", msg.Header.Get("Subject"))
		output += fmt.Sprintf("From    : %s\n", msg.Header.Get("From"))
		output += fmt.Sprintf("Date    : %s\n", msg.Header.Get("Date"))
		output += fmt.Sprintf("To      : %s\n", msg.Header.Get("To"))
		output += "\n"
	}
	return output, nil
}

func readMail(filepath string) (string, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return "", fmt.Errorf("Could not open file: %s: %s\n", filepath, err)
	}
	defer file.Close()

	msg, err := mail.ReadMessage(file)
	if err != nil {
		return "", fmt.Errorf("Could not parse mail: %s: %s\n", filepath, err)
	}

	output := ""
	output += fmt.Sprintf("Subject : %s\n", msg.Header.Get("Subject"))
	output += fmt.Sprintf("From    : %s\n", msg.Header.Get("From"))
	output += fmt.Sprintf("Date    : %s\n", msg.Header.Get("Date"))
	output += fmt.Sprintf("To      : %s\n", msg.Header.Get("To"))

	if body, err := io.ReadAll(quotedprintable.NewReader(msg.Body)); err != nil {
		return "", fmt.Errorf("Could not read body: %s: %s\n", filepath, err)
	} else {
		bodyStr := string(body)
		boundaryMarker := bodyStr[0:strings.Index(bodyStr, "\n")]

		bodyContentStr := strings.Split(string(body), boundaryMarker)[1]
		output += fmt.Sprintf("%s", bodyContentStr)
	}
	return output, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "%s: Invalid Usage\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Usage: %s [[-l | --list MAILDIR] | [-m | --mail MAIL_FILEPATH]]\n", os.Args[0])
		os.Exit(1)
	}

	switch os.Args[1] {
	case "-m", "--mail":
		if len(os.Args) != 3 {
			fmt.Fprintf(os.Stdout, "Usage: %s [[-l | --list MAILDIR] | [-m | --mail MAIL_FILEPATH]]\n", os.Args[0])
			os.Exit(1)
		}
		if output, err := readMail(os.Args[2]); err != nil {
			fmt.Fprintf(os.Stdout, "ERROR: %s\n", err)
			os.Exit(1)
		} else {
			fmt.Printf("%s", output)
		}
	case "-l", "--list":
		if len(os.Args) != 3 {
			fmt.Fprintf(os.Stdout, "Usage: %s [[-l | --list MAILDIR] | [-m | --mail MAIL_FILEPATH]]\n", os.Args[0])
			os.Exit(1)
		}
		if output, err := listMailDir(os.Args[2]); err != nil {
			fmt.Fprintf(os.Stdout, "ERROR: %s\n", err)
			os.Exit(1)
		} else {
			fmt.Printf("%s", output)
		}
	case "-h", "--help":
		fmt.Fprintf(os.Stdout, "Usage: %s [[-l | --list MAILDIR] | [-m | --mail MAIL_FILEPATH]]\n", os.Args[0])
	default:
		fmt.Fprintf(os.Stderr, "Usage: %s [[-l | --list MAILDIR] | [-m | --mail MAIL_FILEPATH]]\n", os.Args[0])
		os.Exit(1)
	}
}
