package cli

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/1chous/kpo/hw2/internal/application"
)

const help = `student <id> <имя>                       добавить студента
students                                 список студентов
criterion <id> <максимум> <вес> <название> добавить критерий
criteria                                 рубрикатор
grade <студент> <критерий> <балл>         выставить или исправить оценку
cancel <студент> <критерий>              отменить оценку
grades <студент>                         оценки студента
total <студент> <current|final>          итог студента
results <current|final>                  итоги всех студентов
export <current|final> <путь.csv>        экспорт итогов в новый файл
help                                     помощь
exit                                     выход

current: отсутствующие оценки учитываются как нули.
final: нужны оценки по всем критериям.
Числа вводятся с точкой. Имя, название и путь могут содержать пробелы.
Данные хранятся только до завершения программы.
`

type Console struct {
	service *application.Service
	out     io.Writer
}

func NewConsole(service *application.Service, out io.Writer) *Console {
	return &Console{service: service, out: out}
}

func (c *Console) Run(input io.Reader) error {
	fmt.Fprintln(c.out, "ПОС — преподавательская оценка студентов")
	fmt.Fprint(c.out, help)
	scanner := bufio.NewScanner(input)
	for {
		fmt.Fprint(c.out, "> ")
		if !scanner.Scan() {
			return scanner.Err()
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "exit" {
			return nil
		}
		if err := c.Execute(line); err != nil {
			fmt.Fprintln(c.out, "Ошибка:", err)
		}
	}
}

func number(text string) (float64, error) {
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, fmt.Errorf("%q не является числом", text)
	}
	return value, nil
}

func (c *Console) Execute(line string) error {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return nil
	}
	args := fields[1:]
	switch fields[0] {
	case "help":
		if len(args) != 0 {
			return fmt.Errorf("формат: help")
		}
		fmt.Fprint(c.out, help)
	case "student":
		if len(args) < 2 {
			return fmt.Errorf("формат: student <id> <имя>")
		}
		if err := c.service.AddStudent(args[0], strings.Join(args[1:], " ")); err != nil {
			return err
		}
		fmt.Fprintln(c.out, "Студент добавлен.")
	case "students":
		if len(args) != 0 {
			return fmt.Errorf("формат: students")
		}
		students, err := c.service.Students()
		if err != nil {
			return err
		}
		if len(students) == 0 {
			fmt.Fprintln(c.out, "Студентов пока нет.")
		}
		for _, student := range students {
			fmt.Fprintf(c.out, "%s | %s\n", student.ID(), student.Name())
		}
	case "criterion":
		if len(args) < 4 {
			return fmt.Errorf("формат: criterion <id> <максимум> <вес> <название>")
		}
		maximum, err := number(args[1])
		if err != nil {
			return err
		}
		weight, err := number(args[2])
		if err != nil {
			return err
		}
		if err := c.service.AddCriterion(args[0], strings.Join(args[3:], " "), maximum, weight); err != nil {
			return err
		}
		fmt.Fprintln(c.out, "Критерий добавлен.")
	case "criteria":
		if len(args) != 0 {
			return fmt.Errorf("формат: criteria")
		}
		criteria, err := c.service.Criteria()
		if err != nil {
			return err
		}
		if len(criteria) == 0 {
			fmt.Fprintln(c.out, "Рубрикатор пуст.")
		}
		for _, criterion := range criteria {
			fmt.Fprintf(c.out, "%s | %s | максимум %g | вес %g\n",
				criterion.ID(), criterion.Name(), criterion.MaxScore(), criterion.Weight())
		}
	case "grade":
		if len(args) != 3 {
			return fmt.Errorf("формат: grade <студент> <критерий> <балл>")
		}
		score, err := number(args[2])
		if err != nil {
			return err
		}
		if err := c.service.Grade(args[0], args[1], score); err != nil {
			return err
		}
		fmt.Fprintln(c.out, "Оценка сохранена.")
	case "cancel":
		if len(args) != 2 {
			return fmt.Errorf("формат: cancel <студент> <критерий>")
		}
		if err := c.service.Cancel(args[0], args[1]); err != nil {
			return err
		}
		fmt.Fprintln(c.out, "Оценка отменена.")
	case "grades":
		if len(args) != 1 {
			return fmt.Errorf("формат: grades <студент>")
		}
		evaluations, err := c.service.Evaluations(args[0])
		if err != nil {
			return err
		}
		if len(evaluations) == 0 {
			fmt.Fprintln(c.out, "Оценок пока нет.")
		}
		for _, evaluation := range evaluations {
			fmt.Fprintf(c.out, "%s | %g\n", evaluation.CriterionID(), evaluation.Score().Value())
		}
	case "total":
		if len(args) != 2 {
			return fmt.Errorf("формат: total <студент> <current|final>")
		}
		result, err := c.service.Total(args[0], application.Mode(args[1]))
		if err != nil {
			return err
		}
		c.printResult(result)
	case "results":
		if len(args) != 1 {
			return fmt.Errorf("формат: results <current|final>")
		}
		results, err := c.service.Results(application.Mode(args[0]))
		if err != nil {
			return err
		}
		if len(results) == 0 {
			fmt.Fprintln(c.out, "Студентов пока нет.")
		}
		for _, result := range results {
			c.printResult(result)
		}
	case "export":
		if len(args) < 2 {
			return fmt.Errorf("формат: export <current|final> <путь.csv>")
		}
		path := strings.Join(args[1:], " ")
		if err := c.service.Export(application.Mode(args[0]), path); err != nil {
			return err
		}
		fmt.Fprintln(c.out, "CSV сохранён:", path)
	default:
		return fmt.Errorf("неизвестная команда %q; список команд: help", fields[0])
	}
	return nil
}

func (c *Console) printResult(result application.Result) {
	fmt.Fprintf(c.out, "%s | %s | %.2f / 10 | оценено %d/%d | %s\n",
		result.StudentID, result.Name, result.Total, result.Graded, result.Criteria, result.Mode)
}
