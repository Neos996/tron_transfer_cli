package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"tron_transfer_cli/pkg/tron"
)

var transferCmd = &cobra.Command{
	Use:   "transfer",
	Short: "转账",
	Long:  `转账 TRX 或 TRC20 代币`,
}

var trxCmd = &cobra.Command{
	Use:   "trx <to_address> <amount>",
	Short: "转账 TRX",
	Args:  cobra.ExactArgs(2),
	RunE:  runTransferTRX,
}

var usdtCmd = &cobra.Command{
	Use:   "usdt <to_address> <amount>",
	Short: "转账 USDT",
	Args:  cobra.ExactArgs(2),
	RunE:  runTransferUSDT,
}

var (
	transferFrom string
	skipConfirm  bool
	dryRun       bool
	dryRunOutput string
	showRaw      bool
)

func init() {
	rootCmd.AddCommand(transferCmd)
	transferCmd.AddCommand(trxCmd)
	transferCmd.AddCommand(usdtCmd)

	transferCmd.PersistentFlags().StringVarP(&transferFrom, "from", "f", "", "发送账户名称（从配置文件读取）")
	transferCmd.PersistentFlags().BoolVarP(&skipConfirm, "yes", "y", false, "跳过确认")
	transferCmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "只创建并签名交易，不广播")
	transferCmd.PersistentFlags().StringVar(&dryRunOutput, "dry-run-output", "", "dry-run 输出 JSON 文件路径")
	transferCmd.PersistentFlags().BoolVar(&showRaw, "raw", false, "输出原始交易结构")
}

func runTransferTRX(cmd *cobra.Command, args []string) error {
	toAddress := args[0]
	amount := args[1]

	// 获取发送账户
	fromAccount, privateKey, err := getAccountInfo()
	if err != nil {
		return err
	}

	fmt.Printf("🚀 TRX 转账\n")
	fmt.Printf("从:   %s\n", fromAccount)
	fmt.Printf("到:   %s\n", toAddress)
	fmt.Printf("金额: %s TRX\n\n", amount)

	// 确认
	if !skipConfirm && !confirm("确认转账？") {
		fmt.Println("已取消")
		return nil
	}

	client := tron.NewClient(viper.GetString("network.http_api"))

	if dryRun {
		amountSun, err := tron.ParseAmount(amount)
		if err != nil {
			return fmt.Errorf("解析转账金额失败: %v", err)
		}
		tx, err := client.CreateTRXTransaction(fromAccount, toAddress, amountSun)
		if err != nil {
			return fmt.Errorf("创建交易失败: %v", err)
		}
		signedTx, err := tron.SignTransaction(tx, privateKey)
		if err != nil {
			return fmt.Errorf("签名失败: %v", err)
		}
		rawDataHex, _ := signedTx["raw_data_hex"].(string)
		txID, err := tron.TxIDFromRawDataHex(rawDataHex)
		if err != nil {
			return fmt.Errorf("计算交易哈希失败: %v", err)
		}
		if err := tron.WriteDryRunOutput(dryRunOutput, txID, signedTx); err != nil {
			return fmt.Errorf("写入 dry-run 输出失败: %v", err)
		}
		fmt.Printf("\n✅ Dry-run 完成（未广播）\n")
		fmt.Printf("交易哈希: %s\n", txID)
		fmt.Printf("raw_data_hex: %s\n", rawDataHex)
		fmt.Printf("signature: %v\n", signedTx["signature"])
		if showRaw {
			if err := tron.PrintRawTransaction(signedTx); err != nil {
				return err
			}
		}
		return nil
	}

	txID, err := client.TransferTRX(privateKey, fromAccount, toAddress, amount)
	if err != nil {
		return fmt.Errorf("转账失败: %v", err)
	}

	fmt.Printf("\n✅ 转账成功！\n")
	fmt.Printf("交易哈希: %s\n", txID)
	fmt.Printf("🔗 查看交易: https://tronscan.org/#/transaction/%s\n", txID)

	return nil
}

