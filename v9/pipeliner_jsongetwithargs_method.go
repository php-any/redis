package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerJSONGetWithArgsMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerJSONGetWithArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[*v9src.JSONGetArgs](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	param3 := make([]string, 0)
	v, _ := ctx.GetIndexValue(2)
	if av, ok := v.(*data.ArrayValue); ok {
		for _, avv := range av.Value {
			if vv, err := utils.Convert[string](avv); err == nil {
				param3 = append(param3, vv)
			}
		}
	}

	ret0 := h.source.JSONGetWithArgs(ctx.GoContext(), param1, param2, param3...)
	return data.NewClassValue(NewJSONCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerJSONGetWithArgsMethod) GetName() string            { return "jSONGetWithArgs" }
func (h *PipelinerJSONGetWithArgsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerJSONGetWithArgsMethod) GetIsStatic() bool          { return true }
func (h *PipelinerJSONGetWithArgsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
		node.NewParameter(nil, "param3", 2, nil, nil),
	}
}
func (h *PipelinerJSONGetWithArgsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
		node.NewVariable(nil, "param3", 2, nil),
	}
}
func (h *PipelinerJSONGetWithArgsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
