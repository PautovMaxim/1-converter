package main

import (
	"fmt"
	"errors"
	"strconv"
	"strings"
	"math"
	"bufio"
	"os"
	"io"
	"sort"
)

func main() {
	var calculateResult float64
	reader := bufio.NewReader(os.Stdin)
	userChoiseOperation, err := choiseOfOperation(reader) //запрашивает ввод пользователя и возвращает наименование оперции
	if err != nil {
			err = fmt.Errorf("Ошибка чтения пользовательского ввода: %w", err)
			fmt.Println(err)
			return
		}
	
	var resultConvertNumbers []float64

	for {
		userNumbers, err := getUserNumbers(reader) 
		if err != nil {
			fmt.Println(err)
			return
		}
		result, err := convertNumbers(userNumbers)
		if err != nil {
			fmt.Println(err)
			continue
		}
		resultConvertNumbers = result
		break
	}

	switch userChoiseOperation {
	case "AVG":
		calculateResult = calculateAverage(resultConvertNumbers)
	case "SUM":
		calculateResult = calculateSum(resultConvertNumbers)
	case "MED":
		calculateResult = calculateMedian(resultConvertNumbers)
	}

	fmt.Printf("Ваш результат: %v", calculateResult)

}

func choiseOfOperation(reader *bufio.Reader) (string, error) { //запрашивает ввод пользователя и возвращает наименование оперции
	var userChoise string
	var err error

	
	for {
		fmt.Println("Выберите операцию(AVG, SUM, MED): ")
		userChoise, err = reader.ReadString('\n')
		userChoise = strings.TrimSpace(userChoise)
		
		if err != nil && !(errors.Is(err, io.EOF)) {
			err = fmt.Errorf("Ошибка пользовательского ввода: %w", err)
			return "", err
		}
		
		if userChoise == "AVG" || userChoise == "SUM" || userChoise == "MED" { // 01.12.2026 ОСТАНОВИЛСЯ ЗДЕСЬ
			break;
		}
		fmt.Println("Некорректно указана операция") 

		if errors.Is(err, io.EOF) {
			err = fmt.Errorf("Ошибка ввода пользователя: %w", err)
			return "", err
		}

	}
	return userChoise, nil
}

func getUserNumbers(reader *bufio.Reader) (string, error) { //поменять на строку, без слайса
	// reader := bufio.NewReader(os.Stdin)
		
	fmt.Println("Введите числа через запятую(Например: 2,3,5): ")
	
	userNumbers, err := reader.ReadString('\n')
	userNumbers = strings.TrimSpace(userNumbers)

	if userNumbers != "" && err == nil {
		return userNumbers, nil
	}

	if userNumbers != "" && errors.Is(err, io.EOF) {
		return userNumbers, nil
	}

	if (!(errors.Is(err, io.EOF)) && err !=nil) || (userNumbers == "" && errors.Is(err, io.EOF)){
		err = fmt.Errorf("Ошибка чтения пользовательского ввода: %w", err)
		return "", err
	}
	return userNumbers, nil
}

func convertNumbers(userNumbers string) ([]float64, error) {
	userNumbers = strings.TrimSpace(userNumbers)
	if len(userNumbers) == 0 {
		err := errors.New("NO_DATA")
		return nil, err
	}

	userNumbersNew := strings.Split(userNumbers, ",") // ["1,2,3,sadas"] --- ["1","2","3","sadas"]
	numbers := []float64{}
	
	for _, value := range userNumbersNew {
		value = strings.TrimSpace(value)

		if value == "" {
			err := errors.New("EMPTY_VALUE")
			return nil, err
		}

		number, err := strconv.ParseFloat(value, 64)

		if err != nil {
			err = fmt.Errorf("Вы ввели не корректные данные: %w", err)
			return nil, err
		}

		if math.IsNaN(number) || math.IsInf(number, 0) {
			err := errors.New("NOT_NUMBER")
			return nil, err
		} 

		numbers = append(numbers, number)
	}
	
	return numbers, nil
}

func calculateSum(resultConvertNumbers []float64) float64 {
	result := 0.0

	for _, value := range resultConvertNumbers {
		result += value
	}

	return result
}

func calculateAverage(resultConvertNumbers []float64) float64 {
	result := calculateSum(resultConvertNumbers) / float64(len(resultConvertNumbers))
	return result
}

func calculateMedian(resultConvertNumbers []float64) float64 {
	result := 0.0
	sort.Float64s(resultConvertNumbers)

	if len(resultConvertNumbers) % 2 == 0 {
		i := len(resultConvertNumbers) / 2 - 1
		a := resultConvertNumbers[i] / 2
		b := resultConvertNumbers[i + 1] / 2
		result = a + b
		
	} else {
		i := len(resultConvertNumbers) / 2
		result = resultConvertNumbers[i]
	}

	return result
	
}