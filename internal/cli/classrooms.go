package cli

import "github.com/spf13/cobra"

// addClassrooms 注册「教室查借（its.seu.edu.cn）」的只读查询命令。
// 骨架只占位：实现由后续提交填充，未实现时如实报 not_implemented。
func addClassrooms(root *cobra.Command, commands *registry) {
	cmd := &cobra.Command{
		Use:   "classrooms",
		Short: "查询教室占用与可借情况（只读）",
		Args:  cobra.NoArgs,
	}
	commands.add(root, cmd, "browser_session", "read", func(*cobra.Command, []string) (result, error) {
		return result{body: object{"state": "not_implemented"}, code: 1}, nil
	})
}
