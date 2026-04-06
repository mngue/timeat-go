package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: timeat <city>\n\nExamples:\n  timeat utc\n  timeat New York\n  timeat Tokyo\n  timeat Los Angeles\n  timeat washington dc\n")
		os.Exit(1)
	}

	location := strings.Join(os.Args[1:], " ")

	tzName, foundCity, err := resolveTimezone(location)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	loc, err := time.LoadLocation(tzName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	now := time.Now().In(loc)
	fmt.Printf("Location: %s\n", foundCity)
	fmt.Printf("12-hour:  %s\n", now.Format("3:04:05 PM"))
	fmt.Printf("24-hour:  %s\n", now.Format("15:04:05"))
}
