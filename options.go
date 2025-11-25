package main

import (
    "flag"
    "fmt"
    "os"
)


type Options struct {
    Count      bool   // -c: вывести количество вхождений перед строкой
    Duplicates bool   // -d: вывести только повторяющиеся строки
    Unique     bool   // -u: вывести только уникальные строки
    IgnoreCase bool   // -i: игнорировать регистр букв
    SkipFields int    // -f N: пропустить первые N полей для сравнения
    SkipChars  int    // -s N: пропустить первые N символов после поля
    InputFile  string // Путь к входному файлу (если задан)
    OutputFile string // Путь к выходному файлу (если задан)
}


func ParseOptions() Options {
    var opts Options

    flag.BoolVar(&opts.Count, "c", false, "Вывести количество вхождений строки")
    flag.BoolVar(&opts.Duplicates, "d", false, "Вывести только повторяющиеся строки")
    flag.BoolVar(&opts.Unique, "u", false, "Вывести только уникальные строки")
    flag.BoolVar(&opts.IgnoreCase, "i", false, "Игнорировать регистр при сравнении")
    flag.IntVar(&opts.SkipFields, "f", 0, "Пропустить N полей при сравнении")
    flag.IntVar(&opts.SkipChars, "s", 0, "Пропустить N символов после пропущенных полей")

    flag.Parse()

    // Проверка конфликтующих флагов
    countModes := 0
    if opts.Count {
        countModes++
    }
    if opts.Duplicates {
        countModes++
    }
    if opts.Unique {
        countModes++
    }
    if countModes > 1 {
        fmt.Fprintln(os.Stderr, "Ошибка: параметры -c, -d и -u не могут использоваться одновременно!")
        os.Exit(1)
    }

    args := flag.Args()
    if len(args) > 0 {
        opts.InputFile = args[0]
    }
    if len(args) > 1 {
        opts.OutputFile = args[1]
    }

    return opts
}
