package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type StringSliceCmdSetValMethod struct {
	source *v9src.StringSliceCmd
}

func (h *StringSliceCmdSetValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[[]string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetVal(param0)
	return nil, nil
}

func (h *StringSliceCmdSetValMethod) GetName() string            { return "setVal" }
func (h *StringSliceCmdSetValMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *StringSliceCmdSetValMethod) GetIsStatic() bool          { return true }
func (h *StringSliceCmdSetValMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *StringSliceCmdSetValMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *StringSliceCmdSetValMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
