package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerProcessMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerProcessMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[v9src.Cmder](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Process(ctx.GoContext(), param1)
	return data.NewAnyValue(ret0), nil
}

func (h *PipelinerProcessMethod) GetName() string            { return "process" }
func (h *PipelinerProcessMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerProcessMethod) GetIsStatic() bool          { return true }
func (h *PipelinerProcessMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerProcessMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerProcessMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
