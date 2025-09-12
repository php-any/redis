package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerTDigestByRankMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerTDigestByRankMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	param2 := make([]uint64, 0)
	v, _ := ctx.GetIndexValue(1)
	if av, ok := v.(*data.ArrayValue); ok {
		for _, avv := range av.Value {
			if vv, err := utils.Convert[uint64](avv); err == nil {
				param2 = append(param2, vv)
			}
		}
	}

	ret0 := h.source.TDigestByRank(ctx.GoContext(), param1, param2...)
	return data.NewClassValue(NewFloatSliceCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerTDigestByRankMethod) GetName() string            { return "tDigestByRank" }
func (h *PipelinerTDigestByRankMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerTDigestByRankMethod) GetIsStatic() bool          { return true }
func (h *PipelinerTDigestByRankMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *PipelinerTDigestByRankMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *PipelinerTDigestByRankMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
