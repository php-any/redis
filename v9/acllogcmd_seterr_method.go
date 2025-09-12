package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ACLLogCmdSetErrMethod struct {
	source *v9src.ACLLogCmd
}

func (h *ACLLogCmdSetErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[error](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetErr(param0)
	return nil, nil
}

func (h *ACLLogCmdSetErrMethod) GetName() string            { return "setErr" }
func (h *ACLLogCmdSetErrMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ACLLogCmdSetErrMethod) GetIsStatic() bool          { return true }
func (h *ACLLogCmdSetErrMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *ACLLogCmdSetErrMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *ACLLogCmdSetErrMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
