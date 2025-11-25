package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	opts := ParseOptions()

	inFile, err := openInput(opts.InputFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка открытия входного файла:", err)
		os.Exit(1)
	}
	defer inFile.Close()

	outFile, err := openOutput(opts.OutputFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка открытия выходного файла:", err)
		os.Exit(1)
	}
	defer outFile.Close()

	tmpFile, err := os.CreateTemp("", "uniq_tmp_*")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка создания временного файла:", err)
		os.Exit(1)
	}
	defer func() {
		tmpFile.Close()
		os.Remove(tmpFile.Name())
	}()

	counts, err := collectCountsAndCache(inFile, tmpFile, opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка в первом проходе:", err)
		os.Exit(1)
	}

	tmpFile.Seek(0, io.SeekStart)

	err = outputFilteredUniqueLines(tmpFile, outFile, counts, opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка во втором проходе:", err)
		os.Exit(1)
	}
}

func openInput(name string) (io.ReadCloser, error) {
	if name == "" {
		return nopCloser{os.Stdin}, nil
	}
	return os.Open(name)
}

func openOutput(name string) (io.WriteCloser, error) {
	if name == "" {
		return nopWriteCloser{os.Stdout}, nil
	}
	return os.Create(name)
}

type nopCloser struct{ io.Reader }

func (nopCloser) Close() error { return nil }

type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }
