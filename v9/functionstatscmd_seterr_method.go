package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type FunctionStatsCmdSetErrMethod struct {
	source *v9src.FunctionStatsCmd
}

func (h *FunctionStatsCmdSetErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[error](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetErr(param0)
	return nil, nil
}

func (h *FunctionStatsCmdSetErrMethod) GetName() string            { return "setErr" }
func (h *FunctionStatsCmdSetErrMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *FunctionStatsCmdSetErrMethod) GetIsStatic() bool          { return true }
func (h *FunctionStatsCmdSetErrMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *FunctionStatsCmdSetErrMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *FunctionStatsCmdSetErrMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
