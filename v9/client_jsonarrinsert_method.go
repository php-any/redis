package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientJSONArrInsertMethod struct {
	source *v9src.Client
}

func (h *ClientJSONArrInsertMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[string](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param3, err := utils.ConvertFromIndex[int64](ctx, 2)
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

	ret0 := h.source.JSONArrInsert(ctx.GoContext(), param1, param2, param3, param4...)
	return data.NewClassValue(NewIntSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ClientJSONArrInsertMethod) GetName() string            { return "jSONArrInsert" }
func (h *ClientJSONArrInsertMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientJSONArrInsertMethod) GetIsStatic() bool          { return true }
func (h *ClientJSONArrInsertMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
		node.NewParameter(nil, "param3", 2, nil, nil),
		node.NewParameter(nil, "param4", 3, nil, nil),
	}
}
func (h *ClientJSONArrInsertMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
		node.NewVariable(nil, "param3", 2, nil),
		node.NewVariable(nil, "param4", 3, nil),
	}
}
func (h *ClientJSONArrInsertMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
