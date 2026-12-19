// Package jobpattern предоставляет общий механизм разбора и исполнения
// шаблона job_pattern как Go template.
package jobpattern

import (
	"strings"
	"text/template"
)

const templateName = "job_pattern"

// Validate проверяет синтаксис шаблона job_pattern как Go template.
func Validate(tpl string) error {
	_, err := template.New(templateName).Parse(tpl)
	return err
}

// Render исполняет шаблон job_pattern с переданными данными.
func Render(tpl string, data map[string]any) (string, error) {
	t, err := template.New(templateName).Parse(tpl)
	if err != nil {
		return "", err
	}
	var buf strings.Builder
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// RenderCheck исполняет шаблон job_pattern в режиме проверки с заглушками:
// Number подставляется как \d+, остальные поля — как .*.
func RenderCheck(tpl string) (string, error) {
	return Render(tpl, map[string]any{
		"Number":  `\d+`,
		"Title":   ".*",
		"Repo":    ".*",
		"Sender":  ".*",
		"Timeout": ".*",
	})
}