func runTransferUSDT(cmd *cobra.Command, args []string) error {
	toAddress := args[0]
	amount := args[1]

	// 获取发送账户
	fromAccount, privateKey, err := getAccountInfo()
	if err != nil {
		return err
	}

	usdtContract := viper.GetString("tokens.usdt.contract")
	if usdtContract == "" {
		return fmt.Errorf("USDT 合约地址未配置")
	}
	decimals := viper.GetInt("tokens.usdt.decimals")
	if decimals == 0 {
		decimals = 6
	}
	feeLimit := viper.GetInt64("transfer.fee_limit")
	if feeLimit == 0 {
		feeLimit = 100000000
	}

	fmt.Printf("🚀 USDT 转账\n")
	fmt.Printf("从:   %s\n", fromAccount)
	fmt.Printf("到:   %s\n", toAddress)
	fmt.Printf("金额: %s USDT\n\n", amount)

	// 确认
	if !skipConfirm && !confirm("确认转账？") {
		fmt.Println("已取消")
		return nil
	}

	client := tron.NewClient(viper.GetString("network.http_api"))

	if dryRun {
		amountInt, err := tron.ParseTokenAmount(amount, decimals)
		if err != nil {
			return fmt.Errorf("解析代币金额失败: %v", err)
		}
		parameter, err := tron.BuildTRC20TransferParameter(toAddress, amountInt)
		if err != nil {
			return fmt.Errorf("构造合约参数失败: %v", err)
		}
		tx, err := client.TriggerSmartContract(fromAccount, usdtContract, "transfer(address,uint256)", parameter, feeLimit)
		if err != nil {
			return fmt.Errorf("创建交易失败: %v", err)
		}
		signedTx, err := tron.SignTransaction(tx, privateKey)
		if err != nil {
			return fmt.Errorf("签名失败: %v", err)
		}
		rawDataHex, _ := signedTx["raw_data_hex"].(string)
		txID, err := tron.TxIDFromRawDataHex(rawDataHex)
		if err != nil {
			return fmt.Errorf("计算交易哈希失败: %v", err)
		}
		if err := tron.WriteDryRunOutput(dryRunOutput, txID, signedTx); err != nil {
			return fmt.Errorf("写入 dry-run 输出失败: %v", err)
		}
		fmt.Printf("\n✅ Dry-run 完成（未广播）\n")
		fmt.Printf("交易哈希: %s\n", txID)
		fmt.Printf("raw_data_hex: %s\n", rawDataHex)
		fmt.Printf("signature: %v\n", signedTx["signature"])
		if showRaw {
			if err := tron.PrintRawTransaction(signedTx); err != nil {
				return err
			}
		}
		return nil
	}

	txID, err := client.TransferTRC20(privateKey, fromAccount, toAddress, usdtContract, amount, decimals, feeLimit)
	if err != nil {
		return fmt.Errorf("转账失败: %v", err)
	}

	fmt.Printf("\n✅ 转账成功！\n")
	fmt.Printf("交易哈希: %s\n", txID)
	fmt.Printf("🔗 查看交易: https://tronscan.org/#/transaction/%s\n", txID)

	return nil
}

func getAccountInfo() (address string, privateKey string, err error) {
	var accountName string

	if transferFrom != "" {
		accountName = transferFrom
	} else {
		accountName = viper.GetString("accounts.default_sender")
	}

	address = viper.GetString(fmt.Sprintf("accounts.list.%s.address", accountName))
	privateKey = viper.GetString(fmt.Sprintf("accounts.list.%s.private_key", accountName))

	if address == "" || privateKey == "" {
		return "", "", fmt.Errorf("账户 '%s' 未在配置文件中找到或配置不完整", accountName)
	}

	return address, privateKey, nil
}

func confirm(prompt string) bool {
	fmt.Printf("%s (y/N): ", prompt)
	var response string
	fmt.Scanln(&response)
	response = strings.ToLower(strings.TrimSpace(response))
	return response == "y" || response == "yes"
}
