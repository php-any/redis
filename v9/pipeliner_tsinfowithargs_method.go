package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerTSInfoWithArgsMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerTSInfoWithArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[*v9src.TSInfoOptions](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.TSInfoWithArgs(ctx.GoContext(), param1, param2)
	return data.NewClassValue(NewMapStringInterfaceCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerTSInfoWithArgsMethod) GetName() string            { return "tSInfoWithArgs" }
func (h *PipelinerTSInfoWithArgsMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerTSInfoWithArgsMethod) GetIsStatic() bool          { return true }
func (h *PipelinerTSInfoWithArgsMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *PipelinerTSInfoWithArgsMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *PipelinerTSInfoWithArgsMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
