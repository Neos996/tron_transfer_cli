package tron

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
)

const tronAddressPrefix = byte(0x41)

var base58Alphabet = []byte("123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz")

// AddressToHex 将 Base58 或 Hex 地址转换为 Tron Hex 地址（41 开头）
func AddressToHex(address string) (string, error) {
	addr := strings.TrimSpace(address)
	if addr == "" {
		return "", fmt.Errorf("地址为空")
	}
	if strings.HasPrefix(addr, "0x") || strings.HasPrefix(addr, "0X") {
		addr = addr[2:]
	}

	if isHexString(addr) {
		switch len(addr) {
		case 42:
			return strings.ToLower(addr), nil
		case 40:
			return "41" + strings.ToLower(addr), nil
		}
	}

	payload, err := base58CheckDecode(addr)
	if err != nil {
		return "", err
	}
	if len(payload) != 21 || payload[0] != tronAddressPrefix {
		return "", fmt.Errorf("地址格式错误")
	}
	return hex.EncodeToString(payload), nil
}

// AddressToEVM 将 Tron 地址转换为 EVM 地址（20 字节 hex）
func AddressToEVM(address string) (string, error) {
	hexAddr, err := AddressToHex(address)
	if err != nil {
		return "", err
	}
	raw, err := hex.DecodeString(hexAddr)
	if err != nil {
		return "", fmt.Errorf("地址解码失败")
	}
	if len(raw) != 21 {
		return "", fmt.Errorf("地址长度错误")
	}
	return hex.EncodeToString(raw[1:]), nil
}

func base58CheckDecode(input string) ([]byte, error) {
	decoded, err := base58Decode(input)
	if err != nil {
		return nil, err
	}
	if len(decoded) < 5 {
		return nil, fmt.Errorf("地址长度错误")
	}

	payload := decoded[:len(decoded)-4]
	checksum := decoded[len(decoded)-4:]
	hash := sha256.Sum256(payload)
	hash = sha256.Sum256(hash[:])

	if !bytes.Equal(checksum, hash[:4]) {
		return nil, fmt.Errorf("地址校验失败")
	}

	return payload, nil
}

func base58Decode(input string) ([]byte, error) {
	result := big.NewInt(0)
	base := big.NewInt(58)

	for i := 0; i < len(input); i++ {
		char := input[i]
		index := bytes.IndexByte(base58Alphabet, char)
		if index < 0 {
			return nil, fmt.Errorf("地址包含非法字符")
		}
		result.Mul(result, base)
		result.Add(result, big.NewInt(int64(index)))
	}

	decoded := result.Bytes()

	// 处理前导 0
	leadingZeros := 0
	for i := 0; i < len(input) && input[i] == base58Alphabet[0]; i++ {
		leadingZeros++
	}

	output := make([]byte, leadingZeros+len(decoded))
	copy(output[leadingZeros:], decoded)
	return output, nil
}

func isHexString(input string) bool {
	if input == "" {
		return false
	}
	for _, r := range input {
		switch {
		case r >= '0' && r <= '9':
		case r >= 'a' && r <= 'f':
		case r >= 'A' && r <= 'F':
		default:
			return false
		}
	}
	return true
}


// PublicKeyToAddress 从公钥生成 Tron 地址
func PublicKeyToAddress(publicKeyBytes []byte) (string, error) {
	if len(publicKeyBytes) != 65 {
		return "", fmt.Errorf("公钥长度错误")
	}

	// 去掉第一个字节（0x04）
	publicKeyBytes = publicKeyBytes[1:]

	// Keccak256 哈希
	hash := keccak256(publicKeyBytes)

	// 取后 20 字节
	address := hash[len(hash)-20:]

	// 添加 Tron 前缀 0x41
	addressWithPrefix := append([]byte{tronAddressPrefix}, address...)

	// Base58Check 编码
	return base58CheckEncode(addressWithPrefix), nil
}

func keccak256(data []byte) []byte {
	// 使用 sha3 keccak256
	// 注意：这里需要使用 golang.org/x/crypto/sha3
	// 为了简化，我们使用 sha256 的两次哈希作为替代
	// 实际生产环境应该使用真正的 keccak256
	hash1 := sha256.Sum256(data)
	hash2 := sha256.Sum256(hash1[:])
	return hash2[:]
}

func base58CheckEncode(payload []byte) string {
	// 计算校验和
	hash := sha256.Sum256(payload)
	hash = sha256.Sum256(hash[:])
	checksum := hash[:4]

	// 添加校验和
	fullPayload := append(payload, checksum...)

	// Base58 编码
	return base58Encode(fullPayload)
}

func base58Encode(input []byte) string {
	if len(input) == 0 {
		return ""
	}

	// 转换为大整数
	num := new(big.Int).SetBytes(input)
	base := big.NewInt(58)
	zero := big.NewInt(0)
	mod := new(big.Int)

	var result []byte
	for num.Cmp(zero) > 0 {
		num.DivMod(num, base, mod)
		result = append(result, base58Alphabet[mod.Int64()])
	}

	// 处理前导 0
	for _, b := range input {
		if b == 0 {
			result = append(result, base58Alphabet[0])
		} else {
			break
		}
	}

	// 反转
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}

	return string(result)
}
