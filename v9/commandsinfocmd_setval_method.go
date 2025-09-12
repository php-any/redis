package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type CommandsInfoCmdSetValMethod struct {
	source *v9src.CommandsInfoCmd
}

func (h *CommandsInfoCmdSetValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[map[string]*v9src.CommandInfo](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetVal(param0)
	return nil, nil
}

func (h *CommandsInfoCmdSetValMethod) GetName() string            { return "setVal" }
func (h *CommandsInfoCmdSetValMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *CommandsInfoCmdSetValMethod) GetIsStatic() bool          { return true }
func (h *CommandsInfoCmdSetValMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *CommandsInfoCmdSetValMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *CommandsInfoCmdSetValMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
