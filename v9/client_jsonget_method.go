package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientJSONGetMethod struct {
	source *v9src.Client
}

func (h *ClientJSONGetMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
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

	ret0 := h.source.JSONGet(ctx.GoContext(), param1, param2...)
	return data.NewClassValue(NewJSONCmdClassFrom(ret0), ctx), nil
}

func (h *ClientJSONGetMethod) GetName() string            { return "jSONGet" }
func (h *ClientJSONGetMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientJSONGetMethod) GetIsStatic() bool          { return true }
func (h *ClientJSONGetMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *ClientJSONGetMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *ClientJSONGetMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
