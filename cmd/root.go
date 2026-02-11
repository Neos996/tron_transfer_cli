package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   "tron-cli",
	Short: "Tron 转账命令行工具",
	Long: `Tron 转账命令行工具
	
支持功能：
  - 查询余额
  - TRX 转账
  - TRC20 代币转账（USDT, USDC等）
  - 批量转账
  - 交易查询`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "配置文件路径 (默认: ./config.yaml)")
	rootCmd.PersistentFlags().String("network", "", "网络类型 (mainnet/shasta/nile)")
	
	viper.BindPFlag("network.type", rootCmd.PersistentFlags().Lookup("network"))
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.AddConfigPath(".")
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
	}

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {
		fmt.Fprintln(os.Stderr, "使用配置文件:", viper.ConfigFileUsed())
	} else {
		fmt.Fprintf(os.Stderr, "警告: 无法读取配置文件: %v\n", err)
	}
}
