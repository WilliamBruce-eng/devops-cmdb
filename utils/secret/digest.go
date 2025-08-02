package secret

import (
	"crypto/md5"
	"fmt"
	"strings"

	"Micro/plugin/logger"

	"github.com/sirupsen/logrus"
)

var MD5Salt = "Sf39gfS%&22_123JJF"

func Digest(digest string, plain string) string {
	var encrypted string
	var err error
	if "md5" == digest {
		encrypted = md5Crypt(plain, MD5Salt)
	}
	if "aes" == digest {
		encrypted, err = AesEncryptCBC(plain)
		if err != nil {
			logger.Fatalf("Cannot encrypt: "+plain, logrus.Fields{
				"err": err,
			})
			return ""
		}
	}
	return encrypted
}

// 字符串md5加盐加密
// @params str 需要加密的字符串
// @params salt interface{} 加密的盐
// @return str 返回md5码
func md5Crypt(str string, salt ...interface{}) string {
	if l := len(salt); l > 0 {
		slice := make([]string, l+1)
		str = fmt.Sprintf(str+strings.Join(slice, "%v"), salt...)
	}
	return fmt.Sprintf("%x", md5.Sum([]byte(str)))
}

func UnDigest(digest string, encrypted string) string {
	if "aes" == digest {
		decrypt, err := AesDecryptCBC(encrypted)
		if err != nil {
			return ""
		}
		return decrypt
	}
	return "unsupported digest " + digest
}
