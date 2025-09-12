package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientZAddNXMethod struct {
	source *v9src.Client
}

func (h *ClientZAddNXMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	param2 := make([]v9src.Z, 0)
	v, _ := ctx.GetIndexValue(1)
	if av, ok := v.(*data.ArrayValue); ok {
		for _, avv := range av.Value {
			if vv, err := utils.Convert[v9src.Z](avv); err == nil {
				param2 = append(param2, vv)
			}
		}
	}

	ret0 := h.source.ZAddNX(ctx.GoContext(), param1, param2...)
	return data.NewClassValue(NewIntCmdClassFrom(ret0), ctx), nil
}

func (h *ClientZAddNXMethod) GetName() string            { return "zAddNX" }
func (h *ClientZAddNXMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientZAddNXMethod) GetIsStatic() bool          { return true }
func (h *ClientZAddNXMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *ClientZAddNXMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *ClientZAddNXMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
