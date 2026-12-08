package cli

import "github.com/spf13/cobra"

// addEvaluation 注册「本科评教（pjxt.seu.edu.cn）」的只读查询命令。
// 骨架只占位：实现由后续提交填充，未实现时如实报 not_implemented。
func addEvaluation(root *cobra.Command, commands *registry) {
	cmd := &cobra.Command{
		Use:   "evaluation",
		Short: "查询待评教与历史评教记录（只读）",
		Args:  cobra.NoArgs,
	}
	commands.add(root, cmd, "browser_session", "read", func(*cobra.Command, []string) (result, error) {
		return result{body: object{"state": "not_implemented"}, code: 1}, nil
	})
}
