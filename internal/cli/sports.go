package cli

import "github.com/spf13/cobra"

// addSports 注册「体育场馆预约系统（dndxyyg.seu.edu.cn）」的只读查询命令。
// 骨架只占位：实现由后续提交填充，未实现时如实报 not_implemented。
func addSports(root *cobra.Command, commands *registry) {
	cmd := &cobra.Command{
		Use:   "sports",
		Short: "查询体育场馆可预约时段与我的预约（只读）",
		Args:  cobra.NoArgs,
	}
	commands.add(root, cmd, "browser_session", "read", func(*cobra.Command, []string) (result, error) {
		return result{body: object{"state": "not_implemented"}, code: 1}, nil
	})
}
