package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerTDigestQuantileMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerTDigestQuantileMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	param2 := make([]float64, 0)
	v, _ := ctx.GetIndexValue(1)
	if av, ok := v.(*data.ArrayValue); ok {
		for _, avv := range av.Value {
			if vv, err := utils.Convert[float64](avv); err == nil {
				param2 = append(param2, vv)
			}
		}
	}

	ret0 := h.source.TDigestQuantile(ctx.GoContext(), param1, param2...)
	return data.NewClassValue(NewFloatSliceCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerTDigestQuantileMethod) GetName() string            { return "tDigestQuantile" }
func (h *PipelinerTDigestQuantileMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerTDigestQuantileMethod) GetIsStatic() bool          { return true }
func (h *PipelinerTDigestQuantileMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *PipelinerTDigestQuantileMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *PipelinerTDigestQuantileMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
