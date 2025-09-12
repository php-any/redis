package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientFTSpellCheckWithArgsMethod struct {
	source *v9src.Client
}

func (h *ClientFTSpellCheckWithArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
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

func (h *ClientFTSpellCheckWithArgsMethod) GetName() string            { return "fTSpellCheckWithArgs" }
func (h *ClientFTSpellCheckWithArgsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientFTSpellCheckWithArgsMethod) GetIsStatic() bool          { return true }
func (h *ClientFTSpellCheckWithArgsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
		node.NewParameter(nil, "param3", 2, nil, nil),
	}
}
func (h *ClientFTSpellCheckWithArgsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
		node.NewVariable(nil, "param3", 2, nil),
	}
}
func (h *ClientFTSpellCheckWithArgsMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
