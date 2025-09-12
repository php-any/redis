package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

type PipelinerHPExpireAtWithArgsMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerHPExpireAtWithArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[time.Time](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param3, err := utils.ConvertFromIndex[v9src.HExpireArgs](ctx, 2)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	param4 := make([]string, 0)
	v, _ := ctx.GetIndexValue(3)
	if av, ok := v.(*data.ArrayValue); ok {
		for _, avv := range av.Value {
			if vv, err := utils.Convert[string](avv); err == nil {
				param4 = append(param4, vv)
			}
		}
	}

	ret0 := h.source.HPExpireAtWithArgs(ctx.GoContext(), param1, param2, param3, param4...)
	return data.NewClassValue(NewIntSliceCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerHPExpireAtWithArgsMethod) GetName() string            { return "hPExpireAtWithArgs" }
func (h *PipelinerHPExpireAtWithArgsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerHPExpireAtWithArgsMethod) GetIsStatic() bool          { return true }
func (h *PipelinerHPExpireAtWithArgsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
		node.NewParameter(nil, "param3", 2, nil, nil),
		node.NewParameter(nil, "param4", 3, nil, nil),
	}
}
func (h *PipelinerHPExpireAtWithArgsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
		node.NewVariable(nil, "param3", 2, nil),
		node.NewVariable(nil, "param4", 3, nil),
	}
}
func (h *PipelinerHPExpireAtWithArgsMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
