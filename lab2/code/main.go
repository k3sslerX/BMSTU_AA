package main

import (
	"bufio"
	"os"
	primenum "primeNum/primeNum"
	"strconv"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	mode := scanner.Text()

	if mode == "REC" {
		scanner.Scan()
		n, err := strconv.Atoi(scanner.Text())
		if err == nil {
			scanner.Scan()
			k, err := strconv.Atoi(scanner.Text())
			if err == nil {
				f, err := os.Create("data.txt")
				defer func() {
					_ = f.Close()
				}()
				if err == nil {
					writer := bufio.NewWriter(f)
					_ = primenum.SingleMeasure(n, k, mode, *writer)
				}
			}
		}
	} else if mode == "NONREC" {
		scanner.Scan()
		n, err := strconv.Atoi(scanner.Text())
		if err == nil {
			scanner.Scan()
			k, err := strconv.Atoi(scanner.Text())
			if err == nil {
				f, err := os.OpenFile("data.txt", os.O_CREATE, 0666)
				defer func() {
					_ = f.Close()
				}()
				if err == nil {
					writer := bufio.NewWriter(f)
					_ = primenum.SingleMeasure(n, k, mode, *writer)
				}
			}
		}
	} else if mode == "MEASUREMENTS" {
		_ = primenum.MeasureData("./graph/data.txt")
	} else {
		writer := bufio.NewWriter(os.Stdout)
		_, _ = writer.WriteString("Enter digit: ")
		_ = writer.Flush()
		scanner.Scan()
		num, err := strconv.Atoi(scanner.Text())
		if err != nil {
			_, _ = writer.WriteString("Error while converting input\n")
			_ = writer.Flush()
		}

		outRec, outNonRec := primenum.CheckNumRec(num), primenum.CheckNumNonRec(num)
		_, _ = writer.WriteString("\nRec result: " + strconv.FormatBool(outRec) + "\nNon rec result: " + strconv.FormatBool(outNonRec) + "\n")
		_ = writer.Flush()
	}
}
