package python

import (
	"fmt"
	"os/exec"
)

// CheckDependencies 检查 Python 依赖是否已安装，如果缺失则尝试自动安装
func CheckDependencies() error {
	// 执行 Python 依赖检查脚本
	cmd := exec.Command("python3", "scripts/check_dependencies.py")

	// 执行命令并获取输出
	output, err := cmd.CombinedOutput()

	// 打印检查结果
	fmt.Print(string(output))

	if err != nil {
		// 依赖检查失败，尝试自动安装
		fmt.Println("\n正在尝试自动安装 Python 依赖...")

		installCmd := exec.Command("pip3", "install", "-r", "scripts/requirements.txt")
		installOutput, installErr := installCmd.CombinedOutput()

		fmt.Print(string(installOutput))

		if installErr != nil {
			return fmt.Errorf("自动安装依赖失败，请手动运行: pip3 install -r scripts/requirements.txt")
		}

		// 安装成功后再次检查
		fmt.Println("\n重新检查依赖...")
		checkCmd := exec.Command("python3", "scripts/check_dependencies.py")
		checkOutput, checkErr := checkCmd.CombinedOutput()

		fmt.Print(string(checkOutput))

		if checkErr != nil {
			return fmt.Errorf("依赖安装后检查仍然失败，请手动检查")
		}

		fmt.Println("✓ Python 依赖自动安装成功")
	}

	return nil
}
