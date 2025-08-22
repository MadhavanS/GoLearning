package main

import "fmt"

type Account struct {
	Owner   string
	Balance float64
}

func (acct *Account) Deposit(amount float64) {
	if amount > 0 {
		acct.Balance += amount
	}
}

func (acct *Account) Withdraw(amount float64) bool {
	if acct.Balance < amount {
		fmt.Println("Not enough balance")
		return false
	}
	acct.Balance -= amount
	return true
}

func (from *Account) Transfer(to *Account, amount float64) {
	isSuccess := from.Withdraw(amount)
	if isSuccess {
		to.Deposit(amount)
	}
}

func (acct Account) ShowBalance() float64 {
	return acct.Balance
}

func main() {
	acct := Account{Owner: "Alice", Balance: 100}
	toAcct := Account{Owner: "Stark", Balance: 10}

	acct.Deposit(50)
	fmt.Println("Balance after deposit:", acct.ShowBalance()) // 150

	acct.Withdraw(70)
	fmt.Println("Balance after withdraw:", acct.ShowBalance()) // 80

	acct.Withdraw(200) // should print: Not enough balance

	acct.Transfer(&toAcct, 10)
	fmt.Println("Balance after Transfer acct :", acct.ShowBalance())
	fmt.Println("Balance after Transfer toAcct :", toAcct.ShowBalance())
}
