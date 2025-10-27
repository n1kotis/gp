package main

import (
	"errors"
	"fmt"
)

const (
	niceScore   = 450
	lowprocent  = 10
	highprocent = 20
)

var (
	errCrSc     = errors.New("Invalid credit score")
	errInc      = errors.New("Income invalid")
	errLoanAm   = errors.New("Loan amount invalid")
	errLoanTerm = errors.New("Loan term not is not divisible by 12")
)

func main() {

	fmt.Println("Applicant 1")
	fmt.Println("--------------")
	err := applicant(500, 1000, 1000, 24)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Applicant 2")
	fmt.Println("--------------")
	err = applicant(350, 1000, 10000, 12)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
}

func applicant(creditScore int, income float64, loanAmount float64, loanTerm float64) error {

	rate := 20.0
	if creditScore >= niceScore {
		rate = 15
	}
	if creditScore < 0 {
		return errCrSc
	}
	if income < 0 {
		return errInc
	}
	if loanAmount < 0 {
		return errLoanAm
	}
	if loanTerm < 1 || int(loanTerm)%12 != 0 {
		return errLoanTerm
	}

	crate := rate / 100
	monPay := ((loanAmount * crate) / loanTerm) + (loanAmount / loanTerm)
	totalCost := (monPay * loanTerm) - loanAmount
	approved := false
	if income > monPay {
		ratio := (monPay / income) * 100
		if creditScore >= niceScore && ratio < highprocent {
			approved = true
		} else if ratio < lowprocent {
			approved = false
		}
	}

	fmt.Println("Credit Score: ", creditScore)
	fmt.Println("Income: ", income)
	fmt.Println("Loan Amount: ", loanAmount)
	fmt.Println("Loan Term: ", loanTerm)
	fmt.Println("Monthly Payment: ", monPay)
	fmt.Println("Rate: ", rate)
	fmt.Println("Total Cost: ", totalCost)
	fmt.Println("Approved: ", approved)
	fmt.Println("")

	return nil
}
