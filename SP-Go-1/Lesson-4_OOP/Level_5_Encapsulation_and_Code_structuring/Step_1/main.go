package main

//=============================================================================================================================
// Напишите программу для управления банковским счётом. Создайте структуру Account с приватными полями balance (float64) и owner (string).

// Реализуйте конструктор NewAccount(owner string) *Account, который устанавливает нулевой баланс по умолчанию. Также реализуйте методы:

// SetBalance(value float64) error — устанавливает значение баланса
// GetBalance() float64 — получает баланс
// Deposit(value float64) error — увеличивает баланс (проверьте, чтоvalue — положительное число)
// Withdraw(value float64) error — уменьшает баланс (проверьте, чтоvalue — положительное число)
// Кроме того, нужно убедиться, что баланс всегда строго положительный.
//=============================================================================================================================

import "errors"

type Account struct{
	balance float64
	owner string
}

func NewAccount(owner string) *Account{
	var acc Account
	acc.balance = 0
	acc.owner = owner
	return &acc
}

func (a * Account) SetBalance(value float64) error{
	if (value < 0){
		return errors.New("Бфлфнс ниже нуля")
	}
	a.balance = value
	return nil
}

func (a * Account) GetBalance() float64 {
	return a.balance
}

func (a * Account) Deposit(value float64) error{
	if (value < 0){
		return errors.New("Бфлфнс ниже нуля")
	}
	a.balance += value
	return nil
}

func (a * Account) Withdraw(value float64) error {
	if (value < 0){
		return errors.New("Бфлфнс ниже нуля")
	}
	if (a.balance - value < 0){
		return errors.New("Бфлфнс ниже нуля")
	}
	a.balance -= value
	return nil
}