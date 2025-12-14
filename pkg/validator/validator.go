package validator

import (
	playground "github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type CustomEchoValidator struct {
	Validator *playground.Validate
}

func (cv *CustomEchoValidator) Validate(i interface{}) error {
	if err := cv.Validator.Struct(i); err != nil {
		return echo.ErrBadRequest.SetInternal(err)
	}
	return nil
}

func New() *playground.Validate {
	return playground.New()
}
