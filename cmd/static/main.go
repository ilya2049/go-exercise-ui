package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func main() {
	if err := parse(); err != nil {
		fmt.Println(err)
	}
}

func parse() error {
	libDir := os.Getenv("LIBDIR")

	sections, err := parseSections(libDir)
	if err != nil {
		return fmt.Errorf("parse sections: %w", err)
	}

	if err := generateSectionStatic(sections); err != nil {
		return fmt.Errorf("generate section static: %w", err)
	}

	return nil
}

func parseSections(libDir string) ([]section, error) {
	sections := make([]section, 0)

	files, err := os.ReadDir(libDir)
	if err != nil {
		return nil, fmt.Errorf("parse lib dir: %w", err)
	}

	for _, file := range files {
		if file.IsDir() {
			sect, err := parseSection(libDir+"/"+file.Name(), file.Name())
			if err != nil {
				return nil, fmt.Errorf("parse section: %w", err)
			}

			sections = append(sections, sect)
		}
	}

	return sections, nil
}

func parseSection(dir, sectionName string) (section, error) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return section{}, fmt.Errorf("read section dir: %w", err)
	}

	exercises := make([]exercise, 0)

	for _, file := range files {
		if file.IsDir() {
			exercisesDir := dir + "/" + file.Name()

			exerciseFile := exercisesDir + "/main.go"
			answerFile := exercisesDir + "/main_test.go"

			exe, err := parseExercise(exerciseFile, answerFile)
			if err != nil {
				return section{}, fmt.Errorf("parse exercise: %w", err)
			}

			exercises = append(exercises, exe)
		}
	}

	return section{
		name:      sectionName,
		Exercises: exercises,
	}, nil
}

func parseExercise(exerciseFile, answerFile string) (exercise, error) {
	var (
		code, answer string
		err          error
	)

	code, err = getExerciseCode(exerciseFile)
	if err != nil {
		return exercise{}, fmt.Errorf("get exercise code: %w", err)
	}

	answer, err = getExerciseAnswer(answerFile)
	if err != nil {
		return exercise{}, fmt.Errorf("get exercise answer: %w", err)
	}

	return newExercise(code, answer), nil
}

func getExerciseCode(fileName string) (string, error) {
	bytes, err := os.ReadFile(fileName)
	if err != nil {
		return "", fmt.Errorf("read file %s: %w", fileName, err)
	}

	if len(bytes) == 0 {
		return "", fmt.Errorf("%s: exercise is empty", fileName)
	}

	return string(bytes), nil
}

func getExerciseAnswer(fileName string) (string, error) {
	file, err := os.Open(fileName)
	if err != nil {
		return "", fmt.Errorf("open a file: %w", err)
	}

	const outputComment = "// Output:"

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if text := strings.TrimSpace(scanner.Text()); strings.HasPrefix(text, outputComment) {
			answer := strings.TrimSpace(strings.TrimPrefix(text, outputComment))

			return answer, nil
		}
	}

	return "", fmt.Errorf("%s: answer not found", fileName)
}

type section struct {
	name      string
	Exercises []exercise
}

type exercise struct {
	Code   string `json:"code"`
	Answer string `json:"answer"`
}

func newExercise(code, answer string) exercise {
	return exercise{
		Code:   code,
		Answer: answer,
	}
}

func generateSectionStatic(sects []section) error {
	sectionNames := make([]string, len(sects))

	for i, sect := range sects {
		if err := generateSectionJSON(sect); err != nil {
			return fmt.Errorf("generate a section %s: %w", sect.name, err)
		}

		sectionNames[i] = sect.name
	}

	err := generateJSONFile(
		"static/sections.json",
		sectionNames,
	)

	if err != nil {
		return fmt.Errorf("generate the sections: %w", err)
	}

	return nil
}

func generateSectionJSON(sect section) error {
	return generateJSONFile(
		"static/sections/"+sect.name+".json",
		sect.Exercises,
	)
}

func generateJSONFile(fileName string, v any) error {
	file, err := os.Create(fileName)
	if err != nil {
		return fmt.Errorf("create a file: %w", err)
	}

	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(v); err != nil {
		return fmt.Errorf("encode json: %w", err)
	}

	return nil
}
