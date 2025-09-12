package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerJSONArrIndexWithArgsMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerJSONArrIndexWithArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[string](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param3, err := utils.ConvertFromIndex[*v9src.JSONArrIndexArgs](ctx, 2)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	param4 := make([]interface{}, 0)
	v, _ := ctx.GetIndexValue(3)
	if av, ok := v.(*data.ArrayValue); ok {
		for _, avv := range av.Value {
			switch vv := avv.(type) {
			case data.GetSource:
				param4 = append(param4, vv.GetSource())
			case *data.ClassValue:
				if p, ok := vv.Class.(data.GetSource); ok {
					param4 = append(param4, p.GetSource())
				} else {
					param4 = append(param4, vv)
				}
			case *data.AnyValue:
				param4 = append(param4, vv.Value)
			default:
				param4 = append(param4, avv)
			}
		}
	}

	ret0 := h.source.JSONArrIndexWithArgs(ctx.GoContext(), param1, param2, param3, param4...)
	return data.NewClassValue(NewIntSliceCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerJSONArrIndexWithArgsMethod) GetName() string            { return "jSONArrIndexWithArgs" }
func (h *PipelinerJSONArrIndexWithArgsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerJSONArrIndexWithArgsMethod) GetIsStatic() bool          { return true }
func (h *PipelinerJSONArrIndexWithArgsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
		node.NewParameter(nil, "param3", 2, nil, nil),
		node.NewParameter(nil, "param4", 3, nil, nil),
	}
}
func (h *PipelinerJSONArrIndexWithArgsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
		node.NewVariable(nil, "param3", 2, nil),
		node.NewVariable(nil, "param4", 3, nil),
	}
}
func (h *PipelinerJSONArrIndexWithArgsMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
