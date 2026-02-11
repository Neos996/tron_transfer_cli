package tron

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
)

type Client struct {
	apiURL string
}

func NewClient(apiURL string) *Client {
	return &Client{
		apiURL: apiURL,
	}
}

// GetTRXBalance 查询 TRX 余额
func (c *Client) GetTRXBalance(address string) (float64, error) {
	url := fmt.Sprintf("%s/v1/accounts/%s", c.apiURL, address)

	resp, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return 0, err
	}

	data, ok := result["data"].([]interface{})
	if !ok || len(data) == 0 {
		return 0, nil
	}

	account, ok := data[0].(map[string]interface{})
	if !ok {
		return 0, nil
	}

	balance, ok := account["balance"].(float64)
	if !ok {
		return 0, nil
	}

	// TRX 有 6 位小数
	return balance / 1000000, nil
}

// GetTRC20Balance 查询 TRC20 代币余额
func (c *Client) GetTRC20Balance(address, contractAddress string) (float64, error) {
	// 将地址转换为 EVM 格式（20 字节）
	evmAddr, err := AddressToEVM(address)
	if err != nil {
		return 0, fmt.Errorf("地址转换失败: %v", err)
	}

	// 构建 balanceOf(address) 参数
	parameter := padHex(evmAddr, 64)

	// 调用智能合约
	url := fmt.Sprintf("%s/wallet/triggerconstantcontract", c.apiURL)

	contractHex, err := AddressToHex(contractAddress)
	if err != nil {
		return 0, fmt.Errorf("合约地址无效: %v", err)
	}

	payload := map[string]interface{}{
		"owner_address":     "410000000000000000000000000000000000000000",
		"contract_address":  contractHex,
		"function_selector": "balanceOf(address)",
		"parameter":         parameter,
		"visible":           false,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return 0, err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}

	var apiResult map[string]interface{}
	if err := json.Unmarshal(body, &apiResult); err != nil {
		return 0, err
	}

	// 检查是否有错误
	if resultObj, ok := apiResult["result"].(map[string]interface{}); ok {
		if code, ok := resultObj["code"].(string); ok && code != "" {
			return 0, fmt.Errorf("查询失败: %s", code)
		}
	}

	// 获取返回值
	constantResult, ok := apiResult["constant_result"].([]interface{})
	if !ok || len(constantResult) == 0 {
		return 0, nil
	}

	balanceHex, ok := constantResult[0].(string)
	if !ok {
		return 0, nil
	}

	// 解析余额
	balance := new(big.Int)
	balance.SetString(balanceHex, 16)

	// 转换为浮点数（假设 6 位小数）
	balanceFloat := new(big.Float).SetInt(balance)
	divisor := new(big.Float).SetInt(big.NewInt(1000000))
	resultFloat := new(big.Float).Quo(balanceFloat, divisor)

	finalResult, _ := resultFloat.Float64()
	return finalResult, nil
}

func padHex(input string, length int) string {
	if len(input) >= length {
		return strings.ToLower(input)
	}
	return strings.Repeat("0", length-len(input)) + strings.ToLower(input)
}

// TransferTRX 转账 TRX
func (c *Client) TransferTRX(privateKey, fromAddress, toAddress, amount string) (string, error) {
	amountSun, err := ParseAmount(amount)
	if err != nil {
		return "", fmt.Errorf("解析转账金额失败: %v", err)
	}

	tx, err := c.CreateTRXTransaction(fromAddress, toAddress, amountSun)
	if err != nil {
		return "", err
	}

	signedTx, err := SignTransaction(tx, privateKey)
	if err != nil {
		return "", err
	}

	return c.BroadcastTransaction(signedTx)
}

// TransferTRC20 转账 TRC20 代币
func (c *Client) TransferTRC20(privateKey, fromAddress, toAddress, contractAddress, amount string, decimals int, feeLimit int64) (string, error) {
	amountInt, err := ParseTokenAmount(amount, decimals)
	if err != nil {
		return "", fmt.Errorf("解析代币金额失败: %v", err)
	}

	parameter, err := BuildTRC20TransferParameter(toAddress, amountInt)
	if err != nil {
		return "", err
	}

	tx, err := c.TriggerSmartContract(fromAddress, contractAddress, "transfer(address,uint256)", parameter, feeLimit)
	if err != nil {
		return "", err
	}

	signedTx, err := SignTransaction(tx, privateKey)
	if err != nil {
		return "", err
	}

	return c.BroadcastTransaction(signedTx)
}
