package tron

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"strings"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	decred_ecdsa "github.com/decred/dcrd/dcrec/secp256k1/v4/ecdsa"
)

// CreateTRXTransaction 创建 TRX 转账交易
func (c *Client) CreateTRXTransaction(from, to string, amount int64) (map[string]interface{}, error) {
	fromHex, err := AddressToHex(from)
	if err != nil {
		return nil, fmt.Errorf("发送地址无效: %v", err)
	}

	toHex, err := AddressToHex(to)
	if err != nil {
		return nil, fmt.Errorf("接收地址无效: %v", err)
	}

	url := fmt.Sprintf("%s/wallet/createtransaction", c.apiURL)

	payload := map[string]interface{}{
		"to_address":    toHex,
		"owner_address": fromHex,
		"amount":        amount,
		"visible":       false,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if errMsg, ok := result["Error"].(string); ok {
		return nil, fmt.Errorf("创建交易失败: %s", errMsg)
	}

	return result, nil
}

// TriggerSmartContract 触发智能合约
func (c *Client) TriggerSmartContract(owner, contract, functionSelector, parameter string, feeLimit int64) (map[string]interface{}, error) {
	ownerHex, err := AddressToHex(owner)
	if err != nil {
		return nil, fmt.Errorf("发送地址无效: %v", err)
	}

	contractHex, err := AddressToHex(contract)
	if err != nil {
		return nil, fmt.Errorf("合约地址无效: %v", err)
	}

	url := fmt.Sprintf("%s/wallet/triggersmartcontract", c.apiURL)

	payload := map[string]interface{}{
		"owner_address":     ownerHex,
		"contract_address":  contractHex,
		"function_selector": functionSelector,
		"parameter":         parameter,
		"fee_limit":         feeLimit,
		"call_value":        0,
		"visible":           false,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if resultObj, ok := result["result"].(map[string]interface{}); ok {
		if okResult, ok := resultObj["result"].(bool); ok && !okResult {
			msg := "触发合约失败"
			if rawMsg, ok := resultObj["message"].(string); ok && rawMsg != "" {
				if decoded, decodeErr := hex.DecodeString(rawMsg); decodeErr == nil {
					msg = string(decoded)
				} else {
					msg = rawMsg
				}
			}
			return nil, fmt.Errorf("%s", msg)
		}
	}

	tx, ok := result["transaction"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("触发合约失败: 无交易数据")
	}

	return tx, nil
}

// BroadcastTransaction 广播交易
func (c *Client) BroadcastTransaction(signedTx map[string]interface{}) (string, error) {
	url := fmt.Sprintf("%s/wallet/broadcasttransaction", c.apiURL)

	jsonData, err := json.Marshal(signedTx)
	if err != nil {
		return "", err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if success, ok := result["result"].(bool); !ok || !success {
		errMsg := "未知错误"
		if msg, ok := result["message"].(string); ok {
			if decoded, decodeErr := hex.DecodeString(msg); decodeErr == nil {
				errMsg = string(decoded)
			} else {
				errMsg = msg
			}
		}
		return "", fmt.Errorf("广播交易失败: %s", errMsg)
	}

	txID, _ := result["txid"].(string)
	return txID, nil
}

// SignTransaction 签名交易（简化版本）
func SignTransaction(transaction map[string]interface{}, privateKeyHex string) (map[string]interface{}, error) {
	// 获取交易的原始字节
	rawDataHex, ok := transaction["raw_data_hex"].(string)
	if !ok {
		return nil, fmt.Errorf("交易数据格式错误")
	}

	// 计算交易哈希
	rawDataBytes, err := hex.DecodeString(rawDataHex)
	if err != nil {
		return nil, fmt.Errorf("交易数据解码失败: %v", err)
	}

	hash := sha256.Sum256(rawDataBytes)

	// 解析私钥并签名
	privateKeyHex = strings.TrimPrefix(privateKeyHex, "0x")
	privateKeyBytes, err := hex.DecodeString(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("私钥格式错误: %v", err)
	}
	if len(privateKeyBytes) != 32 {
		return nil, fmt.Errorf("私钥长度错误")
	}

	privateKey := secp256k1.PrivKeyFromBytes(privateKeyBytes)
	sig := decred_ecdsa.SignCompact(privateKey, hash[:], false) // 65 bytes, header + R + S
	v := sig[0] - 27
	copy(sig, sig[1:])
	sig[64] = v

	transaction["signature"] = []string{hex.EncodeToString(sig)}
	return transaction, nil
}

// ParseAmount 解析金额字符串为 sun
func ParseAmount(amountStr string) (int64, error) {
	amountInt, err := ParseTokenAmount(amountStr, 6)
	if err != nil {
		return 0, err
	}
	if !amountInt.IsInt64() {
		return 0, fmt.Errorf("金额过大")
	}
	return amountInt.Int64(), nil
}

// TxIDFromRawDataHex 计算交易哈希（SHA256(raw_data)）
func TxIDFromRawDataHex(rawDataHex string) (string, error) {
	rawDataHex = strings.TrimSpace(rawDataHex)
	if rawDataHex == "" {
		return "", fmt.Errorf("raw_data_hex 为空")
	}
	rawDataBytes, err := hex.DecodeString(rawDataHex)
	if err != nil {
		return "", fmt.Errorf("raw_data_hex 解码失败: %v", err)
	}
	hash := sha256.Sum256(rawDataBytes)
	return hex.EncodeToString(hash[:]), nil
}

// WriteDryRunOutput 写入 dry-run 结果到文件（JSON）
func WriteDryRunOutput(path string, txID string, signedTx map[string]interface{}) error {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	payload := map[string]interface{}{
		"txid":        txID,
		"transaction": signedTx,
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

// PrintRawTransaction 打印原始交易结构
func PrintRawTransaction(tx map[string]interface{}) error {
	data, err := json.MarshalIndent(tx, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化交易失败: %v", err)
	}
	fmt.Printf("\n=== raw transaction ===\n%s\n", string(data))
	return nil
}

// ParseTokenAmount 解析代币金额为最小单位
func ParseTokenAmount(amountStr string, decimals int) (*big.Int, error) {
	amountStr = strings.TrimSpace(strings.ReplaceAll(amountStr, ",", ""))
	if amountStr == "" {
		return nil, fmt.Errorf("金额不能为空")
	}
	if decimals < 0 || decimals > 30 {
		return nil, fmt.Errorf("代币精度无效: %d", decimals)
	}

	parts := strings.SplitN(amountStr, ".", 2)
	whole := parts[0]
	fraction := ""
	if len(parts) == 2 {
		fraction = parts[1]
	}
	if strings.HasPrefix(whole, "+") {
		whole = strings.TrimPrefix(whole, "+")
	}
	if strings.HasPrefix(whole, "-") {
		return nil, fmt.Errorf("金额不能为负数")
	}
	if len(fraction) > decimals {
		return nil, fmt.Errorf("金额小数位超过代币精度")
	}

	fraction = fraction + strings.Repeat("0", decimals-len(fraction))
	combined := strings.TrimLeft(whole+fraction, "0")
	if combined == "" {
		combined = "0"
	}

	amountInt, ok := new(big.Int).SetString(combined, 10)
	if !ok {
		return nil, fmt.Errorf("金额格式错误")
	}
	return amountInt, nil
}

// BuildTRC20TransferParameter 构造 TRC20 transfer(address,uint256) 参数
func BuildTRC20TransferParameter(toAddress string, amount *big.Int) (string, error) {
	toEVM, err := AddressToEVM(toAddress)
	if err != nil {
		return "", fmt.Errorf("接收地址无效: %v", err)
	}

	addressPadded := leftPadHex(toEVM, 64)
	amountHex := strings.TrimLeft(fmt.Sprintf("%x", amount), "0")
	if amountHex == "" {
		amountHex = "0"
	}
	amountPadded := leftPadHex(amountHex, 64)

	return addressPadded + amountPadded, nil
}

func leftPadHex(input string, length int) string {
	if len(input) >= length {
		return strings.ToLower(input)
	}
	return strings.Repeat("0", length-len(input)) + strings.ToLower(input)
}
