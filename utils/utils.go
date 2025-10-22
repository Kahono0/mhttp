package utils

import (
	"encoding/json"
	"fmt"
)

func AsPrettyJson(input any) string {
	jsonB, _ := json.MarshalIndent(input, "", "  ")
	return fmt.Sprintf("```%s```", string(jsonB))
}

func PrettyPrintln(input any) {
	fmt.Println(AsPrettyJson(input))
}
