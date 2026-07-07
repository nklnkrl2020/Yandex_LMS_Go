package main

//=============================================================================================================================
	// Программист Арсений тратит много денег на разработку проекта своей мечты. Ему нужна программа, которая подсчитывает его расходы.

	// Реализуйте функции:

	// topUpBalance(amount float64) error, которая увеличивает баланс на amount
	// chargeFromBalance(amount float64) error, которая уменьшает баланс на amount
	// TopUpAndGetBalance(amount float64) (float64, error) и ChargeFromAndGetBalance(amount float64) (float64, error), которые вызывают соответствующие функции и возвращают итоговый баланс
	// Баланс должен быть равен нулю (в начале работы программы) и храниться в глобальной переменной Balance.

	// Во всех функциях нужно возвращать итоговый баланс и/или ошибку в случае её возникновения:

	// если ошибка в неправильном значении amount — ошибку amount is incorrect
	// если некорректен итоговый баланс при выводе из функций TopUpAndGetBalance или ChargeFromAndGetBalance — ошибку balance is incorrect
//=============================================================================================================================

import (
	"errors"
	"math"
)

var Balance float64 = 0 // глобальный баланс

func checkAmount(amount float64) error {
	if math.IsNaN(amount) || math.IsInf(amount, 0) || amount <= 0 {
		return errors.New("amount is incorrect")
	}
	return nil
}

func checkBalance() error {
	if math.IsNaN(Balance) || math.IsInf(Balance, 0) || Balance < 0 {
		return errors.New("balance is incorrect")
	}
	return nil
}

func topUpBalance(amount float64) error {
	if err := checkAmount(amount); err != nil {
		return err
	}
	Balance += amount
	if err := checkBalance(); err != nil {
		return err
	}
	return nil
}

func chargeFromBalance(amount float64) error {
	if err := checkAmount(amount); err != nil {
		return err
	}
	Balance -= amount
	if err := checkBalance(); err != nil {
		return err
	}
	return nil
}

func TopUpAndGetBalance(amount float64) (float64, error) {
	if err := checkAmount(amount); err != nil {
		return 0, err
	}
	Balance += amount
	if err := checkBalance(); err != nil {
		return 0, err
	}
	return Balance, nil
}

func ChargeFromAndGetBalance(amount float64) (float64, error) {
	if err := checkAmount(amount); err != nil {
		return 0, err
	}
	Balance -= amount
	if err := checkBalance(); err != nil {
		return 0, err
	}
	return Balance, nil
}
