package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type CMSInfoCmdSetErrMethod struct {
	source *v9src.CMSInfoCmd
}

func (h *CMSInfoCmdSetErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[error](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetErr(param0)
	return nil, nil
}

func (h *CMSInfoCmdSetErrMethod) GetName() string            { return "setErr" }
func (h *CMSInfoCmdSetErrMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *CMSInfoCmdSetErrMethod) GetIsStatic() bool          { return true }
func (h *CMSInfoCmdSetErrMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *CMSInfoCmdSetErrMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *CMSInfoCmdSetErrMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
