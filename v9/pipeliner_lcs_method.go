package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerLCSMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerLCSMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[*v9src.LCSQuery](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.LCS(ctx.GoContext(), param1)
	return data.NewClassValue(NewLCSCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerLCSMethod) GetName() string            { return "lCS" }
func (h *PipelinerLCSMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerLCSMethod) GetIsStatic() bool          { return true }
func (h *PipelinerLCSMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerLCSMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerLCSMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
