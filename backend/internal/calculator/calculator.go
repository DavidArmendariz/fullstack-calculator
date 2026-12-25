package calculator

const MaxDecimalPlaces = 20

type Options struct {
	Rounding      RoundingMode
	DecimalPlaces *int
}

type Calculator struct {
	limits Limits
}

func New(limits Limits) *Calculator {
	return &Calculator{limits: limits}
}

func (c *Calculator) Evaluate(expression string, opts Options) (string, error) {
	if !opts.Rounding.valid() {
		return "", newError(KindInvalidOption, NoPosition, "unknown rounding mode")
	}
	if p := opts.DecimalPlaces; p != nil && (*p < 0 || *p > MaxDecimalPlaces) {
		return "", newError(KindInvalidOption, NoPosition, "decimal places must be between 0 and %d", MaxDecimalPlaces)
	}
	node, err := Parse(expression, c.limits)
	if err != nil {
		return "", err
	}
	v, err := (&evaluator{limits: c.limits}).eval(node)
	if err != nil {
		return "", err
	}
	return formatValue(v, opts), nil
}
