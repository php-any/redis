package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientWatchMethod struct {
	source *v9src.Client
}

func (h *ClientWatchMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[func(*v9src.Tx) error](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	param2 := make([]string, 0)
	v, _ := ctx.GetIndexValue(1)
	if av, ok := v.(*data.ArrayValue); ok {
		for _, avv := range av.Value {
			if vv, err := utils.Convert[string](avv); err == nil {
				param2 = append(param2, vv)
			}
		}
	}

	ret0 := h.source.Watch(ctx.GoContext(), param1, param2...)
	return data.NewAnyValue(ret0), nil
}

func (h *ClientWatchMethod) GetName() string            { return "watch" }
func (h *ClientWatchMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientWatchMethod) GetIsStatic() bool          { return true }
func (h *ClientWatchMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *ClientWatchMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *ClientWatchMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
