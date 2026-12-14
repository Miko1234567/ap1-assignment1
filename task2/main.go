package main

import (
	"errors"
	"fmt"
)

// Money is an amount in tenge.
type Money int

// String groups digits in threes with spaces and keeps the sign.
func (m Money) String() string {
	sign := ""
	value := int(m)
	if value < 0 {
		sign = "-"
		value = -value
	}

	digits := fmt.Sprintf("%d", value)
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + " " + digits[i:]
	}
	return sign + digits + " KZT"
}

const MaxBooks = 3
const FinePerDay Money = 100

type Account struct {
	Name     string
	Borrowed []int
	Fines    Money
}

// Borrow needs a pointer receiver because it changes a.Borrowed: with a value
// receiver it would change only a copy, and the caller would not see the new book.
// String only reads the account, so a value receiver is enough, and it also
// lets fmt use String for both Account and *Account.
func (a *Account) Borrow(id int) error {
	if a.Fines > 0 {
		return fmt.Errorf("%s has unpaid fines of %s", a.Name, a.Fines)
	}
	if a.indexOf(id) >= 0 {
		return fmt.Errorf("book %d is already borrowed by %s", id, a.Name)
	}
	if len(a.Borrowed) >= MaxBooks {
		return fmt.Errorf("%s has reached the limit of %d books", a.Name, MaxBooks)
	}
	a.Borrowed = append(a.Borrowed, id)
	return nil
}

// Return removes the book and adds a fine for every late day.
func (a *Account) Return(id, daysLate int) error {
	i := a.indexOf(id)
	if i < 0 {
		return fmt.Errorf("%s has not borrowed book %d", a.Name, id)
	}
	a.Borrowed = append(a.Borrowed[:i], a.Borrowed[i+1:]...)
	if daysLate > 0 {
		a.Fines += Money(daysLate) * FinePerDay
	}
	return nil
}

// Pay reduces the fines and returns the change if the amount is larger.
func (a *Account) Pay(amount Money) (change Money, err error) {
	if amount <= 0 {
		return 0, errors.New("payment must be positive")
	}
	if amount > a.Fines {
		change = amount - a.Fines
		a.Fines = 0
		return change, nil
	}
	a.Fines -= amount
	return 0, nil
}

func (a Account) String() string {
	return fmt.Sprintf("%s: %d book(s) %v, fines %s", a.Name, len(a.Borrowed), a.Borrowed, a.Fines)
}

func (a Account) indexOf(id int) int {
	for i, book := range a.Borrowed {
		if book == id {
			return i
		}
	}
	return -1
}

func report(err error) {
	if err != nil {
		fmt.Println("error:", err)
	}
}

func pay(a *Account, amount Money) {
	change, err := a.Pay(amount)
	fmt.Printf("paid %s, change: %s %v\n", amount, change, err)
}

func main() {
	fmt.Println(Money(1250000), "|", Money(-500), "|", Money(0), "|", Money(999))

	account := &Account{Name: "Aruzhan"}
	for _, id := range []int{101, 205, 101, 310, 412} {
		report(account.Borrow(id))
	}
	fmt.Println(account)

	report(account.Return(205, 4))
	report(account.Return(999, 0))
	fmt.Println(account)

	report(account.Borrow(500))
	pay(account, 300)
	pay(account, 1000)
	report(account.Borrow(500))
	fmt.Println(account)
}
