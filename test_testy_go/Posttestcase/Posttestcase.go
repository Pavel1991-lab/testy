package Posttestcase

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"test_testy_go/Autorizathion"
)

type TestCase struct {
	Name        string      `json:"name"`
	Project     int         `json:"project"`
	Suite       int         `json:"suite"`
	Setup       string      `json:"setup"`
	Scenario    string      `json:"scenario"`
	Expected    string      `json:"expected"`
	Teardown    string      `json:"teardown"`
	Description string      `json:"description"`
	IsSteps     bool        `json:"is_steps"`
	IsArchive   bool        `json:"is_archive"`
	Attributes  interface{} `json:"attributes"`
	SkipHistory bool        `json:"skip_history"`
	Steps       []Step      `json:"steps"`
}

type Step struct {
	Name      string `json:"name"`
	Scenario  string `json:"scenario"`
	Expected  string `json:"expected"`
	SortOrder int    `json:"sort_order"`
}

func PostTestCase(path string) error {
	url := "https://testy.qa.altcraft.com/api/v2/cases/"

	// получаем токен
	token, err := Autorizathion.AuthRequest()
	if err != nil {
		return fmt.Errorf("не удалось получить токен: %w", err)
	}

	file, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("ошибка чтения файла: %w", err)
	}

	var testCases []TestCase
	if err := json.Unmarshal(file, &testCases); err != nil {
		return fmt.Errorf("json parse error: %w", err)
	}

	client := &http.Client{}

	for i, tc := range testCases {
		jsonData, err := json.Marshal(tc)
		if err != nil {
			return err
		}

		req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
		if err != nil {
			return err
		}

		req.Header.Set("Accept", "application/json")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := client.Do(req)
		if err != nil {
			return err
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		fmt.Printf("TestCase #%d → status: %d\n", i+1, resp.StatusCode)
		fmt.Println(string(body))
	}

	return nil
}
