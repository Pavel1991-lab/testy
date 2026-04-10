package main

import (
	"log"

	"test_testy_go/Posttestcase"
)

func main() {
	err := Posttestcase.PostTestCase("/opt/project_ready/test_testy_go/Posttestcase/test_case.json")
	if err != nil {
		log.Fatal(err)
	}
}
