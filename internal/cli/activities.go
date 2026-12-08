package cli

import "github.com/spf13/cobra"

// addActivities 注册「学生第二课堂（dekt.seu.edu.cn）」的只读查询命令。
// 骨架只占位：实现由后续提交填充，未实现时如实报 not_implemented。
func addActivities(root *cobra.Command, commands *registry) {
	cmd := &cobra.Command{
		Use:   "activities",
		Short: "查询第二课堂活动与学时（只读）",
		Args:  cobra.NoArgs,
	}
	commands.add(root, cmd, "browser_session", "read", func(*cobra.Command, []string) (result, error) {
		return result{body: object{"state": "not_implemented"}, code: 1}, nil
	})
}
