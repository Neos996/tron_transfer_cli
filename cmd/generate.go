package cmd

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	"github.com/spf13/cobra"
	"tron_transfer_cli/pkg/tron"
)

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "生成新的 Tron 钱包",
	Long:  `生成一个新的 Tron 钱包，包含私钥和地址`,
	RunE:  runGenerate,
}

var (
	generateCount int
)

func init() {
	rootCmd.AddCommand(generateCmd)
	generateCmd.Flags().IntVarP(&generateCount, "count", "n", 1, "生成钱包数量")
}

func runGenerate(cmd *cobra.Command, args []string) error {
	fmt.Printf("🔐 生成 Tron 钱包\n")
	fmt.Printf("================\n\n")

	for i := 0; i < generateCount; i++ {
		if generateCount > 1 {
			fmt.Printf("钱包 #%d:\n", i+1)
		}

		// 生成私钥
		privateKey, address, err := generateWallet()
		if err != nil {
			return fmt.Errorf("生成钱包失败: %v", err)
		}

		// 显示信息
		fmt.Printf("私钥: %s\n", privateKey)
		fmt.Printf("地址: %s\n", address)
		fmt.Printf("🔗 区块浏览器: https://tronscan.org/#/address/%s\n", address)

		if generateCount > 1 {
			fmt.Println()
		}
	}

	fmt.Println()
	fmt.Printf("⚠️  重要提示:\n")
	fmt.Printf("1. 请安全保存私钥，不要分享给任何人\n")
	fmt.Printf("2. 私钥丢失将无法找回\n")
	fmt.Printf("3. 建议先在测试网测试\n")
	fmt.Printf("4. 可以将账户添加到 config.yaml 中使用\n")

	return nil
}

func generateWallet() (privateKeyHex string, address string, err error) {
	// 生成 32 字节随机私钥
	privateKeyBytes := make([]byte, 32)
	_, err = rand.Read(privateKeyBytes)
	if err != nil {
		return "", "", err
	}

	// 转换为 secp256k1 私钥
	privateKey := secp256k1.PrivKeyFromBytes(privateKeyBytes)

	// 获取公钥
	publicKey := privateKey.PubKey()

	// 计算地址
	address, err = tron.PublicKeyToAddress(publicKey.SerializeUncompressed())
	if err != nil {
		return "", "", err
	}

	privateKeyHex = hex.EncodeToString(privateKeyBytes)
	return privateKeyHex, address, nil
}
