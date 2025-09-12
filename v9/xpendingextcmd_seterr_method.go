package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type XPendingExtCmdSetErrMethod struct {
	source *v9src.XPendingExtCmd
}

func (h *XPendingExtCmdSetErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[error](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetErr(param0)
	return nil, nil
}

func (h *XPendingExtCmdSetErrMethod) GetName() string            { return "setErr" }
func (h *XPendingExtCmdSetErrMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *XPendingExtCmdSetErrMethod) GetIsStatic() bool          { return true }
func (h *XPendingExtCmdSetErrMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *XPendingExtCmdSetErrMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *XPendingExtCmdSetErrMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
