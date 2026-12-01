package instance

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// newPublicID 生成实例的公开标识（16 字节随机数的十六进制）。
func newPublicID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		// crypto/rand 失败极罕见，退回时间戳保证仍能创建
		return fmt.Sprintf("t%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}
