package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerFTCreateMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerFTCreateMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[*v9src.FTCreateOptions](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	param3 := make([]*v9src.FieldSchema, 0)
	v, _ := ctx.GetIndexValue(2)
	if av, ok := v.(*data.ArrayValue); ok {
		for _, avv := range av.Value {
			if vv, err := utils.Convert[*v9src.FieldSchema](avv); err == nil {
				param3 = append(param3, vv)
			}
		}
	}

	ret0 := h.source.FTCreate(ctx.GoContext(), param1, param2, param3...)
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerFTCreateMethod) GetName() string            { return "fTCreate" }
func (h *PipelinerFTCreateMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerFTCreateMethod) GetIsStatic() bool          { return true }
func (h *PipelinerFTCreateMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
		node.NewParameter(nil, "param3", 2, nil, nil),
	}
}
func (h *PipelinerFTCreateMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
		node.NewVariable(nil, "param3", 2, nil),
	}
}
func (h *PipelinerFTCreateMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
