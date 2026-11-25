package console

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"kpohw2/internal/application"
	"kpohw2/internal/domain"
)

type Console struct {
	input  *bufio.Scanner
	output io.Writer
	pos    *application.POSFacade
	policy domain.CompletionPolicy
}

func New(input io.Reader, output io.Writer, pos *application.POSFacade) *Console {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	return &Console{
		input:  scanner,
		output: output,
		pos:    pos,
		policy: domain.MissingAsZero{},
	}
}

func (c *Console) read(prompt string) (string, error) {
	fmt.Fprint(c.output, prompt)
	if !c.input.Scan() {
		if err := c.input.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return strings.TrimSpace(c.input.Text()), nil
}

func (c *Console) fields(prompts ...string) ([]string, error) {
	values := make([]string, 0, len(prompts))
	for _, prompt := range prompts {
		value, err := c.read(prompt + ": ")
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, nil
}

func number(s string) (float64, error) {
	n, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	if err != nil {
		return 0, errors.New("ожидается число")
	}
	return n, nil
}

const menu = `
ПОС
1. Добавить студента       2. Студенты
3. Добавить критерий      4. Критерии
5. Выставить оценку        6. Оценки студента
7. Исправить оценку        8. Отменить оценку
9. Итог студента          10. Ведомость
11. Экспорт CSV           12. Политика расчёта
0. Выход
`

func (c *Console) Run() error {
	fmt.Fprintln(c.output, "Политика: отсутствующие оценки дают нулевой вклад.")
	for {
		fmt.Fprint(c.output, menu)
		command, err := c.read("> ")
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if command == "0" {
			return nil
		}
		err = c.execute(command)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			fmt.Fprintln(c.output, "Ошибка:", err)
		}
	}
}

func (c *Console) execute(command string) error {
	switch command {
	case "1":
		return c.addStudent()
	case "2":
		return c.listStudents()
	case "3":
		return c.addCriterion()
	case "4":
		return c.listCriteria()
	case "5":
		return c.saveEvaluation(c.pos.AssignEvaluation)
	case "7":
		return c.saveEvaluation(c.pos.ChangeEvaluation)
	case "6":
		return c.listEvaluations()
	case "8":
		return c.cancelEvaluation()
	case "9":
		return c.showResult()
	case "10":
		return c.showResults()
	case "11":
		return c.exportResults()
	case "12":
		return c.selectPolicy()
	default:
		return errors.New("неизвестный пункт меню")
	}
}
