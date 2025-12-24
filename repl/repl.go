package repl

import (
    "strings"
)

func CleanInput(text string) []string{
    text = strings.TrimSpace(text)
    text = strings.ToLower(text)
    result := []string{}
    i := strings.Index(text, " ")
    for i > -1 {
        if text[:i] != ""{
        result = append(result, text[:i])
    }
        text = text[i + 1:]
        i = strings.Index(text, " ")
    }
    return append(result, text)
}
