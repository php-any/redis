package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnBFMAddMethod struct {
	source *v9src.Conn
}

func (h *ConnBFMAddMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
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

	ret0 := h.source.BFMAdd(ctx.GoContext(), param1, param2...)
	return data.NewClassValue(NewBoolSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ConnBFMAddMethod) GetName() string            { return "bFMAdd" }
func (h *ConnBFMAddMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnBFMAddMethod) GetIsStatic() bool          { return true }
func (h *ConnBFMAddMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *ConnBFMAddMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *ConnBFMAddMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
