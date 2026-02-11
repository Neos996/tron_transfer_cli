package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"tron_transfer_cli/pkg/tron"
)

var balanceCmd = &cobra.Command{
	Use:   "balance [address]",
	Short: "查询账户余额",
	Long:  `查询 TRX 和 TRC20 代币余额`,
	Args:  cobra.MaximumNArgs(1),
	RunE:  runBalance,
}

var (
	balanceAccount string
	balanceToken   string
)

func init() {
	rootCmd.AddCommand(balanceCmd)
	
	balanceCmd.Flags().StringVarP(&balanceAccount, "account", "a", "", "账户名称（从配置文件读取）")
	balanceCmd.Flags().StringVarP(&balanceToken, "token", "t", "all", "代币类型 (trx/usdt/usdc/all)")
}

func runBalance(cmd *cobra.Command, args []string) error {
	var address string
	
	// 优先级: 命令行参数 > --account > 配置文件默认账户
	if len(args) > 0 {
		address = args[0]
	} else if balanceAccount != "" {
		address = viper.GetString(fmt.Sprintf("accounts.list.%s.address", balanceAccount))
		if address == "" {
			return fmt.Errorf("账户 '%s' 未在配置文件中找到", balanceAccount)
		}
	} else {
		defaultAccount := viper.GetString("accounts.default_sender")
		address = viper.GetString(fmt.Sprintf("accounts.list.%s.address", defaultAccount))
		if address == "" {
			return fmt.Errorf("请提供地址或在配置文件中设置默认账户")
		}
	}

	fmt.Printf("🔍 查询余额\n")
	fmt.Printf("地址: %s\n\n", address)

	client := tron.NewClient(viper.GetString("network.http_api"))

	// 查询 TRX 余额
	if balanceToken == "all" || balanceToken == "trx" {
		balance, err := client.GetTRXBalance(address)
		if err != nil {
			return fmt.Errorf("查询 TRX 余额失败: %v", err)
		}
		fmt.Printf("TRX:  %.6f TRX\n", balance)
	}

	// 查询 USDT 余额
	if balanceToken == "all" || balanceToken == "usdt" {
		usdtContract := viper.GetString("tokens.usdt.contract")
		balance, err := client.GetTRC20Balance(address, usdtContract)
		if err != nil {
			fmt.Printf("USDT: 查询失败 (%v)\n", err)
		} else {
			fmt.Printf("USDT: %.2f USDT\n", balance)
		}
	}

	// 查询 USDC 余额
	if balanceToken == "all" || balanceToken == "usdc" {
		usdcContract := viper.GetString("tokens.usdc.contract")
		balance, err := client.GetTRC20Balance(address, usdcContract)
		if err != nil {
			fmt.Printf("USDC: 查询失败 (%v)\n", err)
		} else {
			fmt.Printf("USDC: %.2f USDC\n", balance)
		}
	}

	fmt.Printf("\n🔗 区块浏览器: https://tronscan.org/#/address/%s\n", address)

	return nil
}
