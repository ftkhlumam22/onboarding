package helper

func Separator(num int) string {
	var numStr string
	for i := num; i > 0; i-- {
		numStr += "="
	}
	return numStr
}
