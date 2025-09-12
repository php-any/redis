package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerTopKIncrByMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerTopKIncrByMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	param2 := make([]interface{}, 0)
	v, _ := ctx.GetIndexValue(1)
	if av, ok := v.(*data.ArrayValue); ok {
		for _, avv := range av.Value {
			switch vv := avv.(type) {
			case data.GetSource:
				param2 = append(param2, vv.GetSource())
			case *data.ClassValue:
				if p, ok := vv.Class.(data.GetSource); ok {
					param2 = append(param2, p.GetSource())
				} else {
					param2 = append(param2, vv)
				}
			case *data.AnyValue:
				param2 = append(param2, vv.Value)
			default:
				param2 = append(param2, avv)
			}
		}
	}

	ret0 := h.source.TopKIncrBy(ctx.GoContext(), param1, param2...)
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerTopKIncrByMethod) GetName() string            { return "topKIncrBy" }
func (h *PipelinerTopKIncrByMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerTopKIncrByMethod) GetIsStatic() bool          { return true }
func (h *PipelinerTopKIncrByMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *PipelinerTopKIncrByMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *PipelinerTopKIncrByMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
