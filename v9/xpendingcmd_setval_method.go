package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type XPendingCmdSetValMethod struct {
	source *v9src.XPendingCmd
}

func (h *XPendingCmdSetValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[*v9src.XPending](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetVal(param0)
	return nil, nil
}

func (h *XPendingCmdSetValMethod) GetName() string            { return "setVal" }
func (h *XPendingCmdSetValMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *XPendingCmdSetValMethod) GetIsStatic() bool          { return true }
func (h *XPendingCmdSetValMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *XPendingCmdSetValMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *XPendingCmdSetValMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
