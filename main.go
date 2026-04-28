package main

import "fmt"

func main() {
	input1 := `let x = "10";`
	input2 := `let y = 20;`

	tokenizer1 := NewTokenizer(input1)
	tokenizer2 := NewTokenizer(input2)

	for {
		token1 := tokenizer1.NextToken()
		token2 := tokenizer2.NextToken()

		if token1.Type == EOF {
			break
		} else if token2.Type == EOF {
			break
		}

		fmt.Println(token1)
		fmt.Println(token2)
	}
}
