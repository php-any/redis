package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type XAutoClaimJustIDCmdSetValMethod struct {
	source *v9src.XAutoClaimJustIDCmd
}

func (h *XAutoClaimJustIDCmdSetValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[[]string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param1, err := utils.ConvertFromIndex[string](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetVal(param0, param1)
	return nil, nil
}

func (h *XAutoClaimJustIDCmdSetValMethod) GetName() string            { return "setVal" }
func (h *XAutoClaimJustIDCmdSetValMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *XAutoClaimJustIDCmdSetValMethod) GetIsStatic() bool          { return true }
func (h *XAutoClaimJustIDCmdSetValMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
		node.NewParameter(nil, "param1", 1, nil, nil),
	}
}
func (h *XAutoClaimJustIDCmdSetValMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
		node.NewVariable(nil, "param1", 1, nil),
	}
}
func (h *XAutoClaimJustIDCmdSetValMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
