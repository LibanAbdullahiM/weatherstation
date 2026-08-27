package main

import (
	"fmt"
	"os"
	"bufio"
	"strings"
	"strconv"
)

func main() {
	weather_stattions := weatherStation()
	scanner := bufio.NewScanner(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)

	writer.WriteString("--- Weather Station ---\n")

	error := writer.Flush()
	if error != nil {
		fmt.Println("There is an error Flushing")
	}

	var text string

	for {

		if scanner.Scan() {
			text = scanner.Text()
			text = strings.ToLower(text)
			text = strings.TrimSpace(text)
		}

		if text == "get" {
			for _, weather := range weather_stattions {
				
				if weather.Value != nil {
					copVal := weather.Value
					exactValue := *copVal
					valStr := strconv.FormatFloat(float64(exactValue), 'f', -1, 32)
					writer.WriteString(weather.Key + ":" + valStr + "\n")
					error := writer.Flush()
					if error != nil {
						fmt.Println("There is an error Flushing")
					}
					continue
				}

				writer.WriteString(weather.Key + ":" + "NULL\n")

				error := writer.Flush()
				if error != nil {
					fmt.Println("There is an error Flushing")
				}
				
			}
		}else if text == "clear" {
			for _, weather := range weather_stattions {
				weather_stattions = chnageValueOfKeyById(weather.ID, nil, weather_stattions)
			}
		}else if text == "exit" {
			fmt.Println("Exiting...")
			break
		}else {
			inputArr := strings.Split(text, ",")

			if len(inputArr) == 2 {

				id, errorInt := strconv.Atoi(inputArr[0])

				val, errorFloat := strconv.ParseFloat(inputArr[1], 32)

				if inputArr[1] == "null" {
					weather_stattions = chnageValueOfKeyById(id, nil, weather_stattions)
					continue
				}
				if errorInt != nil || errorFloat != nil {
					continue
				}
				valFloat32 := float32(val)
				weather_stattions = chnageValueOfKeyById(id, &valFloat32, weather_stattions)
			}
		}

	}

}