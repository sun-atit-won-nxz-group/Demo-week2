package main

import (
	handlererror "demo-week2/handler-error"
	"demo-week2/internal/repository"
	"demo-week2/internal/service"
	"fmt"
)

func main() {
	result, err := handlererror.DoubleEvenErrorsNew(1)
	if err != nil {
		fmt.Println(err) // prints "only even numbers are processed"
	}
	fmt.Println(result)

	result, err = handlererror.DoubleEvenFmtErrorf(1)
	if err != nil {
		fmt.Println(err) // prints "1 isn't an even number"
	}
	fmt.Println(result)

	repo := repository.NewUserRepository()
	s := service.NewUserService(repo)

	rs := s.GetUsername(1)
	fmt.Println("rs: ", rs)
}

func SumNumber(x, y int) int {
	return x + y
}
