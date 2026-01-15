package main

func main() {}

// implAdd implements addition
func implAdd(a int64, b int64) int64 {
	return a + b
}

// implSubtract implements subtraction
func implSubtract(a int64, b int64) int64 {
	return a - b
}

// implMultiply implements multiplication
func implMultiply(a int64, b int64) int64 {
	return a * b
}

// implDivide implements division with error handling
func implDivide(a int64, b int64) (int64, error) {
	if b == 0 {
		return 0, ArithmeticErrorDivideByZero
	}
	return a / b, nil
}

// implEqual checks if two numbers are equal
func implEqual(a int64, b int64) bool {
	return a == b
}
