// 3. Мини-проект: трекер вакансий в консоли
// Маленькая программа, где вместе работают структуры, слайсы, сортировка и ошибки:

// Структура Vacancy (компания, грейд, зп) и слайс вакансий.

// Команды из консоли: add <компания> <грейд> <зп>, list и top <N> — топ-N по зп.
// Названия пиши одним словом, без пробелов.

// Неверная команда или зп не числом — печатаешь понятную ошибку, программа не падает.

// По желанию: сохраняй вакансии в JSON-файл (json.MarshalIndent и os.WriteFile) и читай их при запуске.

// Код выкладываешь в свой GitHub и скидываешь ссылку бадди.
// Если GitHub ещё не настроен, сделай это один раз по шагам ниже.

package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

var ErrInvalidCommand error = errors.New("invalid command")
var ErrInvalidSalary error = errors.New("invalid salary")
var ErrInvalidGrade error = errors.New("invalid grade")
var ErrInvalidNumberOfArguments error = errors.New("invalid number of arguments")
var ErrInvalidN error = errors.New("invalid n")
var ErrNoVacancies error = errors.New("no vacancies")

type FieldError struct {
	Field string
	Err   error
}

func (e *FieldError) Error() string {
	return e.Field + ": " + e.Err.Error()
}

func (e *FieldError) Unwrap() error {
	return e.Err
}

type Vacancy struct {
	Company string
	Grade   string
	Salary  int
}

func ChechTheCommand(command string) bool {
	return command == "add" || command == "list" || command == "top"
}

func main() {
	vacancies := make([]Vacancy, 0)
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		parts := strings.Fields(scanner.Text()) // "add Ozon Middle 250000" → 4 части
		if len(parts) == 0 {
			continue
		}
		if !ChechTheCommand(parts[0]) {
			fmt.Println(ErrInvalidCommand)
			continue
		}
		switch parts[0] {
		case "add":
			// добавить вакансию
			if len(parts) != 4 {
				fmt.Println(ErrInvalidNumberOfArguments)
				continue
			}
			salary, err := strconv.Atoi(parts[3])
			if err != nil {
				// fmt.Println(ErrInvalidSalary)
				fmt.Println(&FieldError{Field: "salary", Err: ErrInvalidSalary})
				continue
			}
			vacancies = append(vacancies, Vacancy{Company: parts[1], Grade: parts[2], Salary: salary})
			fmt.Println("Вакансия добавлена")
		case "list":
			// вывести все вакансии
			if len(vacancies) == 0 {
				fmt.Println(ErrNoVacancies)
				continue
			}
			fmt.Printf("%+v\n", vacancies)
		case "top":
			// sort.Slice из урока про мапы
			if len(vacancies) == 0 {
				fmt.Println(ErrNoVacancies)
				continue
			}
			if len(parts) != 2 {
				fmt.Println(ErrInvalidNumberOfArguments)
				continue
			}
			n, err := strconv.Atoi(parts[1])
			if err != nil {
				fmt.Println(ErrInvalidN)
				continue
			}
			if len(vacancies) < n {
				n = len(vacancies)
			}
			sort.Slice(vacancies, func(i, j int) bool {
				return vacancies[i].Salary > vacancies[j].Salary
			})
			fmt.Printf("%+v\n", vacancies[:n])
		default:
			fmt.Println(ErrInvalidCommand)
		}
	}
}
