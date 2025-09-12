package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerFTSpellCheckWithArgsMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerFTSpellCheckWithArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[string](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param3, err := utils.ConvertFromIndex[*v9src.FTSpellCheckOptions](ctx, 2)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.FTSpellCheckWithArgs(ctx.GoContext(), param1, param2, param3)
	return data.NewClassValue(NewFTSpellCheckCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerFTSpellCheckWithArgsMethod) GetName() string            { return "fTSpellCheckWithArgs" }
func (h *PipelinerFTSpellCheckWithArgsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerFTSpellCheckWithArgsMethod) GetIsStatic() bool          { return true }
func (h *PipelinerFTSpellCheckWithArgsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
		node.NewParameter(nil, "param3", 2, nil, nil),
	}
}
func (h *PipelinerFTSpellCheckWithArgsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
		node.NewVariable(nil, "param3", 2, nil),
	}
}
func (h *PipelinerFTSpellCheckWithArgsMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
