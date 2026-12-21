package extra

import (
	"fmt"
	"strconv"
)

// ConvStringToUint64 aceita só decimal. Precisa concordar com os middlewares (strconv): se aceitasse
// "0x1F" ou "12abc", a rota agiria sobre um ID que a checagem de acesso não viu.
func ConvStringToUint64(s string) (uint64, error) {
	return strconv.ParseUint(s, 10, 64)
}

func ConvUint64ToString(u uint64) string {
	return fmt.Sprintf("%d", u)
}
