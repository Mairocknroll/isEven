package iseven

// ต้อง import path เต็มๆ ที่ประกาศไว้ใน go.mod
import "github.com/Mairocknroll/isEven/internal"

func IsEven(n int) bool {
	return internal.SecretFunction(n)
}
