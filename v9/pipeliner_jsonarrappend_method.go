package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerJSONArrAppendMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerJSONArrAppendMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[string](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	param3 := make([]interface{}, 0)
	v, _ := ctx.GetIndexValue(2)
	if av, ok := v.(*data.ArrayValue); ok {
		for _, avv := range av.Value {
			switch vv := avv.(type) {
			case data.GetSource:
				param3 = append(param3, vv.GetSource())
			case *data.ClassValue:
				if p, ok := vv.Class.(data.GetSource); ok {
					param3 = append(param3, p.GetSource())
				} else {
					param3 = append(param3, vv)
				}
			case *data.AnyValue:
				param3 = append(param3, vv.Value)
			default:
				param3 = append(param3, avv)
			}
		}
	}

	ret0 := h.source.JSONArrAppend(ctx.GoContext(), param1, param2, param3...)
	return data.NewClassValue(NewIntSliceCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerJSONArrAppendMethod) GetName() string            { return "jSONArrAppend" }
func (h *PipelinerJSONArrAppendMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerJSONArrAppendMethod) GetIsStatic() bool          { return true }
func (h *PipelinerJSONArrAppendMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
		node.NewParameter(nil, "param3", 2, nil, nil),
	}
}
func (h *PipelinerJSONArrAppendMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
		node.NewVariable(nil, "param3", 2, nil),
	}
}
func (h *PipelinerJSONArrAppendMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
