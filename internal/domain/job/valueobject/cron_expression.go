package valueobject

import (
	"errors"
	"time"

	"github.com/robfig/cron/v3"
)

type CronExpression struct {
	expression string
	schedule   cron.Schedule
}

func NewCronExpression(expr string) (CronExpression, error) {
	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	schedule, err := parser.Parse(expr)
	if err != nil {
		return CronExpression{}, errors.New("Invalid input expression input: " + err.Error())
	}
	return CronExpression{
		expression: expr,
		schedule:   schedule,
	}, nil
}

func (c CronExpression) String() string {
	return c.expression
}

func (c CronExpression) NextExecution(from time.Time) (time.Time, error) {
	if c.schedule == nil {
		return time.Time{}, errors.New("invalid cron schedule")
	}
	return c.schedule.Next(from), nil
}

func (c CronExpression) Equals(other CronExpression) bool {
	return c.expression == other.expression
}
