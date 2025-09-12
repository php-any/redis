package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type FunctionListCmdSetValMethod struct {
	source *v9src.FunctionListCmd
}

func (h *FunctionListCmdSetValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[[]v9src.Library](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetVal(param0)
	return nil, nil
}

func (h *FunctionListCmdSetValMethod) GetName() string            { return "setVal" }
func (h *FunctionListCmdSetValMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *FunctionListCmdSetValMethod) GetIsStatic() bool          { return true }
func (h *FunctionListCmdSetValMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *FunctionListCmdSetValMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *FunctionListCmdSetValMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
