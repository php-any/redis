package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

type ClientBZPopMinMethod struct {
	source *v9src.Client
}

func (h *ClientBZPopMinMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1Temp, err := utils.ConvertFromIndex[int64](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param1 := time.Duration(param1Temp)

	param2 := make([]string, 0)
	v, _ := ctx.GetIndexValue(1)
	if av, ok := v.(*data.ArrayValue); ok {
		for _, avv := range av.Value {
			if vv, err := utils.Convert[string](avv); err == nil {
				param2 = append(param2, vv)
			}
		}
	}

	ret0 := h.source.BZPopMin(ctx.GoContext(), param1, param2...)
	return data.NewClassValue(NewZWithKeyCmdClassFrom(ret0), ctx), nil
}

func (h *ClientBZPopMinMethod) GetName() string            { return "bZPopMin" }
func (h *ClientBZPopMinMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientBZPopMinMethod) GetIsStatic() bool          { return true }
func (h *ClientBZPopMinMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *ClientBZPopMinMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *ClientBZPopMinMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
