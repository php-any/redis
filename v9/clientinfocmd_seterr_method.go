package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientInfoCmdSetErrMethod struct {
	source *v9src.ClientInfoCmd
}

func (h *ClientInfoCmdSetErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[error](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetErr(param0)
	return nil, nil
}

func (h *ClientInfoCmdSetErrMethod) GetName() string            { return "setErr" }
func (h *ClientInfoCmdSetErrMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientInfoCmdSetErrMethod) GetIsStatic() bool          { return true }
func (h *ClientInfoCmdSetErrMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *ClientInfoCmdSetErrMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *ClientInfoCmdSetErrMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
