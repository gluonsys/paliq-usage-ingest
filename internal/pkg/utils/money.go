package utils

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
)

var (
	HundredBigFloat = big.NewFloat(100.00) // Define 100.00 multiplicative/divisive factor
)

func GetIntNumeratorAndFactor(decimal float64) (int64, int) {
	characteristic := int64(decimal)
	mantissa := strings.Split(fmt.Sprintf("%f", decimal), ".")[1]
	mantissaIntVal, _ := strconv.ParseInt(mantissa, 10, 64)
	mantissaDigitsLength := len(mantissa)
	return characteristic*int64(math.Pow10(mantissaDigitsLength)) + mantissaIntVal, mantissaDigitsLength
}

func CentsToDollar(cents int64) float64 {
	return math.Round((float64(cents)/100.0)*100) / 100
}

func GetDiscountFactor(discountPercent float64) *big.Float {
	discountPercentageBigFloat := big.NewFloat(discountPercent)
	discountPercentageBigFloat.Quo(discountPercentageBigFloat, HundredBigFloat)
	return discountPercentageBigFloat
}
