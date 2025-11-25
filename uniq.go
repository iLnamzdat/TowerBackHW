package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func collectCountsAndCache(in io.Reader, tmp *os.File, opts Options) (map[string]int, error) {
	counts := make(map[string]int)
	writer := bufio.NewWriter(tmp)
	scanner := bufio.NewScanner(in)

	for scanner.Scan() {
		line := scanner.Text()
		key := preprocess(line, opts)
		counts[key]++

		_, err := writer.WriteString(line + "\t" + key + "\n")
		if err != nil {
			return nil, err
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	err := writer.Flush()
	return counts, err
}

func outputFilteredUniqueLines(tmp *os.File, out io.Writer, counts map[string]int, opts Options) error {
	writer := bufio.NewWriter(out)
	scanner := bufio.NewScanner(tmp)
	printed := make(map[string]bool)

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			return fmt.Errorf("Некорректный формат во временном файле!")
		}
		origLine := parts[0]
		key := parts[1]
		count := counts[key]

		if opts.Duplicates && count < 2 {
			continue
		}
		if opts.Unique && count > 1 {
			continue
		}
		if printed[key] {
			continue
		}

		if opts.Count {
			fmt.Fprintf(writer, "%d %s\n", count, origLine)
		} else {
			fmt.Fprintln(writer, origLine)
		}
		printed[key] = true
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return writer.Flush()
}

func preprocess(line string, opts Options) string {
	if opts.SkipFields > 0 {
		fields := strings.Fields(line)
		if len(fields) > opts.SkipFields {
			line = strings.Join(fields[opts.SkipFields:], " ")
		} else {
			return ""
		}
	}
	if opts.SkipChars > 0 {
		runes := []rune(line)
		if len(runes) > opts.SkipChars {
			line = string(runes[opts.SkipChars:])
		} else {
			return ""
		}
	}
	if opts.IgnoreCase {
		line = strings.ToLower(line)
	}
	return line
}
