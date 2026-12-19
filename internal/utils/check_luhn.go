package utils

import "strconv"

func CheckLuhn(orderNumber string) bool {
	orderLen := len(orderNumber)

	if orderLen == 0 {
		return false
	}

	sum := 0
	parity := orderLen % 2

	for i := 0; i < orderLen; i++ {
		digit, err := strconv.Atoi(string(orderNumber[i]))

		if err != nil {
			return false
		}

		if i%2 == parity {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}

		sum += digit
	}

	return sum%10 == 0
}
