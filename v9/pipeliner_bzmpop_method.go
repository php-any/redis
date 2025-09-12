package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

type PipelinerBZMPopMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerBZMPopMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1Temp, err := utils.ConvertFromIndex[int64](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param1 := time.Duration(param1Temp)
	param2, err := utils.ConvertFromIndex[string](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param3, err := utils.ConvertFromIndex[int64](ctx, 2)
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

	ret0 := h.source.BZMPop(ctx.GoContext(), param1, param2, param3, param4...)
	return data.NewClassValue(NewZSliceWithKeyCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerBZMPopMethod) GetName() string            { return "bZMPop" }
func (h *PipelinerBZMPopMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerBZMPopMethod) GetIsStatic() bool          { return true }
func (h *PipelinerBZMPopMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
		node.NewParameter(nil, "param3", 2, nil, nil),
		node.NewParameter(nil, "param4", 3, nil, nil),
	}
}
func (h *PipelinerBZMPopMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
		node.NewVariable(nil, "param3", 2, nil),
		node.NewVariable(nil, "param4", 3, nil),
	}
}
func (h *PipelinerBZMPopMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
