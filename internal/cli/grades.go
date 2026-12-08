package cli

import "github.com/spf13/cobra"

// addGrades 注册「研究生成绩（ehall 我的成绩应用）」的只读查询命令。
// 骨架只占位：实现由后续提交填充，未实现时如实报 not_implemented。
func addGrades(root *cobra.Command, commands *registry) {
	cmd := &cobra.Command{
		Use:   "grades",
		Short: "查询研究生成绩、学分与规格化平均成绩（只读）",
		Args:  cobra.NoArgs,
	}
	commands.add(root, cmd, "browser_session", "read", func(*cobra.Command, []string) (result, error) {
		return result{body: object{"state": "not_implemented"}, code: 1}, nil
	})
}
