package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientAddHookMethod struct {
	source *v9src.Client
}

func (h *ClientAddHookMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[v9src.Hook](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.AddHook(param0)
	return nil, nil
}

func (h *ClientAddHookMethod) GetName() string            { return "addHook" }
func (h *ClientAddHookMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientAddHookMethod) GetIsStatic() bool          { return true }
func (h *ClientAddHookMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *ClientAddHookMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *ClientAddHookMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
