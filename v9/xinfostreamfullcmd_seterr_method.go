package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoStreamFullCmdSetErrMethod struct {
	source *v9src.XInfoStreamFullCmd
}

func (h *XInfoStreamFullCmdSetErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[error](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetErr(param0)
	return nil, nil
}

func (h *XInfoStreamFullCmdSetErrMethod) GetName() string            { return "setErr" }
func (h *XInfoStreamFullCmdSetErrMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *XInfoStreamFullCmdSetErrMethod) GetIsStatic() bool          { return true }
func (h *XInfoStreamFullCmdSetErrMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *XInfoStreamFullCmdSetErrMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *XInfoStreamFullCmdSetErrMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
